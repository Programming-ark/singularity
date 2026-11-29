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
	stateDir, err := filepath.Abs(filepath.Dir(r.path))
	if err != nil {
		return err
	}
	staging, err := os.MkdirTemp(stateDir, "checkout-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	w := workspaceGit{root: filepath.Dir(stateDir), gitDir: filepath.Join(stateDir, "repo", ".git"), index: filepath.Join(staging, "index")}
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
	for _, tree := range []string{base, destination} {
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

func (w workspaceGit) run(input string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"--git-dir=" + w.gitDir, "--work-tree=" + w.root}, args...)...)
	cmd.Dir = w.root
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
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

func (w workspaceGit) protectIgnoredFiles(destination string) error {
	ignored, err := w.run("", "ls-files", "--others", "--ignored", "--exclude-standard", "-z")
	if err != nil || ignored == "" {
		return err
	}
	target, err := w.run("", "ls-tree", "-rz", "--name-only", destination)
	if err != nil {
		return err
	}
	key := func(name string) string {
		if runtime.GOOS == "windows" {
			return strings.ToLower(name)
		}
		return name
	}
	files, dirs := make(map[string]bool), make(map[string]bool)
	for name := range strings.SplitSeq(target, "\x00") {
		files[key(name)] = true
		for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
			dirs[key(dir)] = true
		}
	}
	for name := range strings.SplitSeq(ignored, "\x00") {
		if name == "" {
			continue
		}
		entry := key(strings.TrimSuffix(name, "/"))
		collision := files[entry] || dirs[entry]
		for dir := path.Dir(entry); !collision && dir != "."; dir = path.Dir(dir) {
			collision = files[dir]
		}
		if collision {
			return fmt.Errorf("checkout would overwrite ignored workspace path %q", name)
		}
	}
	return nil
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

func (w workspaceGit) saveSnapshot(ref, base, captured string) error {
	if base == captured {
		_, err := w.run("", "update-ref", "-d", ref)
		return err
	}
	tree, err := w.run(fmt.Sprintf("040000 tree %s\tbase\n040000 tree %s\tworkspace\n", base, captured), "mktree")
	if err != nil {
		return err
	}
	_, err = w.run("", "update-ref", ref, tree)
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
		return "", false, fmt.Errorf("saved workspace is based on an older tree; checkout stopped and the snapshot was preserved")
	}
	tree, err := w.run("", "rev-parse", snapshot+":workspace")
	return tree, true, err
}
