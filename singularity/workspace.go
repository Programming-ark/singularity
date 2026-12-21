package singularity

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	virtualgit "github.com/Programming-ark/singularity/git"
	"github.com/go-git/go-git/v5/plumbing"
)

type CheckoutResult struct {
	From, To        string
	Saved, Restored bool
}

// Checkout switches logical contexts and preserves the outgoing workspace.
func (r *Reflections) Checkout(identifier string) (CheckoutResult, error) {
	var result CheckoutResult
	err := r.update(func(records map[string]Reflection) error {
		contexts := []string{r.policy.RootBranch}
		contexts = append(contexts, r.policy.Protected...)
		for name := range r.policy.Domains {
			contexts = append(contexts, name)
		}
		for name := range records {
			contexts = append(contexts, name)
		}
		target := identifier
		if !slices.Contains(contexts, target) {
			record, err := findReflection(records, identifier)
			if err != nil {
				return fmt.Errorf("unknown logical context %q", identifier)
			}
			target = record.Name
		}
		if record, ok := records[target]; ok && record.Status != reflectionActive {
			return fmt.Errorf("reflection %q is %s", target, record.Status)
		}
		head, err := r.repo.Reference(plumbing.HEAD, false)
		if err != nil {
			return err
		}
		if head.Type() != plumbing.SymbolicReference {
			return fmt.Errorf("managed Git HEAD is detached")
		}
		current := ""
		for _, name := range contexts {
			ref, err := virtualgit.ManagedBranchRef(name)
			if err == nil && ref == head.Target() {
				current = name
				break
			}
		}
		if current == "" {
			return fmt.Errorf("managed Git HEAD does not identify a known logical context")
		}
		result.From, result.To = current, target
		if current == target {
			return nil
		}
		from, err := r.branchTip(current)
		if err != nil {
			return err
		}
		to, err := r.branchTip(target)
		if err != nil {
			return err
		}
		return r.switchWorkspace(from, to, records[current].ID, records[target].ID, &result)
	})
	return result, err
}

func (r *Reflections) switchWorkspace(from, to *plumbing.Reference, fromID, toID string, result *CheckoutResult) error {
	w, err := r.workspaceIndex()
	if err != nil {
		return err
	}
	defer w.cleanup()
	base, err := w.run("", "rev-parse", from.Hash().String()+"^{tree}")
	if err != nil {
		return err
	}
	target, err := w.run("", "rev-parse", to.Hash().String()+"^{tree}")
	if err != nil {
		return err
	}
	destination, restored, err := w.restoreTree(string(snapshotRef(to.Name(), toID)), target)
	if err != nil {
		return err
	}
	for _, tree := range []string{base, target, destination} {
		if err := w.validateTree(tree); err != nil {
			return err
		}
	}
	captured, err := w.capture(base)
	if err != nil {
		return err
	}
	if err := w.validateTree(captured); err != nil {
		return err
	}
	destination, err = w.carryWorkspace(captured, target, destination)
	if err != nil {
		return err
	}
	if err := w.protectIgnoredFiles(destination); err != nil {
		return err
	}
	if err := w.saveSnapshot(string(snapshotRef(from.Name(), fromID)), base, captured); err != nil {
		return err
	}
	if _, err := w.run("", "read-tree", "-m", "-u", captured, destination); err != nil {
		return fmt.Errorf("switch workspace: %w", err)
	}
	if err := r.repo.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, to.Name())); err != nil {
		_, rollbackErr := w.run("", "read-tree", "-m", "-u", destination, captured)
		return errors.Join(fmt.Errorf("switch managed context: %w", err), rollbackErr)
	}
	result.Saved, result.Restored = captured != base, restored
	return nil
}

type workspaceGit struct {
	root, gitDir, index string
}

func (r *Reflections) workspaceIndex() (workspaceGit, error) {
	stateDir, err := filepath.Abs(filepath.Dir(r.path))
	if err != nil {
		return workspaceGit{}, err
	}
	staging, err := os.MkdirTemp(stateDir, "workspace-index-")
	if err != nil {
		return workspaceGit{}, err
	}
	return workspaceGit{root: filepath.Dir(stateDir), gitDir: filepath.Join(stateDir, "repo", ".git"), index: filepath.Join(staging, "index")}, nil
}

func (w workspaceGit) cleanup() {
	_ = os.RemoveAll(filepath.Dir(w.index))
}

