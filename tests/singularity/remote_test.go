package singularity_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Programming-ark/singularity/singularity"
)

func TestRemoteCloneAndConfigPublication(t *testing.T) {
	root := t.TempDir()
	upstream := filepath.Join(root, "upstream.git")
	gitOutput(t, root, "init", "--bare", upstream)
	source := filepath.Join(root, "source")
	requireRemoteOK(t, os.Mkdir(source, 0o755))
	gitOutput(t, source, "init", "-b", "main")
	gitOutput(t, source, "config", "user.name", "Test User")
	gitOutput(t, source, "config", "user.email", "test@example.test")
	requireRemoteOK(t, os.WriteFile(filepath.Join(source, "README.md"), []byte("project source\n"), 0o644))
	gitOutput(t, source, "add", "README.md")
	gitOutput(t, source, "commit", "-m", "Seed source")
	gitOutput(t, source, "push", upstream, "main")
	sourceTip := gitOutput(t, source, "rev-parse", "HEAD")
	t.Chdir(source)
	imported := filepath.Join(root, "imported")
	report, err := singularity.Analyze(imported)
	requireRemoteOK(t, err)
	if !strings.Contains(report, "project") {
		t.Fatal(report)
	}
	assertRemoteFile(t, filepath.Join(imported, "README.md"), "project source\n")

	configPath := filepath.Join(root, "local", singularity.PolicyPath)
	requireRemoteOK(t, singularity.InitializeRepository(configPath, singularity.RepositoryPolicy{
		RootBranch: "main",
		Domains:    map[string]singularity.DomainPolicy{"users": {Paths: []string{"users/**"}}},
	}))
	state := filepath.Dir(configPath)
	repo := filepath.Join(state, "repo")
	gitOutput(t, repo, "config", "user.name", "Test User")
	gitOutput(t, repo, "config", "user.email", "test@example.test")
	requireRemoteOK(t, os.Mkdir(filepath.Join(state, "config"), 0o755))
	configFile := filepath.Join(state, "config", "shared.yaml")
	requireRemoteOK(t, os.WriteFile(configFile, []byte("value: one\n"), 0o644))
	requireRemoteOK(t, os.WriteFile(filepath.Join(state, "reflections.json"), []byte("{}\n"), 0o644))
	requireRemoteOK(t, singularity.SetOrigin(configPath, upstream))
	origin, err := singularity.Origin(configPath)
	requireRemoteOK(t, err)
	if origin != upstream {
		t.Fatalf("origin = %q, want %q", origin, upstream)
	}
	requireRemoteOK(t, singularity.PushRemoteConfig(configPath))
	configRef := "refs/heads/" + singularity.ConfigBranch
	configTip := gitOutput(t, upstream, "rev-parse", configRef)
	if got := gitOutput(t, upstream, "rev-list", "--parents", "-n", "1", configRef); got != configTip {
		t.Fatalf("initial config commit contains unexpected history: %s", got)
	}
	if got := gitOutput(t, upstream, "ls-tree", "-r", "--name-only", configRef); strings.ReplaceAll(got, "\r\n", "\n") != "config/shared.yaml\npolicy.yaml" {
		t.Fatalf("unexpected remote config files: %s", got)
	}

	cloned := filepath.Join(root, "cloned")
	_, err = singularity.CloneRemote(upstream, cloned)
	requireRemoteOK(t, err)
	clonedPolicy := filepath.Join(cloned, singularity.PolicyPath)
	clonedState := filepath.Dir(clonedPolicy)
	clonedRepo := filepath.Join(clonedState, "repo")
	if got := gitOutput(t, clonedRepo, "rev-parse", "HEAD"); got != sourceTip {
		t.Fatalf("clone checked out %s, want %s", got, sourceTip)
	}
	clonedOrigin, err := singularity.Origin(clonedPolicy)
	requireRemoteOK(t, err)
	if clonedOrigin != upstream {
		t.Fatalf("cloned origin = %q, want %q", clonedOrigin, upstream)
	}
	refs := gitOutput(t, clonedRepo, "for-each-ref", "--format=%(refname)")
	if strings.Contains(refs, singularity.ConfigBranch) || !strings.Contains(refs, "refs/remotes/origin/main") {
		t.Fatalf("unexpected clone refs: %s", refs)
	}
	assertRemoteFile(t, filepath.Join(cloned, "README.md"), "project source\n")
	clonedFile := filepath.Join(clonedState, "config", "shared.yaml")
	assertRemoteFile(t, clonedFile, "value: one\n")
	reflections, err := singularity.OpenReflections(clonedPolicy)
	requireRemoteOK(t, err)
	_, err = reflections.Checkout("users")
	requireRemoteOK(t, err)

	requireRemoteOK(t, os.WriteFile(configFile, []byte("value: two\n"), 0o644))
	requireRemoteOK(t, singularity.PushRemoteConfig(configPath))
	replacementTip := gitOutput(t, upstream, "rev-parse", configRef)
	if replacementTip == configTip || gitOutput(t, upstream, "rev-list", "--count", configRef) != "1" {
		t.Fatal("configuration update must replace the previous snapshot with a single commit")
	}
	if got := gitOutput(t, upstream, "show", configRef+":config/shared.yaml"); got != "value: two" {
		t.Fatalf("remote configuration contains %q, want the updated snapshot", got)
	}
	secondClone := filepath.Join(root, "second-clone")
	_, err = singularity.CloneRemote(upstream, secondClone)
	requireRemoteOK(t, err)
	assertRemoteFile(t, filepath.Join(secondClone, ".singularity", "config", "shared.yaml"), "value: two\n")
	if got := gitOutput(t, upstream, "rev-parse", "refs/heads/main"); got != sourceTip {
		t.Fatalf("configuration push modified source branch: %s", got)
	}

	requireRemoteOK(t, reflections.SyncSource("push", "users"))
	if err := reflections.SyncSource("pull", "users"); err == nil {
		t.Fatal("updated active context")
	}
	peer, err := singularity.OpenReflections(filepath.Join(secondClone, singularity.PolicyPath))
	requireRemoteOK(t, err)
	requireRemoteOK(t, peer.SyncSource("pull", "users"))
	requireRemoteOK(t, os.WriteFile(filepath.Join(source, "new.txt"), []byte("new"), 0644))
	gitOutput(t, source, "add", "new.txt")
	gitOutput(t, source, "commit", "-m", "Advance main")
	gitOutput(t, source, "push", upstream, "main")
	requireRemoteOK(t, peer.SyncSource("update", "users"))
	_, err = peer.Checkout("users")
	requireRemoteOK(t, err)
	assertRemoteFile(t, filepath.Join(secondClone, "new.txt"), "new")

	missing := filepath.Join(root, "missing")
	_, err = singularity.CloneRemote(source, missing)
	if err == nil || !strings.Contains(err.Error(), "fetch configuration branch") {
		t.Fatalf("clone with missing config returned %v", err)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("failed clone left a destination: %v", err)
	}
}

func requireRemoteOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func assertRemoteFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	requireRemoteOK(t, err)
	if got := strings.ReplaceAll(string(data), "\r\n", "\n"); got != want {
		t.Fatalf("%s contains %q, want %q", path, got, want)
	}
}
