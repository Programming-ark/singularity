package singularity

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/go-git/go-git/v5/plumbing"
)

const handoffBranches = "refs/heads/singularity/handoffs/"

var requestID = regexp.MustCompile("^handoff-[a-f0-9]{24}$")

// Each proposal points to the source commit. A signed response advances
// that same branch once. Neither operation changes the checked-out files.
func (r *Reflections) PublishHandoff(id string) error {
	if !requestID.MatchString(id) {
		return fmt.Errorf("invalid handoff ID")
	}
	return r.update(func(_ map[string]Reflection) error {
		h, err := r.ShowHandoff(id)
		if err != nil {
			return err
		}
		dir := filepath.Join(filepath.Dir(r.path), "repo")
		branch := handoffBranches + id
		parent := h.SourceCommit
		args := []string{"commit-tree", h.SourceCommit + "^{tree}"}
		switch h.Status {
		case "Pending":
		case "Approved", "Rejected":
			if h.Decision == nil || h.Decision.PolicyRevision != r.policyRevision {
				return fmt.Errorf("review again under the current policy")
			}
			if _, err = remoteGit(dir, "fetch", "--no-tags", "origin", branch); err != nil {
				return err
			}
			parent, err = remoteGit(dir, "rev-parse", "FETCH_HEAD")
			if err != nil {
				return err
			}
			request, err := r.readProposal(dir, parent, id)
			if err != nil {
				return err
			}
			if request.Status != "Pending" || !sameProposal(request, h) {
				return fmt.Errorf("remote proposal differs or already has a decision")
			}
			args = append(args, "-S")
		default:
			return fmt.Errorf("publish a pending request or a reviewer decision")
		}
		data, err := json.Marshal(h)
		if err != nil {
			return err
		}
		hash, err := remoteGit(dir, append(args, "-p", parent, "-m", string(data))...)
		if err != nil {
			return err
		}
		_, err = remoteGit(dir, "push", "--no-follow-tags", "origin", hash+":"+branch)
		return err
	})
}

func sameProposal(a, b Handoff) bool {
	return a.ID == b.ID && a.SourceID == b.SourceID && a.Source == b.Source && a.SourceDomain == b.SourceDomain && a.TargetDomain == b.TargetDomain && a.ResolutionContext == b.ResolutionContext && a.BaseCommit == b.BaseCommit && a.SourceCommit == b.SourceCommit && slices.Equal(a.Paths, b.Paths)
}

func (r *Reflections) readProposal(dir, hash, id string) (Handoff, error) {
	var h Handoff
	data, err := remoteGit(dir, "show", "-s", "--format=%B", hash)
	if err != nil {
		return h, err
	}
	if err = json.Unmarshal([]byte(data), &h); err != nil {
		return h, err
	}
	domain, ok := r.policy.Domains[h.TargetDomain]
	context := strings.TrimSpace(domain.HandoffResolutionContext)
	if context == "" {
		context = h.TargetDomain
	}
	_, sourceOK := r.policy.Domains[h.SourceDomain]
	if h.ID != id || !sourceOK || !ok || context != h.ResolutionContext || !plumbing.IsHash(h.SourceCommit) || !plumbing.IsHash(h.BaseCommit) || h.ID != handoffID(h.SourceID, h.BaseCommit, h.SourceCommit, h.TargetDomain) {
		return h, fmt.Errorf("proposal does not match local policy or commit range")
	}
	return h, nil
}

func (r *Reflections) ReceiveHandoff(id string) error {
	if !requestID.MatchString(id) {
		return fmt.Errorf("invalid handoff ID")
	}
	return r.update(func(_ map[string]Reflection) error {
		dir := filepath.Join(filepath.Dir(r.path), "repo")
		if _, err := remoteGit(dir, "fetch", "--no-tags", "origin", handoffBranches+id); err != nil {
			return err
		}
		hash, err := remoteGit(dir, "rev-parse", "FETCH_HEAD")
		if err != nil {
			return err
		}
		h, err := r.readProposal(dir, hash, id)
		if err != nil {
			return err
		}
		records, err := r.readHandoffs()
		if err != nil {
			return err
		}
		local, exists := records[id]
		switch h.Status {
		case "Pending":
			if exists {
				return fmt.Errorf("handoff already exists locally")
			}
			tip, err := r.repo.CommitObject(plumbing.NewHash(h.SourceCommit))
			if err != nil {
				return err
			}
			base, err := r.repo.CommitObject(plumbing.NewHash(h.BaseCommit))
			if err != nil {
				return err
			}
			paths, err := r.verifyConsolidation(tip, base, h.SourceDomain)
			if err != nil {
				return err
			}
			if len(h.Paths) == 0 || !slices.Equal(h.Paths, slices.Sorted(maps.Keys(paths[h.TargetDomain]))) {
				return fmt.Errorf("proposal paths differ from source changes")
			}
			h.History = nil
			h.Decision = nil
			h.Reviews = nil
			records[id] = h
		case "Approved", "Rejected":
			if !exists || local.Status != "Pending" || !sameProposal(local, h) {
				return fmt.Errorf("no matching local pending request")
			}
			d := h.Decision
			if d == nil || d.PolicyRevision != r.policyRevision || d.ResolutionContext != h.ResolutionContext || d.Outcome != strings.ToLower(h.Status) || strings.TrimSpace(d.Reason) == "" {
				return fmt.Errorf("invalid or outdated review")
			}
			signer, err := remoteGit(dir, "show", "-s", "--format=%G? %GF", hash)
			if err != nil {
				return err
			}
			status, key, _ := strings.Cut(signer, " ")
			if status != "G" || key == "" || !slices.Contains(r.policy.Domains[h.TargetDomain].ReviewerKeys, key) {
				return fmt.Errorf("decision requires a valid Git signature from an allowed reviewer key")
			}
			d.Reviewer = key
			local.Status = h.Status
			local.Decision = d
			local.History = append(local.History, HandoffTransition{Status: h.Status, Reason: d.Reason, At: d.At})
			local.Reviews = append(local.Reviews, h.Reviews...)
			records[id] = local
		default:
			return fmt.Errorf("unsupported remote handoff status")
		}
		return writeRegistry(r.handoffPath(), records)
	})
}

func (r *Reflections) RemoteHandoffs() ([]string, error) {
	rows, err := remoteGit(filepath.Join(filepath.Dir(r.path), "repo"), "ls-remote", "--heads", "origin", handoffBranches+"*")
	if err != nil {
		return nil, err
	}
	var ids []string
	for line := range strings.SplitSeq(rows, "\n") {
		_, ref, _ := strings.Cut(line, "\t")
		id := strings.TrimPrefix(ref, handoffBranches)
		if requestID.MatchString(id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (r *Reflections) HandoffDiff(id string) (string, error) {
	h, err := r.ShowHandoff(id)
	if err != nil {
		return "", err
	}
	if !plumbing.IsHash(h.BaseCommit) || !plumbing.IsHash(h.SourceCommit) {
		return "", fmt.Errorf("invalid commit range")
	}
	return remoteGit(filepath.Join(filepath.Dir(r.path), "repo"), "diff", "--no-ext-diff", "--no-textconv", h.BaseCommit, h.SourceCommit, "--")
}
