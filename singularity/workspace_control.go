package singularity

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/go-git/go-git/v5/plumbing"
)

type WorkspaceChange struct {
	Path   string
	Action string
}

type WorkspaceResetMode string

const (
	ResetUntracked WorkspaceResetMode = "untracked"
	ResetTracked   WorkspaceResetMode = "tracked"
)

type workspaceTrees struct {
	git           workspaceGit
	base, current string
	ref           *plumbing.Reference
	reflection    Reflection
}

func (r *Reflections) withWorkspace(needReflection bool, operation func(workspaceTrees) error) error {
	return r.update(func(records map[string]Reflection) error {
		head, err := r.repo.Reference(plumbing.HEAD, false)
		if err != nil {
			return err
		}
		if head.Type() != plumbing.SymbolicReference {
			return fmt.Errorf("managed Git HEAD is detached")
		}
		ref, err := r.repo.Reference(head.Target(), false)
		if err != nil {
			return err
		}
		if ref.Type() != plumbing.HashReference {
			return fmt.Errorf("active context does not point directly to a commit")
		}
		name, err := r.activeContext(records)
		if err != nil {
			return err
		}
		record, ok := records[name]
		if needReflection && (!ok || record.Status != reflectionActive) {
			return fmt.Errorf("command requires an active reflection; run singularity checkout <reflection>")
		}
		w, err := r.workspaceIndex()
		if err != nil {
			return err
		}
		defer w.cleanup()
		base, err := w.run("", "rev-parse", ref.Hash().String()+"^{tree}")
		if err != nil {
			return err
		}
		if err := w.validateTree(base); err != nil {
			return err
		}
		current, err := w.capture(base)
		if err != nil {
			return err
		}
		if err := w.validateTree(current); err != nil {
			return err
		}
		return operation(workspaceTrees{git: w, base: base, current: current, ref: ref, reflection: record})
	})
}

func (r *Reflections) WorkspaceStatus() ([]WorkspaceChange, error) {
	var changes []WorkspaceChange
	err := r.withWorkspace(false, func(workspace workspaceTrees) error {
		before, after, err := workspace.entries(workspace.base)
		if err != nil {
			return err
		}
		changes = workspaceChanges(before, after)
		for i := range changes {
			if changes[i].Action == "Added" {
				changes[i].Action = "Untracked"
			}
		}
		return nil
	})
	return changes, err
}

func (r *Reflections) WorkspaceDiffParent() (string, error) {
	var diff string
	err := r.withWorkspace(true, func(workspace workspaceTrees) error {
		parent, err := r.workspaceParent(workspace)
		if err != nil {
			return err
		}
		diff, err = workspace.git.run("", "diff", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames", parent, workspace.current)
		return err
	})
	return diff, err
}

func (r *Reflections) workspaceParent(workspace workspaceTrees) (string, error) {
	ref, err := r.branchTip(workspace.reflection.Parent)
	if err != nil {
		return "", err
	}
	tree, err := workspace.git.run("", "rev-parse", ref.Hash().String()+"^{tree}")
	if err != nil {
		return "", err
	}
	return tree, workspace.git.validateTree(tree)
}

func (r *Reflections) ResetWorkspace(mode WorkspaceResetMode, apply bool) ([]WorkspaceChange, error) {
	if mode != ResetUntracked && mode != ResetTracked {
		return nil, fmt.Errorf("select an untracked or tracked reset")
	}
	var changes []WorkspaceChange
	err := r.withWorkspace(true, func(workspace workspaceTrees) error {
		base, current, err := workspace.entries(workspace.base)
		if err != nil {
			return err
		}
		desired := maps.Clone(current)
		if mode == ResetUntracked {
			parent, err := r.workspaceParent(workspace)
			if err != nil {
				return err
			}
			parentEntries, err := workspace.git.treeEntries(parent)
			if err != nil {
				return err
			}
			for name := range current {
				if _, tracked := base[name]; tracked {
					continue
				}
				if entry, exists := parentEntries[name]; exists {
					desired[name] = entry
				} else {
					delete(desired, name)
				}
			}
		} else {
			for name, entry := range base {
				desired[name] = entry
			}
		}
		changes = workspaceChanges(current, desired)
		if len(changes) == 0 {
			return nil
		}
		target, err := workspace.git.projectTree(workspace.current, desired, changes)
		if err != nil {
			return err
		}
		return workspace.replace(target, apply, true)
	})
	return changes, err
}

func (r *Reflections) RestoreWorkspace(apply bool) ([]WorkspaceChange, error) {
	return r.RestorePoint(0, apply)
}

func (r *Reflections) History() (string, error) {
	var result string
	err := r.withWorkspace(true, func(w workspaceTrees) error {
		refs, err := w.git.run("", "for-each-ref", "--format=%(refname:short) %(objectname)", historyRef(w.snapshot()))
		if err != nil {
			return err
		}
		for line := range strings.SplitSeq(refs, "\n") {
			name, hash, ok := strings.Cut(line, " ")
			if !ok {
				continue
			}
			base, err := w.git.run("", "rev-parse", hash+":base")
			if err != nil {
				return err
			}
			label := "available"
			if base != w.base {
				label = "older base"
			}
			result += fmt.Sprintf("%s  %.12s  %s\n", name[strings.LastIndex(name, "/")+1:], hash, label)
		}
		return nil
	})
	return result, err
}

func (r *Reflections) RestorePoint(point int, apply bool) ([]WorkspaceChange, error) {
	if point < 0 || point > 5 {
		return nil, fmt.Errorf("snapshot must be 1 through 5")
	}
	var changes []WorkspaceChange
	err := r.withWorkspace(true, func(workspace workspaceTrees) error {
		ref := workspace.snapshot()
		if point > 0 {
			ref = historyRef(ref) + fmt.Sprint(point)
		}
		target, exists, err := workspace.git.restoreTree(ref, workspace.base)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("no saved workspace snapshot for %q", workspace.reflection.Name)
		}
		before, after, err := workspace.entries(target)
		if err != nil {
			return err
		}
		changes = workspaceChanges(after, before)
		if len(changes) == 0 {
			return nil
		}
		return workspace.replace(target, apply, false)
	})
	return changes, err
}

