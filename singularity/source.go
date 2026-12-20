package singularity

import (
	"fmt"
	"github.com/go-git/go-git/v5/plumbing"
	"path/filepath"
)

// SyncSource publishes domain work for review or advances an inactive context.
// The root branch is read-only here. Git hosts can merge domain branches by PR.
func (r *Reflections) SyncSource(action, name string) error {
	return r.update(func(_ map[string]Reflection) error {
		dir := filepath.Join(filepath.Dir(r.path), "repo")
		_, domain := r.policy.Domains[name]
		if !domain && name != r.policy.RootBranch {
			return fmt.Errorf("expected a domain or the root context")
		}
		local, err := r.branchTip(name)
		if err != nil {
			return err
		}
		branch := "refs/heads/singularity/domains/" + name
		if name == r.policy.RootBranch {
			branch = "refs/heads/" + name
		}
		switch action {
		case "push":
			if name == r.policy.RootBranch {
				return fmt.Errorf("publish a domain and open a pull request against %s", name)
			}
			_, err = remoteGit(dir, "push", "--no-follow-tags", "origin", local.Hash().String()+":"+branch)
			return err
		case "update":
			branch = "refs/heads/" + r.policy.RootBranch
		case "pull":
		default:
			return fmt.Errorf("unknown source action %q", action)
		}
		head, err := r.repo.Reference(plumbing.HEAD, false)
		if err != nil {
			return err
		}
		if head.Type() != plumbing.SymbolicReference || head.Target() == local.Name() {
			return fmt.Errorf("switch away from %q before updating it", name)
		}
		saved, err := r.HasSnapshot(Reflection{Name: name})
		if err != nil {
			return err
		}
		if saved {
			return fmt.Errorf("%q has saved work; resolve its snapshot first", name)
		}
		if _, err = remoteGit(dir, "fetch", "--no-tags", "origin", branch); err != nil {
			return err
		}
		tip, err := remoteGit(dir, "rev-parse", "--verify", "FETCH_HEAD^{commit}")
		if err != nil {
			return err
		}
		if tip == local.Hash().String() {
			return nil
		}
		if _, err = remoteGit(dir, "merge-base", "--is-ancestor", local.Hash().String(), tip); err != nil {
			return fmt.Errorf("cannot fast-forward %q: %w", name, err)
		}
		w, err := r.workspaceIndex()
		if err != nil {
			return err
		}
		defer w.cleanup()
		if err = w.validateTree(tip); err != nil {
			return err
		}
		return r.repo.Storer.CheckAndSetReference(plumbing.NewHashReference(local.Name(), plumbing.NewHash(tip)), local)
	})
}