func (w workspaceGit) run(input string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"--git-dir=" + w.gitDir, "--work-tree=" + w.root}, args...)...)
	cmd.Dir = w.root
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		// Respect the same system and global identity sources as git config.
		key = strings.ToUpper(key)
		if !strings.HasPrefix(key, "GIT_") || key == "GIT_CONFIG_GLOBAL" || key == "GIT_CONFIG_SYSTEM" || key == "GIT_CONFIG_NOSYSTEM" {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_INDEX_FILE="+w.index)
	cmd.Stdin = strings.NewReader(input)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		if message := strings.TrimSpace(stderr.String()); message != "" {
			return "", fmt.Errorf("git %s: %s: %w", args[0], message, err)
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSuffix(string(output), "\n"), nil
}

func (w workspaceGit) capture(base string) (string, error) {
	if _, err := w.run("", "read-tree", base); err != nil {
		return "", err
	}
	if _, err := w.run("", "add", "-A", "--", ".", ":(top,exclude,icase).singularity", ":(top,exclude,icase).git"); err != nil {
		return "", err
	}
	return w.run("", "write-tree")
}

func (w workspaceGit) validateTree(tree string) error {
	entries, err := w.run("", "ls-tree", "-rz", tree)
	if err != nil {
		return err
	}
	for entry := range strings.SplitSeq(entries, "\x00") {
		mode, name, _ := strings.Cut(entry, "\t")
		top, _, _ := strings.Cut(name, "/")
		top = strings.TrimRight(top, ". ")
		if strings.EqualFold(top, ".singularity") || strings.EqualFold(top, ".git") || strings.HasPrefix(mode, "160000 ") {
			return fmt.Errorf("workspace checkout cannot project reserved path or nested repository %q", name)
		}
	}
	return nil
}

// carryWorkspace adds files that do not collide with the destination commit
// or saved workspace. Paths deleted in the saved workspace stay protected by
// the destination commit, so another context cannot resurrect them.
func (w workspaceGit) carryWorkspace(captured, target, destination string) (string, error) {
	protected, err := w.treePaths(target, destination)
	if err != nil {
		return "", err
	}
	entries, err := w.run("", "ls-tree", "-rz", captured)
	if err != nil {
		return "", err
	}
	var additions strings.Builder
	for entry := range strings.SplitSeq(entries, "\x00") {
		if entry == "" {
			continue
		}
		metadata, name, found := strings.Cut(entry, "\t")
		fields := strings.Fields(metadata)
		if !found || len(fields) != 3 {
			return "", fmt.Errorf("invalid Git tree entry %q", entry)
		}
		if !protected.collides(name) {
			fmt.Fprintf(&additions, "%s %s\t%s\x00", fields[0], fields[2], name)
		}
	}
	if additions.Len() == 0 {
		return destination, nil
	}
	w.index += "-destination"
	if _, err := w.run("", "read-tree", destination); err != nil {
		return "", err
	}
	if _, err := w.run(additions.String(), "update-index", "-z", "--index-info"); err != nil {
		return "", err
	}
	return w.run("", "write-tree")
}

func (w workspaceGit) protectIgnoredFiles(destination string) error {
	ignored, err := w.run("", "ls-files", "--others", "--ignored", "--exclude-standard", "-z")
	if err != nil || ignored == "" {
		return err
	}
	target, err := w.treePaths(destination)
	if err != nil {
		return err
	}
	for name := range strings.SplitSeq(ignored, "\x00") {
		if name != "" && target.collides(strings.TrimSuffix(name, "/")) {
			return fmt.Errorf("workspace update would overwrite ignored path %q", name)
		}
	}
	return nil
}

type workspacePaths struct {
	files, dirs map[string]bool
}

func workspacePathKey(name string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(name)
	}
	return name
}

func (w workspaceGit) treePaths(trees ...string) (workspacePaths, error) {
	paths := workspacePaths{files: make(map[string]bool), dirs: make(map[string]bool)}
	for _, tree := range trees {
		names, err := w.run("", "ls-tree", "-rz", "--name-only", tree)
		if err != nil {
			return workspacePaths{}, err
		}
		for name := range strings.SplitSeq(names, "\x00") {
			if name == "" {
				continue
			}
			name = workspacePathKey(name)
			paths.files[name] = true
			for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
				paths.dirs[dir] = true
			}
		}
	}
	return paths, nil
}

func (p workspacePaths) collides(name string) bool {
	name = workspacePathKey(name)
	if p.files[name] || p.dirs[name] {
		return true
	}
	for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
		if p.files[dir] {
			return true
		}
	}
	return false
}

func snapshotRef(branch plumbing.ReferenceName, id string) plumbing.ReferenceName {
	digest := sha256.Sum256([]byte(string(branch) + "\x00" + id))
	return plumbing.ReferenceName(fmt.Sprintf("refs/singularity/snapshots/%x", digest))
}

func (r *Reflections) HasSnapshot(record Reflection) (bool, error) {
	ref, err := virtualgit.ManagedBranchRef(record.Name)
	if err != nil {
		return false, err
	}
	_, err = r.repo.Reference(snapshotRef(ref, record.ID), false)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return false, nil
	}
	return err == nil, err
}

func historyRef(ref string) string { return strings.Replace(ref, "/snapshots/", "/history/", 1) + "/" }

func (w workspaceGit) saveSnapshot(ref, base, captured string) error {
	if base == captured {
		_, err := w.run("", "update-ref", "-d", ref)
		return err
	}
	tree, err := w.run(fmt.Sprintf("040000 tree %s\tbase\n040000 tree %s\tworkspace\n", base, captured), "mktree")
	if err != nil {
		return err
	}
	// Keep five distinct recovery points independently of the checkout slot.
	old, err := w.run("", "for-each-ref", "--format=%(refname) %(objectname)", historyRef(ref))
	if err != nil {
		return err
	}
	var batch strings.Builder
	fmt.Fprintf(&batch, "update %s %s\nupdate %s1 %s\n", ref, tree, historyRef(ref), tree)
	index := 2
	for line := range strings.SplitSeq(old, "\n") {
		_, hash, ok := strings.Cut(line, " ")
		if ok && hash != tree && index <= 5 {
			fmt.Fprintf(&batch, "update %s%d %s\n", historyRef(ref), index, hash)
			index++
		}
	}
	_, err = w.run(batch.String(), "update-ref", "--stdin")
	return err
}

func (w workspaceGit) restoreTree(ref, target string) (string, bool, error) {
	snapshot, err := w.run("", "for-each-ref", "--format=%(objectname)", ref)
	if err != nil || snapshot == "" {
		return target, false, err
	}
	base, err := w.run("", "rev-parse", snapshot+":base")
	if err != nil {
		return "", false, err
	}
	if base != target {
		return "", false, fmt.Errorf("saved workspace is based on an older tree; the snapshot was preserved")
	}
	tree, err := w.run("", "rev-parse", snapshot+":workspace")
	return tree, true, err
}