func (w workspaceTrees) snapshot() string {
	return string(snapshotRef(w.ref.Name(), w.reflection.ID))
}

func (w workspaceTrees) replace(target string, apply, save bool) error {
	if err := w.git.validateTree(target); err != nil {
		return err
	}
	if err := w.git.protectIgnoredFiles(target); err != nil {
		return err
	}
	if !apply {
		return nil
	}
	if save {
		if err := w.git.saveSnapshot(w.snapshot(), w.base, w.current); err != nil {
			return fmt.Errorf("save workspace recovery snapshot: %w", err)
		}
	}
	_, err := w.git.run("", "read-tree", "-m", "-u", w.current, target)
	return err
}

func (w workspaceTrees) entries(reference string) (map[string]string, map[string]string, error) {
	before, err := w.git.treeEntries(reference)
	if err != nil {
		return nil, nil, err
	}
	after, err := w.git.treeEntries(w.current)
	return before, after, err
}

// Tree entries are stored as the mode and object ID accepted by update-index.
func (w workspaceGit) treeEntries(tree string) (map[string]string, error) {
	lines, err := w.run("", "ls-tree", "-rz", tree)
	if err != nil {
		return nil, err
	}
	entries := make(map[string]string)
	for line := range strings.SplitSeq(lines, "\x00") {
		if line == "" {
			continue
		}
		meta, name, found := strings.Cut(line, "\t")
		fields := strings.Fields(meta)
		if !found || len(fields) != 3 {
			return nil, fmt.Errorf("invalid Git tree entry %q", line)
		}
		entries[name] = fields[0] + " " + fields[2]
	}
	return entries, nil
}

func workspaceChanges(from, to map[string]string) []WorkspaceChange {
	var changes []WorkspaceChange
	for name, entry := range from {
		switch next, exists := to[name]; {
		case !exists:
			changes = append(changes, WorkspaceChange{Path: name, Action: "Deleted"})
		case next != entry:
			changes = append(changes, WorkspaceChange{Path: name, Action: "Modified"})
		}
	}
	for name := range to {
		if _, exists := from[name]; !exists {
			changes = append(changes, WorkspaceChange{Path: name, Action: "Added"})
		}
	}
	slices.SortFunc(changes, func(a, b WorkspaceChange) int { return strings.Compare(a.Path, b.Path) })
	return changes
}

func (w workspaceGit) projectTree(current string, desired map[string]string, changes []WorkspaceChange) (string, error) {
	w.index += "-reset"
	if _, err := w.run("", "read-tree", current); err != nil {
		return "", err
	}
	var removals, additions strings.Builder
	for _, change := range changes {
		fmt.Fprintf(&removals, "0 %s\t%s\x00", plumbing.ZeroHash, change.Path)
		if entry, ok := desired[change.Path]; ok {
			fmt.Fprintf(&additions, "%s\t%s\x00", entry, change.Path)
		}
	}
	if _, err := w.run(removals.String()+additions.String(), "update-index", "-z", "--index-info"); err != nil {
		return "", fmt.Errorf("reset would conflict with another workspace path: %w", err)
	}
	tree, err := w.run("", "write-tree")
	if err != nil {
		return "", err
	}
	actual, err := w.treeEntries(tree)
	if err != nil {
		return "", err
	}
	if !maps.Equal(actual, desired) {
		return "", fmt.Errorf("reset would overwrite another workspace path")
	}
	return tree, nil
}
