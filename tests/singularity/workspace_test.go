package singularity_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Programming-ark/singularity/command"
	virtualgit "github.com/Programming-ark/singularity/git"
	"github.com/Programming-ark/singularity/singularity"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func TestCheckoutPreservesOneWorkspacePerContext(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git executable is required")
	}
	root := t.TempDir()
	t.Chdir(root)
	policy := singularity.RepositoryPolicy{
		RootBranch: "main",
		Protected:  []string{"release"},
		Domains: map[string]singularity.DomainPolicy{
			"users": {Paths: []string{"users/**"}}, "finance": {Paths: []string{"finance/**"}},
		},
	}
	if err := singularity.InitializeRepository(singularity.PolicyPath, policy); err != nil {
		t.Fatal(err)
	}
	repoPath := filepath.Join(root, ".singularity", "repo")
	initialRefs := gitOutput(t, repoPath, "for-each-ref", "--format=%(refname) %(objectname)", "refs/heads/")
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name, want string) {
		t.Helper()
		data, err := os.ReadFile(name)
		if err != nil || string(data) != want {
			t.Fatalf("read %s: %q, %v; want %q", name, data, err, want)
		}
	}
	absent := func(name string) {
		t.Helper()
		if _, err := os.Stat(name); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s should be absent: %v", name, err)
		}
	}
	checkout := func(name string) string {
		t.Helper()
		var out bytes.Buffer
		if err := command.Checkout([]string{name}, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	checkout("users")
	write("draft.txt", "first users draft")
	write(".gitignore", "ignored.txt\n")
	write("ignored.txt", "shared ignored file")
	if got := checkout("finance"); !strings.Contains(got, "Saved workspace for users") {
		t.Fatal(got)
	}
	absent("draft.txt")
	read("ignored.txt", "shared ignored file")
	write("draft.txt", "finance draft")
	write(".gitignore", "ignored.txt\n")
	checkout("users")
	read("draft.txt", "first users draft")
	write("draft.txt", "latest users draft")
	checkout("finance")
	read("draft.txt", "finance draft")
	checkout("users")
	read("draft.txt", "latest users draft")

	if got := gitOutput(t, repoPath, "for-each-ref", "--format=%(refname) %(objectname)", "refs/heads/"); got != initialRefs {
		t.Fatalf("workspace switches changed commit history or branches:\n%s", got)
	}
	refs := strings.Fields(gitOutput(t, repoPath, "for-each-ref", "--format=%(refname)", "refs/singularity/snapshots/"))
	if len(refs) != 2 {
		t.Fatalf("expected one snapshot per dirty context, got %v", refs)
	}
	drafts := make(map[string]bool)
	for _, ref := range refs {
		if kind := gitOutput(t, repoPath, "cat-file", "-t", ref); kind != "tree" {
			t.Fatalf("snapshot %s has object type %q, want tree", ref, kind)
		}
		files := strings.Fields(gitOutput(t, repoPath, "ls-tree", "-r", "--name-only", ref+":workspace"))
		if strings.Join(files, ",") != ".gitignore,draft.txt" {
			t.Fatalf("snapshot contains unexpected paths: %v", files)
		}
		drafts[gitOutput(t, repoPath, "show", ref+":workspace/draft.txt")] = true
	}
	if !drafts["latest users draft"] || !drafts["finance draft"] {
		t.Fatalf("unexpected snapshot contents: %v", drafts)
	}

	repo, err := gogit.PlainOpen(repoPath)
	if err != nil {
		t.Fatal(err)
	}
	usersHead, err := repo.Reference(plumbing.HEAD, false)
	if err != nil {
		t.Fatal(err)
	}
	finance, err := virtualgit.ManagedBranchRef("finance")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, finance)); err != nil {
		t.Fatal(err)
	}
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(repoPath, "new.txt"), "finance advanced")
	if _, err := worktree.Add("new.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Commit("Advance finance", &gogit.CommitOptions{Author: &object.Signature{Name: "Test", Email: "test@example.com"}}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Storer.SetReference(usersHead); err != nil {
		t.Fatal(err)
	}
	if err := command.Checkout([]string{"finance"}, io.Discard); err == nil || !strings.Contains(err.Error(), "older tree") {
		t.Fatalf("expected stale snapshot to block checkout, got %v", err)
	}
	read("draft.txt", "latest users draft")
	head, err := repo.Reference(plumbing.HEAD, false)
	if err != nil || head.Target() != usersHead.Target() {
		t.Fatalf("checkout changed active context: %v, %v", head, err)
	}
	release, err := virtualgit.ManagedBranchRef("release")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, release)); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(repoPath, "ignored.txt"), "tracked by release")
	if _, err := worktree.Add("ignored.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Commit("Track ignored file", &gogit.CommitOptions{Author: &object.Signature{Name: "Test", Email: "test@example.com"}}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Storer.SetReference(usersHead); err != nil {
		t.Fatal(err)
	}
	if err := command.Checkout([]string{"release"}, io.Discard); err == nil {
		t.Fatal("expected checkout to refuse overwriting the ignored file")
	}
	read("ignored.txt", "shared ignored file")
	read("draft.txt", "latest users draft")
}
