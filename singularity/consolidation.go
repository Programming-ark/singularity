package singularity

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	virtualgit "github.com/Programming-ark/singularity/git"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

type ConsolidationResult struct {
	Source   string
	Target   string
	Changed  bool
	Handoffs []Handoff
	Blocked  bool
	Rejected bool
	Partial  bool
}

type HandoffMode string

const (
	HandoffWait  HandoffMode = "wait"
	HandoffSplit HandoffMode = "split"
)

// Consolidate applies committed work from the active reflection to its parent.
func (r *Reflections) Consolidate(mode HandoffMode) (ConsolidationResult, error) {
	var result ConsolidationResult
	if mode != HandoffWait && mode != HandoffSplit {
		return result, fmt.Errorf("invalid handoff mode %q; expected wait or split", mode)
	}
	err := r.update(func(records map[string]Reflection) error {
		name, err := r.activeContext(records)
		if err != nil {
			return err
		}
		source, ok := records[name]
		if !ok {
			return fmt.Errorf("consolidation requires an active reflection; run singularity reflection context <name-or-id>")
		}
		result.Source, result.Target = source.Name, source.Parent
		if source.Status != reflectionActive {
			return fmt.Errorf("reflection %q is %s", source.Name, source.Status)
		}
		_, ok = r.policy.Domains[source.Domain]
		if !ok || source.Parent == source.Name {
			return fmt.Errorf("invalid ownership or lineage for reflection %q", source.Name)
		}
		if parent, ok := records[source.Parent]; ok {
			if parent.Domain != source.Domain || parent.Status != reflectionActive {
				return fmt.Errorf("parent reflection %q must be active and in domain %q", source.Parent, source.Domain)
			}
		} else if source.Parent != source.Domain {
			return fmt.Errorf("parent %q is outside domain %q", source.Parent, source.Domain)
		}
		sourceRef, err := r.branchTip(source.Name)
		if err != nil {
			return err
		}
		targetRef, err := r.branchTip(source.Parent)
		if err != nil {
			return err
		}
		tip, err := r.repo.CommitObject(sourceRef.Hash())
		if err != nil {
			return err
		}
		target, err := r.repo.CommitObject(targetRef.Hash())
		if err != nil {
			return err
		}
		alreadyApplied, err := tip.IsAncestor(target)
		if err != nil {
			return err
		}
		if alreadyApplied {
			return nil
		}
		checkpoint, err := r.loadSplitCheckpoint(source, targetRef)
		if err != nil {
			return err
		}
		base := target
		if checkpoint != nil {
			sourceBase := checkpoint.base
			if checkpoint.complete {
				sourceBase = checkpoint.tip
				if tip.Hash == sourceBase {
					return nil
				}
			} else {
				result.Partial = true
			}
			base, err = r.repo.CommitObject(sourceBase)
			if err != nil {
				return err
			}
		}
		transfers, err := r.verifyConsolidation(tip, base, source.Domain)
		if err != nil {
			return err
		}
		if len(transfers) > 0 {
			result.Handoffs, err = r.registerHandoffs(source, base.Hash, tip.Hash, transfers)
			if err != nil {
				return err
			}
			for _, handoff := range result.Handoffs {
				result.Blocked = result.Blocked || handoff.Status != "Approved" ||
					handoff.Decision == nil || handoff.Decision.Outcome != "approved" || strings.TrimSpace(handoff.Decision.Reason) == "" ||
					handoff.Decision.ResolutionContext != handoff.ResolutionContext || handoff.Decision.PolicyRevision != r.policyRevision
				result.Rejected = result.Rejected || (handoff.Decision != nil && handoff.Decision.Outcome == "rejected")
			}
		}
		if result.Blocked {
			if mode == HandoffSplit {
				result.Changed, err = r.applySplit(source, targetRef, target, base, tip, checkpoint, transfers, false)
				result.Partial = result.Partial || result.Changed
			}
			return err
		}
		if checkpoint != nil {
			result.Changed, err = r.applySplit(source, targetRef, target, base, tip, checkpoint, nil, true)
			if err == nil && result.Changed {
				return r.completeHandoffs(result.Handoffs)
			}
			return err
		}
		next := plumbing.NewHashReference(targetRef.Name(), sourceRef.Hash())
		if err := r.repo.Storer.CheckAndSetReference(next, targetRef); err != nil {
			return fmt.Errorf("advance parent %q: %w", source.Parent, err)
		}
		result.Changed = true
		return r.completeHandoffs(result.Handoffs)
	})
	return result, err
}

