package singularity_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	virtualgit "github.com/Programming-ark/singularity/git"
	"github.com/Programming-ark/singularity/singularity"
)

func TestInitializeRepository(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), singularity.PolicyPath)
	policy := singularity.RepositoryPolicy{
		RootBranch: "main",
		Domains:    map[string]singularity.DomainPolicy{"users": {Paths: []string{"users/**"}}},
		Protected:  []string{"release"},
	}
	if err := singularity.InitializeRepository(configPath, policy); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(configPath); err != nil {
		t.Fatal(err)
	}
	repoPath := filepath.Join(filepath.Dir(configPath), "repo")
	head := gitOutput(t, repoPath, "symbolic-ref", "HEAD")
	root, err := virtualgit.ManagedBranchRef("main")
	if err != nil || head != root.String() {
		t.Fatalf("unexpected HEAD %s, want %s (error: %v)", head, root, err)
	}
	tip := gitOutput(t, repoPath, "rev-parse", "HEAD")
	if got := gitOutput(t, repoPath, "rev-list", "--parents", "-n", "1", "HEAD"); got != tip {
		t.Fatalf("initial commit must have no parents, got %q", got)
	}
	if got := gitOutput(t, repoPath, "ls-tree", "-r", "HEAD"); got != "" {
		t.Fatalf("initial commit must have an empty tree, got %q", got)
	}
	if got := gitOutput(t, repoPath, "show", "-s", "--format=%s", "HEAD"); got != "Initialize Singularity governance" {
		t.Fatalf("unexpected initial commit subject: %q", got)
	}
	refs := strings.Fields(gitOutput(t, repoPath, "for-each-ref", "--format=%(refname)", "refs/heads/"))
	var wantRefs []string
	for _, logical := range []string{"main", "users", "release"} {
		ref, err := virtualgit.ManagedBranchRef(logical)
		if err != nil {
			t.Fatal(err)
		}
		wantRefs = append(wantRefs, ref.String())
	}
	slices.Sort(wantRefs)
	if !slices.Equal(refs, wantRefs) {
		t.Fatalf("managed branches = %v, want %v", refs, wantRefs)
	}
	for _, ref := range refs {
		if !strings.HasPrefix(ref, "refs/heads/sg-") {
			t.Fatalf("logical branch leaked into physical namespace: %s", ref)
		}
		if got := gitOutput(t, repoPath, "rev-parse", ref); got != tip {
			t.Fatalf("%s points to %s, want %s", ref, got, tip)
		}
	}
}

func TestInitializeRepositoryRollsBackInvalidBranch(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), singularity.PolicyPath)
	policy := singularity.RepositoryPolicy{RootBranch: "main", Protected: []string{"invalid branch"}}
	if err := singularity.InitializeRepository(configPath, policy); err == nil {
		t.Fatal("expected invalid branch to fail initialization")
	}
	if _, err := os.Stat(configPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("policy should not exist after failure, got %v", err)
	}
	entries, err := os.ReadDir(filepath.Dir(configPath))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("unexpected files after failed initialization: %v", entries)
	}
}
