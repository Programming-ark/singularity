package main

import (
	"bytes"
	sg "github.com/Programming-ark/singularity/singularity"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestDailyWorkflow(t *testing.T) {
	t.Chdir(t.TempDir())
	var b bytes.Buffer
	call := func(args ...string) string {
		t.Helper()
		b.Reset()
		if err := run(args, &b); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return b.String()
	}
	if s := call("shell", "prompt"); s != "" {
		t.Fatal(s)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	policy := sg.RepositoryPolicy{RootBranch: "main", Domains: map[string]sg.DomainPolicy{"users": {Paths: []string{"users/**"}}, "finance": {Paths: []string{"finance/**"}, HandoffResolutionContext: "main"}}}
	policy.CrossDomain.Strategy = "handoff"
	must(sg.InitializeRepository(sg.PolicyPath, policy))
	for _, entry := range []string{"user.name=Tester", "user.email=test@example.com"} {
		k, v, _ := strings.Cut(entry, "=")
		must(exec.Command("git", "-C", ".singularity/repo", "config", k, v).Run())
	}
	call("start", "login", "--domain", "users")
	must(os.Mkdir("finance", 0755))
	must(os.Chdir("finance"))
	if s := call("shell", "prompt"); s != "(users/login)" {
		t.Fatal(s)
	}
	must(os.Chdir(".."))
	for _, v := range []string{"first", "second"} {
		must(os.MkdirAll("finance", 0755))
		must(os.WriteFile("finance/test", []byte(v), 0644))
		if s := call("status"); !strings.Contains(s, "handoff to finance") {
			t.Fatal(s)
		}
		if run([]string{"check"}, &b) == nil {
			t.Fatal("missed cross-domain edit")
		}
		call("workspace", "reset", "--untracked", "--apply")
	}
	if s := call("history"); strings.Count(s, "available") != 2 {
		t.Fatal(s)
	}
	call("undo", "--snapshot", "2")
	if _, err := os.Stat("finance/test"); !os.IsNotExist(err) {
		t.Fatal("preview changed file")
	}
	call("undo", "--snapshot", "2", "--apply")
	data, err := os.ReadFile("finance/test")
	must(err)
	if string(data) != "first" {
		t.Fatal(string(data))
	}
	call("commit", "-m", "test")
	if run([]string{"finish"}, &b) == nil {
		t.Fatal("expected handoff")
	}
	if s := call("shell", "prompt"); s != "(users/login out:1)" {
		t.Fatal(s)
	}
	if s := call("dashboard", "--json"); !strings.Contains(s, `"pending_in":1`) {
		t.Fatal(s)
	}
	call("switch", "finance")
	if s := call("shell", "prompt"); s != "(finance)" {
		t.Fatal(s)
	}
	call("switch", "main")
	if s := call("shell", "prompt"); s != "(main in:1)" {
		t.Fatal(s)
	}
	repo, err := sg.OpenReflections(sg.PolicyPath)
	must(err)
	o, err := repo.Overview()
	must(err)
	id := o.Incoming[0].ID
	if s := call("inbox"); !strings.Contains(s, id) {
		t.Fatal(s)
	}
	call("handoff", "approve", id, "--reason", "reviewed")
	call("switch", "login")
	call("finish")
	if s := call("shell", "prompt"); s != "(users/login)" {
		t.Fatal(s)
	}
}
