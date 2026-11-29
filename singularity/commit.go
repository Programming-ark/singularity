package singularity

import (
	"fmt"
	"strings"
)

type CommitResult struct {
	Reflection string
	Hash       string
}

// CommitWorkspace records the projected workspace in the active reflection.
func (r *Reflections) CommitWorkspace(message string) (CommitResult, error) {
	var result CommitResult
	message = strings.TrimSpace(message)
	if message == "" {
		return result, fmt.Errorf("commit message is required (-m)")
	}
	err := r.update(func(records map[string]Reflection) error {
		name, err := r.activeContext(records)
		if err != nil {
			return err
		}
		record, ok := records[name]
		if !ok || record.Status != reflectionActive {
			return fmt.Errorf("commit requires an active reflection; run singularity checkout <reflection>")
		}
		ref, err := r.branchTip(name)
		if err != nil {
			return err
		}
		w, err := r.workspaceIndex()
		if err != nil {
			return err
		}
		defer w.cleanup()
		parent := ref.Hash().String()
		base, err := w.run("", "rev-parse", parent+"^{tree}")
		if err != nil {
			return err
		}
		if err := w.validateTree(base); err != nil {
			return err
		}
		tree, err := w.capture(base)
		if err != nil {
			return err
		}
		if tree == base {
			return fmt.Errorf("no workspace changes to commit")
		}
		if err := w.validateTree(tree); err != nil {
			return err
		}
		hash, err := w.run(message+"\n", "commit-tree", tree, "-p", parent, "-F", "-")
		if err != nil {
			return err
		}
		if _, err := w.run("", "update-ref", ref.Name().String(), hash, parent); err != nil {
			return fmt.Errorf("advance reflection %q: %w", name, err)
		}
		result = CommitResult{Reflection: name, Hash: hash}
		return nil
	})
	return result, err
}