func (r *Reflections) branchTip(name string) (*plumbing.Reference, error) {
	ref, err := virtualgit.ManagedBranchRef(name)
	if err != nil {
		return nil, err
	}
	tip, err := r.repo.Reference(ref, false)
	if err != nil {
		return nil, fmt.Errorf("resolve context %q: %w", name, err)
	}
	if tip.Type() != plumbing.HashReference {
		return nil, fmt.Errorf("context %q does not point directly to a commit", name)
	}
	return tip, nil
}

func (r *Reflections) verifyConsolidation(tip, target *object.Commit, owner string) (map[string]map[string]struct{}, error) {
	domains := slices.Sorted(maps.Keys(r.policy.Domains))
	transfers := make(map[string]map[string]struct{})
	for _, name := range domains {
		for _, pattern := range r.policy.Domains[name].Paths {
			if _, err := path.Match(pattern, ""); err != nil {
				return nil, fmt.Errorf("invalid owned path pattern %q for domain %q: %w", pattern, name, err)
			}
		}
	}
	for commit := tip; commit.Hash != target.Hash; {
		if commit.NumParents() != 1 {
			return nil, fmt.Errorf("parent context cannot be fast-forwarded through linear reflection history")
		}
		parent, err := commit.Parent(0)
		if err != nil {
			return nil, err
		}
		before, err := parent.Tree()
		if err != nil {
			return nil, err
		}
		after, err := commit.Tree()
		if err != nil {
			return nil, err
		}
		changes, err := object.DiffTree(before, after)
		if err != nil {
			return nil, err
		}
		for _, change := range changes {
			for _, name := range []string{change.From.Name, change.To.Name} {
				if name == "" {
					continue
				}
				destination := ""
				for _, domain := range domains {
					if !ownsPath(r.policy.Domains[domain].Paths, name) {
						continue
					}
					if destination != "" {
						return nil, fmt.Errorf("path %q matches multiple domains: %q and %q", name, destination, domain)
					}
					destination = domain
				}
				if destination == owner {
					continue
				}
				if destination == "" {
					return nil, fmt.Errorf("path %q has no owning domain", name)
				}
				if r.policy.CrossDomain.Strategy != "handoff" {
					return nil, fmt.Errorf("path %q is outside domain %q; cross-domain policy rejects consolidation", name, owner)
				}
				if transfers[destination] == nil {
					transfers[destination] = make(map[string]struct{})
				}
				transfers[destination][name] = struct{}{}
			}
		}
		commit = parent
	}
	return transfers, nil
}

func ownsPath(patterns []string, name string) bool {
	parts := strings.Split(name, "/")
	return slices.ContainsFunc(patterns, func(pattern string) bool {
		return matchPathParts(strings.Split(pattern, "/"), parts)
	})
}

func matchPathParts(pattern, name []string) bool {
	if len(pattern) == 0 {
		return len(name) == 0
	}
	if pattern[0] == "**" {
		for i := 0; i <= len(name); i++ {
			if matchPathParts(pattern[1:], name[i:]) {
				return true
			}
		}
		return false
	}
	if len(name) == 0 {
		return false
	}
	match, _ := path.Match(pattern[0], name[0])
	return match && matchPathParts(pattern[1:], name[1:])
}
