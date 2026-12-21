package command

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Programming-ark/singularity/singularity"
)

func authorWorkspace(t *testing.T, global string) *singularity.Reflections {
	t.Helper()
	root := t.TempDir()
	t.Chdir(root)
	path := filepath.Join(root, "global.gitconfig")
	if err := os.WriteFile(path, []byte(global), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", path)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_COUNT", "0")
	policy := singularity.RepositoryPolicy{RootBranch: "main", Domains: map[string]singularity.DomainPolicy{"users": {Paths: []string{"users/**"}}}}
	if err := singularity.InitializeRepository(singularity.PolicyPath, policy); err != nil {
		t.Fatal(err)
	}
	repo, err := singularity.OpenReflections(singularity.PolicyPath)
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestAuthorFirstCommitSetup(t *testing.T) {
	repo := authorWorkspace(t, "")
	if err := ensureAuthor(repo, nil, io.Discard); err == nil || !strings.Contains(err.Error(), "singularity config") {
		t.Fatalf("expected setup instructions for scripts, got %v", err)
	}
	if err := ensureAuthor(repo, strings.NewReader("First Last\n"), io.Discard); err == nil {
		t.Fatal("accepted incomplete answers")
	}
	if got, err := repo.Author(); err != nil || got != (singularity.Author{}) {
		t.Fatalf("cancelled setup changed the identity: %+v %v", got, err)
	}
	var prompts bytes.Buffer
	if err := ensureAuthor(repo, strings.NewReader("First Last\nfirst@example.test\n"), &prompts); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(prompts.String(), "Name: ") || !strings.Contains(prompts.String(), "Email: ") {
		t.Fatal(prompts.String())
	}
	if err := ensureAuthor(repo, nil, io.Discard); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"user.name": "First Last", "user.email": "first@example.test"} {
		var out bytes.Buffer
		if err := Config([]string{key}, &out); err != nil || out.String() != want+"\n" {
			t.Fatalf("%s = %q, %v", key, out.String(), err)
		}
	}
}

func TestAuthorInheritsMissingFields(t *testing.T) {
	const global = "[user]\n name = Git User\n"
	repo := authorWorkspace(t, global)
	var prompts bytes.Buffer
	if err := ensureAuthor(repo, strings.NewReader("dev@example.test\n"), &prompts); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(prompts.String(), "Name: ") || !strings.Contains(prompts.String(), "Email: ") {
		t.Fatal(prompts.String())
	}
	if err := Start([]string{"login", "--domain", "users"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("users", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("users/test", []byte("sample"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Commit([]string{"-m", "test"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	line, err := exec.Command("git", "-C", ".singularity/repo", "show", "-s", "--format=%an <%ae>", "HEAD").Output()
	if err != nil || strings.TrimSpace(string(line)) != "Git User <dev@example.test>" {
		t.Fatalf("unexpected author %q %v", line, err)
	}
	if err := os.WriteFile(os.Getenv("GIT_CONFIG_GLOBAL"), []byte("[user]\n name = Updated\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.Author(); err != nil || got.Name != "Updated" || got.Email != "dev@example.test" {
		t.Fatalf("expected inherited name, local email: %+v %v", got, err)
	}
}

func TestConfigLocalOverrides(t *testing.T) {
	const global = "[user]\n name = Global\n email = global@example.test\n"
	repo := authorWorkspace(t, global)
	if err := ensureAuthor(repo, nil, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"user.name", "Workspace Author"}, {"user.email", "author@example.test"}} {
		if err := Config(args, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"user.name", " "}, {"user.email", ""}, {"--global", "user.email", "bad"}, {"core.editor", "bad"}, {"--name", "bad", "--email", "x\ny"}, {"--name", "only"}} {
		if err := Config(args, io.Discard); err == nil {
			t.Fatalf("accepted %q", args)
		}
	}
	var out bytes.Buffer
	if err := Config(nil, &out); err != nil || !strings.Contains(out.String(), "Workspace Author") || !strings.Contains(out.String(), "author@example.test") {
		t.Fatalf("%q %v", out.String(), err)
	}
	if data, err := os.ReadFile(os.Getenv("GIT_CONFIG_GLOBAL")); err != nil || string(data) != global {
		t.Fatalf("global configuration changed: %q %v", data, err)
	}
}
