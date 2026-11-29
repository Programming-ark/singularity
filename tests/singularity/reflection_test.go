package singularity_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Programming-ark/singularity/command/reflection"
	virtualgit "github.com/Programming-ark/singularity/git"
	"github.com/Programming-ark/singularity/singularity"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func TestReflectionCommands(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	policy := singularity.RepositoryPolicy{
		RootBranch: "main",
		Domains: map[string]singularity.DomainPolicy{
			"users": {Paths: []string{"users/**"}},
		},
	}
	if err := singularity.InitializeRepository(singularity.PolicyPath, policy); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := reflection.Run(args, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	for _, extra := range [][]string{nil, {"--description", "   "}} {
		args := append([]string{"create", "--name", "missing-description", "--domain", "users"}, extra...)
		err := reflection.Run(args, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "description is required") {
			t.Fatalf("expected a description error, got %v", err)
		}
	}
	run("create", "--name", "user-signin", "--domain", "users", "--scope", "signin", "--scope", "jwt",
		"--description", "Implement sign-in", "--priority", "high")
	repo, err := gogit.PlainOpen(filepath.Join(dir, ".singularity", "repo"))
	if err != nil {
		t.Fatal(err)
	}
	refName, err := virtualgit.ManagedBranchRef("user-signin")
	if err != nil {
		t.Fatal(err)
	}
	root, err := repo.Reference(plumbing.HEAD, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, refName)); err != nil {
		t.Fatal(err)
	}
	run("create", "--name", "signin-tests", "--description", "Add sign-in tests")
	if err := repo.Storer.SetReference(root); err != nil {
		t.Fatal(err)
	}
	if err := reflection.Run([]string{"delete", "--force", "--reason", "test", "user-signin"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected deletion to fail while the reflection has a child")
	}
	if err := reflection.Run([]string{"delete", "signin-tests"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected deletion to require force and a reason")
	}
	got := run("list")
	for _, row := range []string{"NAME DOMAIN STATUS PARENT", "user-signin users Active users", "signin-tests users Active user-signin"} {
		found := false
		for _, line := range strings.Split(got, "\n") {
			found = found || strings.Join(strings.Fields(strings.Trim(line, "│")), " ") == row
		}
		if !found {
			t.Fatalf("missing row %q in %q", row, got)
		}
	}
	if _, err := repo.Reference(refName, false); err != nil {
		t.Fatal(err)
	}
	var record singularity.Reflection
	if err := json.Unmarshal([]byte(run("show", "--output", "json", "user-signin")), &record); err != nil {
		t.Fatal(err)
	}
	got = run("show", "--lineage", record.ID)
	for _, section := range []string{"┌─ reflection", "├ description", "├ tags", "├ lineage", "└── signin-tests"} {
		if !strings.Contains(got, section) {
			t.Fatalf("missing %q in %s", section, got)
		}
	}
	run("archive", "--reason", "Consolidated", record.ID)
	got = run("show", "--output", "yaml", "--lineage", record.ID)
	for _, value := range []string{"Archived", "signin-tests", "signin", "jwt", "Consolidated", "high"} {
		if !strings.Contains(got, value) {
			t.Fatalf("missing %q in %s", value, got)
		}
	}
	got = run("list", "--status", "archived", "--scope", "jwt", "--search", "implement", "--output", "json")
	if !strings.Contains(got, "user-signin") || strings.Contains(got, "signin-tests") {
		t.Fatalf("unexpected filtered list: %s", got)
	}
	if _, err := repo.Reference(refName, false); err != nil {
		t.Fatalf("archive removed the branch: %v", err)
	}
	run("delete", "--force", "--reason", "Remove test context", "signin-tests")
	run("delete", "--force", "--reason", "Remove test context", record.ID)
	if _, err := repo.Reference(refName, false); !errors.Is(err, plumbing.ErrReferenceNotFound) {
		t.Fatalf("expected branch removal, got %v", err)
	}
	if got := strings.TrimSpace(run("list", "--output", "json")); got != "[]" {
		t.Fatalf("expected no reflections after deletion, got %v", got)
	}
}
