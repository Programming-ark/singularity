package singularity_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Programming-ark/singularity/command"
	"github.com/Programming-ark/singularity/command/reflection"
	"github.com/Programming-ark/singularity/singularity"
)

func TestWorkspaceCommands(t *testing.T) {
	t.Chdir(t.TempDir())
	policy := singularity.RepositoryPolicy{
		RootBranch: "main",
		Domains: map[string]singularity.DomainPolicy{
			"users": {Paths: []string{"users/**", ".gitignore"}},
		},
	}
	if err := singularity.InitializeRepository(singularity.PolicyPath, policy); err != nil {
		t.Fatal(err)
	}
	repository := filepath.Join(".singularity", "repo")
	gitOutput(t, repository, "config", "user.name", "Test")
	gitOutput(t, repository, "config", "user.email", "test@example.com")

	run := func(args ...string) (string, error) {
		t.Helper()
		var out bytes.Buffer
		switch args[0] {
		case "workspace":
			err := command.Workspace(args[1:], &out)
			return out.String(), err
		case "reflection":
			err := reflection.Run(args[1:], &out)
			return out.String(), err
		case "commit":
			err := command.Commit(args[1:], &out)
			return out.String(), err
		case "checkout":
			err := command.Checkout(args[1:], &out)
			return out.String(), err
		default:
			t.Fatalf("unknown test command %q", args[0])
			return "", nil
		}
	}
	ok := func(args ...string) string {
		t.Helper()
		output, err := run(args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return output
	}
	write := func(path, contents string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path, want string) {
		t.Helper()
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Fatalf("%s = %q, %v; want %q", path, got, err, want)
		}
	}
	remove := func(path string) {
		t.Helper()
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	containsAll := func(output string, values ...string) {
		t.Helper()
		for _, value := range values {
			if !strings.Contains(output, value) {
				t.Fatalf("expected %q in %s", value, output)
			}
		}
	}

	ok("reflection", "create", "--name", "baseline", "--domain", "users", "--description", "Seed tracked files")
	ok("checkout", "baseline")
	write("users/tracked.txt", "original")
	write("users/deleted.txt", "restore me")
	write(".gitignore", "ignored.txt\n")
	ok("commit", "-m", "Seed tracked files")
	ok("reflection", "consolidate")
	ok("checkout", "users")
	ok("reflection", "create", "--name", "test-reset", "--description", "Exercise reset")
	ok("reflection", "create", "--name", "advance-parent", "--description", "Add a parent file")
	ok("checkout", "advance-parent")
	write("users/parent.txt", "parent version")
	ok("commit", "-m", "Add parent file")
	ok("reflection", "consolidate")
	ok("checkout", "test-reset")

	write("users/parent.txt", "carried edit")
	write("users/tracked.txt", "reflection edit")
	write("scratch.txt", "draft")
	write("ignored.txt", "keep local")
	remove("users/deleted.txt")
	tips := gitOutput(t, repository, "for-each-ref", "--format=%(refname) %(objectname)", "refs/heads/")
	context := gitOutput(t, repository, "symbolic-ref", "HEAD")

	status := ok("workspace", "status")
	containsAll(status, "Modified", "Deleted", "Untracked", "scratch.txt", "users/deleted.txt", "users/parent.txt", "users/tracked.txt")
	if strings.Contains(status, "ignored.txt") {
		t.Fatalf("ignored file appeared in status: %s", status)
	}
	containsAll(ok("workspace", "diff", "--parent"), "diff --git", "-parent version", "+carried edit")

	containsAll(ok("workspace", "reset", "--untracked"), "Preview only", "scratch.txt", "users/parent.txt")
	read("scratch.txt", "draft")
	read("users/parent.txt", "carried edit")
	containsAll(ok("workspace", "reset", "--untracked", "--apply"), "Recovery snapshot saved")
	if _, err := os.Stat("scratch.txt"); !os.IsNotExist(err) {
		t.Fatalf("untracked reset failed to remove scratch.txt: %v", err)
	}
	read("users/parent.txt", "parent version")
	read("users/tracked.txt", "reflection edit")
	read("ignored.txt", "keep local")
	if _, err := os.Stat("users/deleted.txt"); !os.IsNotExist(err) {
		t.Fatalf("untracked reset unexpectedly restored a tracked deletion: %v", err)
	}

	containsAll(ok("workspace", "restore"), "Preview only", "scratch.txt")
	ok("workspace", "restore", "--apply")
	read("scratch.txt", "draft")
	read("users/parent.txt", "carried edit")

	containsAll(ok("workspace", "reset", "--tracked"), "Preview only", "users/tracked.txt", "users/deleted.txt")
	read("users/tracked.txt", "reflection edit")
	ok("workspace", "reset", "--tracked", "--apply")
	read("users/tracked.txt", "original")
	read("users/deleted.txt", "restore me")
	read("users/parent.txt", "carried edit")
	read("scratch.txt", "draft")
	read("ignored.txt", "keep local")

	remove("users/deleted.txt")
	write("users/deleted.txt/local.txt", "preserve collision")
	if _, err := run("workspace", "reset", "--tracked", "--apply"); err == nil {
		t.Fatal("tracked reset must refuse a collision with an untracked directory")
	}
	read("users/deleted.txt/local.txt", "preserve collision")
	if got := gitOutput(t, repository, "for-each-ref", "--format=%(refname) %(objectname)", "refs/heads/"); got != tips {
		t.Fatalf("workspace commands changed branch tips: %s", got)
	}
	if got := gitOutput(t, repository, "symbolic-ref", "HEAD"); got != context {
		t.Fatalf("workspace commands changed context to %s", got)
	}
}
