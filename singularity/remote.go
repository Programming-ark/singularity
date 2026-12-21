package singularity

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	virtualgit "github.com/Programming-ark/singularity/git"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"go.yaml.in/yaml/v3"
)

const ConfigBranch = "singularity-config"

func SetOrigin(configPath, origin string) error {
	origin, err := normalizeOrigin(origin)
	if err != nil {
		return err
	}
	if _, err := OpenReflections(configPath); err != nil {
		return err
	}
	repo := filepath.Join(filepath.Dir(configPath), "repo")
	_, err = remoteGit(repo, "config", "--local", "--replace-all", "remote.origin.url", origin)
	return err
}

func Origin(configPath string) (string, error) {
	if _, err := OpenReflections(configPath); err != nil {
		return "", err
	}
	repo := filepath.Join(filepath.Dir(configPath), "repo")
	origin, err := remoteGit(repo, "config", "--local", "--get", "remote.origin.url")
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return "", fmt.Errorf("no origin configured; run singularity remote set-origin <url>")
	}
	return origin, err
}

// CloneRemote stages the workspace beside its destination before making it visible.
func CloneRemote(origin, destination string) (string, error) {
	origin, err := normalizeOrigin(origin)
	if err != nil {
		return "", err
	}
	if destination == "" {
		name := strings.TrimRight(strings.ReplaceAll(origin, "\\", "/"), "/")
		destination = strings.TrimSuffix(name[strings.LastIndexAny(name, "/:")+1:], ".git")
		if destination == "" || destination == "." || destination == ".." {
			return "", fmt.Errorf("provide a destination directory")
		}
	}
	return cloneWorkspace(origin, destination, downloadRemoteConfig)
}

func cloneWorkspace(origin, destination string, load func(string, string) (RepositoryPolicy, error)) (string, error) {
	target, err := filepath.Abs(destination)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(target); err == nil {
		return "", fmt.Errorf("clone destination already exists: %s", target)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	staging, err := os.MkdirTemp(filepath.Dir(target), ".singularity-clone-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	state := filepath.Join(staging, ".singularity")
	if err := os.Mkdir(state, 0o755); err != nil {
		return "", err
	}
	policy, err := load(origin, state)
	if err != nil {
		return "", err
	}
	if err := cloneSource(staging, state, origin, policy); err != nil {
		return "", err
	}
	if err := os.Rename(staging, target); err != nil {
		return "", fmt.Errorf("publish clone: %w", err)
	}
	return target, nil
}

func cloneSource(root, state, origin string, policy RepositoryPolicy) error {
	repoPath := filepath.Join(state, "repo")
	if _, err := remoteGit(state, "init", "--quiet", "repo"); err != nil {
		return err
	}
	branch := policy.RootBranch
	if _, err := remoteGit(repoPath, "remote", "add", "-t", branch, "origin", origin); err != nil {
		return err
	}
	tracking := "refs/remotes/origin/" + branch
	if _, err := remoteGit(repoPath, "fetch", "--no-tags", "origin", "refs/heads/"+branch+":"+tracking); err != nil {
		return fmt.Errorf("fetch project root %q: %w", branch, err)
	}
	repo, err := gogit.PlainOpen(repoPath)
	if err != nil {
		return err
	}
	ref, err := repo.Reference(plumbing.ReferenceName(tracking), true)
	if err != nil {
		return err
	}
	names := append([]string{branch}, policy.Protected...)
	names = append(names, slices.Sorted(maps.Keys(policy.Domains))...)
	for _, name := range names {
		if err := virtualgit.CreateManagedBranch(repo, name, ref.Hash()); err != nil {
			return err
		}
	}
	rootRef, err := virtualgit.ManagedBranchRef(branch)
	if err != nil {
		return err
	}
	if err := repo.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, rootRef)); err != nil {
		return err
	}
	w := workspaceGit{root: root, gitDir: filepath.Join(repoPath, ".git"), index: filepath.Join(state, "clone-index")}
	defer os.Remove(w.index)
	if err := w.validateTree(ref.Hash().String()); err != nil {
		return err
	}
	_, err = w.run("", "read-tree", "--reset", "-u", ref.Hash().String())
	return err
}

func normalizeOrigin(origin string) (string, error) {
	if strings.TrimSpace(origin) != origin || origin == "" || strings.HasPrefix(origin, "-") || strings.ContainsAny(origin, "\x00\r\n") {
		return "", fmt.Errorf("invalid origin URL or path")
	}
	if !strings.Contains(origin, ":") {
		return filepath.Abs(origin)
	}
	return origin, nil
}

func remoteGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-c", "protocol.ext.allow=never"}, args...)...)
	cmd.Dir, cmd.Stdin = dir, os.Stdin
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "GIT_CONFIG", "GIT_DIR", "GIT_COMMON_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_NAMESPACE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES":
			continue
		}
		cmd.Env = append(cmd.Env, entry)
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %s: %w", args[0], strings.TrimSpace(stderr.String()), err)
	}
	return strings.TrimSuffix(string(output), "\n"), nil
}

func configPolicy(state string) (RepositoryPolicy, error) {
	var policy RepositoryPolicy
	data, err := os.ReadFile(filepath.Join(state, "policy.yaml"))
	if err != nil {
		return policy, err
	}
	if err := yaml.Unmarshal(data, &policy); err != nil {
		return policy, fmt.Errorf("decode repository policy: %w", err)
	}
	if strings.TrimSpace(policy.RootBranch) != policy.RootBranch || len(policy.Domains) == 0 {
		return policy, fmt.Errorf("policy requires a root branch and at least one domain")
	}
	names := append([]string{policy.RootBranch}, policy.Protected...)
	names = append(names, slices.Sorted(maps.Keys(policy.Domains))...)
	for _, name := range names {
		if name == ConfigBranch {
			return policy, fmt.Errorf("%q is reserved for remote configuration", name)
		}
		if _, err := virtualgit.ManagedBranchRef(name); err != nil {
			return policy, err
		}
	}
	return policy, nil
}

func copyRemoteConfig(source, destination string) error {
	copyFile := func(src, dst string) error {
		info, err := os.Lstat(src)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("configuration must contain regular files: %s", src)
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	}
	if err := copyFile(filepath.Join(source, "policy.yaml"), filepath.Join(destination, "policy.yaml")); err != nil {
		return err
	}
	config := filepath.Join(source, "config")
	info, err := os.Lstat(config)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("configuration path is not a directory: %s", config)
	}
	return filepath.WalkDir(config, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.EqualFold(strings.TrimRight(entry.Name(), ". "), ".git") {
			return fmt.Errorf("reserved configuration path: %s", path)
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.Mkdir(target, 0o755)
		}
		return copyFile(path, target)
	})
}
