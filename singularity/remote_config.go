package singularity

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const configRef = "refs/heads/" + ConfigBranch

func tempConfigRepo() (string, func(), error) {
	dir, err := os.MkdirTemp("", "singularity-config-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	if _, err := remoteGit(dir, "init", "--quiet"); err != nil {
		cleanup()
		return "", nil, err
	}
	return dir, cleanup, nil
}

func fetchConfig(dir, origin string) error {
	if _, err := remoteGit(dir, "fetch", "--depth=1", "--no-tags", "--", origin, configRef); err != nil {
		return fmt.Errorf("fetch configuration branch %q: %w", ConfigBranch, err)
	}
	return validateConfigTree(dir, "FETCH_HEAD")
}

func validateConfigTree(dir, tree string) error {
	entries, err := remoteGit(dir, "ls-tree", "-rz", tree)
	if err != nil {
		return err
	}
	for entry := range strings.SplitSeq(strings.TrimSuffix(entries, "\x00"), "\x00") {
		metadata, name, _ := strings.Cut(entry, "\t")
		if !strings.HasPrefix(metadata, "100644 blob ") && !strings.HasPrefix(metadata, "100755 blob ") {
			return fmt.Errorf("configuration branch must contain regular files: %q", name)
		}
		if name != "policy.yaml" && !strings.HasPrefix(name, "config/") {
			return fmt.Errorf("unexpected file on configuration branch: %q", name)
		}
	}
	return nil
}

func downloadRemoteConfig(origin, destination string) (RepositoryPolicy, error) {
	dir, cleanup, err := tempConfigRepo()
	if err != nil {
		return RepositoryPolicy{}, err
	}
	defer cleanup()
	if err := fetchConfig(dir, origin); err != nil {
		return RepositoryPolicy{}, err
	}
	if _, err := remoteGit(dir, "read-tree", "FETCH_HEAD"); err != nil {
		return RepositoryPolicy{}, err
	}
	if _, err := remoteGit(dir, "checkout-index", "--all"); err != nil {
		return RepositoryPolicy{}, err
	}
	if err := copyRemoteConfig(dir, destination); err != nil {
		return RepositoryPolicy{}, err
	}
	return configPolicy(destination)
}

func optionalGitConfig(repo string, args ...string) (string, error) {
	value, err := remoteGit(repo, append([]string{"config"}, args...)...)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return "", nil
	}
	return value, err
}

// PushRemoteConfig publishes only the local policy and shared configuration.
func PushRemoteConfig(configPath string) error {
	origin, err := Origin(configPath)
	if err != nil {
		return err
	}
	dir, cleanup, err := tempConfigRepo()
	if err != nil {
		return err
	}
	defer cleanup()
	repo := filepath.Join(filepath.Dir(configPath), "repo")
	if err := copyRemoteConfig(filepath.Dir(configPath), dir); err != nil {
		return err
	}
	if _, err := configPolicy(dir); err != nil {
		return err
	}
	existing, err := remoteGit(dir, "ls-remote", "--heads", "--", origin, configRef)
	if err != nil {
		return err
	}
	if _, err := remoteGit(dir, "add", "--force", "--", "."); err != nil {
		return err
	}
	tree, err := remoteGit(dir, "write-tree")
	if err != nil {
		return err
	}
	expectedTip, _, _ := strings.Cut(existing, "\t")
	for _, key := range []string{"user.name", "user.email"} {
		value, err := optionalGitConfig(repo, "--get", key)
		if err != nil {
			return err
		}
		if value != "" {
			if _, err := remoteGit(dir, "config", "--local", key, value); err != nil {
				return err
			}
		}
	}
	commit, err := remoteGit(dir, "commit-tree", tree, "-m", "Snapshot Singularity configuration")
	if err != nil {
		return err
	}
	// Replace only the configuration branch, and reject concurrent changes.
	lease := "--force-with-lease=" + configRef + ":" + expectedTip
	_, err = remoteGit(dir, "push", lease, "--", origin, commit+":"+configRef)
	return err
}
