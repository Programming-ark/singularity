package singularity

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

type splitCheckpoint struct {
	ref       plumbing.ReferenceName
	base, tip plumbing.Hash
	applied   plumbing.Hash
	complete  bool
}

func splitRef(source Reflection, parent plumbing.ReferenceName) plumbing.ReferenceName {
	digest := sha256.Sum256([]byte(source.ID + "\x00" + parent.String()))
	return plumbing.ReferenceName(fmt.Sprintf("refs/singularity/consolidations/%x", digest))
}

func (r *Reflections) loadSplitCheckpoint(source Reflection, parent *plumbing.Reference) (*splitCheckpoint, error) {
	name := splitRef(source, parent.Name())
	ref, err := r.repo.Reference(name, false)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if ref.Type() != plumbing.HashReference || ref.Hash() != parent.Hash() {
		return nil, fmt.Errorf("parent %q advanced after split consolidation; reconcile its history before retrying", source.Parent)
	}
	commit, err := r.repo.CommitObject(ref.Hash())
	if err != nil {
		return nil, err
	}
	_, trailer, found := strings.Cut(commit.Message, "\n\nSingularity-Split: ")
	fields := strings.Fields(trailer)
	if !found || len(fields) != 3 || !plumbing.IsHash(fields[0]) || !plumbing.IsHash(fields[1]) ||
		(fields[2] != "partial" && fields[2] != "complete") {
		return nil, fmt.Errorf("invalid split consolidation checkpoint for %q", source.Name)
	}
	return &splitCheckpoint{
		ref: name, applied: ref.Hash(), base: plumbing.NewHash(fields[0]),
		tip: plumbing.NewHash(fields[1]), complete: fields[2] == "complete",
	}, nil
}

func (r *Reflections) applySplit(source Reflection, parent *plumbing.Reference, target, base, tip *object.Commit,
	checkpoint *splitCheckpoint, transfers map[string]map[string]struct{}, complete bool,
) (bool, error) {
	w, err := r.workspaceIndex()
	if err != nil {
		return false, err
	}
	defer w.cleanup()
	tree := tip.TreeHash.String()
	phase, subject := "complete", "Complete consolidation of "+source.Name
	if !complete {
		phase, subject = "partial", "Consolidate in-domain work from "+source.Name
		tree, err = r.inDomainTree(w, base, tip, transfers)
		if err != nil {
			return false, err
		}
		if tree == target.TreeHash.String() {
			return false, nil
		}
	}
	message := fmt.Sprintf("%s\n\nSingularity-Split: %s %s %s\n", subject, base.Hash, tip.Hash, phase)
	next, err := w.run(message, "commit-tree", tree, "-p", parent.Hash().String(), "-F", "-")
	if err != nil {
		return false, err
	}
	name, old := splitRef(source, parent.Name()), plumbing.ZeroHash
	if checkpoint != nil {
		name, old = checkpoint.ref, checkpoint.applied
	}
	// Publish the parent advance and its checkpoint in the same ref transaction.
	transaction := fmt.Sprintf("update %s %s %s\nupdate %s %s %s\n",
		parent.Name(), next, parent.Hash(), name, next, old)
	if _, err := w.run(transaction, "update-ref", "--stdin"); err != nil {
		return false, fmt.Errorf("advance parent and record split consolidation: %w", err)
	}
	return true, nil
}

func (r *Reflections) inDomainTree(w workspaceGit, base, tip *object.Commit, transfers map[string]map[string]struct{}) (string, error) {
	foreign := make(map[string]bool)
	for _, paths := range transfers {
		for name := range paths {
			foreign[name] = true
		}
	}
	before, err := base.Tree()
	if err != nil {
		return "", err
	}
	after, err := tip.Tree()
	if err != nil {
		return "", err
	}
	changes, err := object.DiffTree(before, after)
	if err != nil {
		return "", err
	}
	var removals, additions strings.Builder
	for _, change := range changes {
		if name := change.From.Name; name != "" && !foreign[name] {
			fmt.Fprintf(&removals, "0 %s\t%s\x00", plumbing.ZeroHash, name)
		}
		if name := change.To.Name; name != "" && !foreign[name] {
			fmt.Fprintf(&additions, "%s %s\t%s\x00", change.To.TreeEntry.Mode, change.To.TreeEntry.Hash, name)
		}
	}
	if _, err := w.run("", "read-tree", base.TreeHash.String()); err != nil {
		return "", err
	}
	if _, err := w.run(removals.String()+additions.String(), "update-index", "-z", "--index-info"); err != nil {
		return "", fmt.Errorf("build split tree: %w", err)
	}
	tree, err := w.run("", "write-tree")
	if err != nil {
		return "", err
	}
	projected, err := r.repo.TreeObject(plumbing.NewHash(tree))
	if err != nil {
		return "", err
	}
	applied, err := object.DiffTree(before, projected)
	if err != nil {
		return "", err
	}
	for _, change := range applied {
		if foreign[change.From.Name] || foreign[change.To.Name] {
			return "", fmt.Errorf("in-domain changes conflict with a path awaiting handoff approval")
		}
	}
	return tree, nil
}
