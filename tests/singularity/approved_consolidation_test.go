package singularity_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Programming-ark/singularity/command"
	"github.com/Programming-ark/singularity/command/handoff"
	"github.com/Programming-ark/singularity/command/reflection"
	virtualgit "github.com/Programming-ark/singularity/git"
	"github.com/Programming-ark/singularity/singularity"
)

func TestConsolidationRequiresAllHandoffApprovals(t *testing.T) {
	for _, tc := range []struct {
		name, mode string
		reject     bool
	}{
		{"wait approved", "wait", false},
		{"wait rejected", "wait", true},
		{"split approved", "split", false},
		{"split rejected", "split", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			policy := singularity.RepositoryPolicy{
				RootBranch: "main",
				Domains: map[string]singularity.DomainPolicy{
					"users":   {Paths: []string{"users/**"}},
					"finance": {Paths: []string{"finance/**"}, HandoffResolutionContext: "main"},
					"billing": {Paths: []string{"billing/**"}},
				},
			}
			policy.CrossDomain.Strategy = "handoff"
			if err := singularity.InitializeRepository(singularity.PolicyPath, policy); err != nil {
				t.Fatal(err)
			}
			repo := filepath.Join(".singularity", "repo")
			gitOutput(t, repo, "config", "user.name", "Test")
			gitOutput(t, repo, "config", "user.email", "test@example.com")
			parent, err := virtualgit.ManagedBranchRef("users")
			if err != nil {
				t.Fatal(err)
			}
			base := gitOutput(t, repo, "rev-parse", parent.String())
			run := func(cmd func([]string, io.Writer) error, args ...string) string {
				t.Helper()
				var out bytes.Buffer
				if err := cmd(args, &out); err != nil {
					t.Fatal(err)
				}
				return out.String()
			}
			run(reflection.Run, "create", "--name", "auth", "--domain", "users", "--description", "Update sign-in")
			run(command.Checkout, "auth")
			for _, dir := range []string{"users", "finance", "billing"} {
				if err := os.Mkdir(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "change.txt"), []byte(dir), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			run(command.Commit, "-m", "Record cross-domain workspace")
			source := gitOutput(t, repo, "rev-parse", "HEAD")
			if got := gitOutput(t, repo, "ls-tree", "-r", "--name-only", source); got != "billing/change.txt\nfinance/change.txt\nusers/change.txt" {
				t.Fatalf("unexpected committed tree: %q", got)
			}
			consolidate := []string{"consolidate", "--handoff-mode", tc.mode}
			stagedParent := base
			if tc.mode == "split" {
				if got := run(reflection.Run, consolidate...); !strings.Contains(got, "in-domain changes applied") {
					t.Fatalf("split did not report partial application: %s", got)
				}
				stagedParent = gitOutput(t, repo, "rev-parse", parent.String())
				if stagedParent == base {
					t.Fatal("split did not advance the parent with in-domain work")
				}
				if got := gitOutput(t, repo, "ls-tree", "-r", "--name-only", parent.String()); got != "users/change.txt" {
					t.Fatalf("split leaked cross-domain changes into parent: %q", got)
				}
			}
			assertWithheld := func(reason string) {
				t.Helper()
				if tc.mode == "split" {
					if got := run(reflection.Run, consolidate...); !strings.Contains(got, "in-domain changes applied") {
						t.Fatalf("expected split progress: %s", got)
					}
				} else if err := reflection.Run(consolidate, io.Discard); err == nil || !strings.Contains(err.Error(), reason) {
					t.Fatalf("expected %s consolidation, got %v", reason, err)
				}
				if got := gitOutput(t, repo, "rev-parse", parent.String()); got != stagedParent {
					t.Fatalf("retry advanced the parent before approval to %s", got)
				}
			}
			assertWithheld("blocked")
			var handoffs []singularity.Handoff
			if err := json.Unmarshal([]byte(run(handoff.Run, "list", "--output", "json")), &handoffs); err != nil {
				t.Fatal(err)
			}
			if len(handoffs) != 2 {
				t.Fatalf("expected two handoff requests, got %v", handoffs)
			}
			for _, request := range handoffs {
				want := request.TargetDomain
				if want == "finance" {
					want = "main"
				}
				if request.ResolutionContext != want {
					t.Fatalf("handoff for %s has context %q, want %q", request.TargetDomain, request.ResolutionContext, want)
				}
			}
			if err := handoff.Run([]string{"approve", handoffs[0].ID, "--reason", "Ownership review passed"}, io.Discard); err == nil || !strings.Contains(err.Error(), "must be decided in context") {
				t.Fatalf("expected decision from source context to fail, got %v", err)
			}
			run(command.Checkout, handoffs[0].ResolutionContext)
			run(handoff.Run, "approve", handoffs[0].ID, "--reason", "Ownership review passed")
			run(command.Checkout, "auth")
			assertWithheld("blocked")
			if tc.reject {
				run(command.Checkout, handoffs[1].ResolutionContext)
				run(handoff.Run, "reject", handoffs[1].ID, "--reason", "Changes need another review")
				run(command.Checkout, "auth")
				assertWithheld("rejected")
				return
			}
			run(command.Checkout, handoffs[1].ResolutionContext)
			run(handoff.Run, "approve", handoffs[1].ID, "--reason", "Ownership review passed")
			run(command.Checkout, "auth")
			run(reflection.Run, consolidate...)
			wantTree := gitOutput(t, repo, "rev-parse", source+"^{tree}")
			if got := gitOutput(t, repo, "rev-parse", parent.String()+"^{tree}"); got != wantTree {
				t.Fatalf("parent tree = %s, want full approved tree %s", got, wantTree)
			}
			if got := run(reflection.Run, consolidate...); !strings.Contains(got, "already up to date") {
				t.Fatalf("finished consolidation should be idempotent: %s", got)
			}
			if tc.mode == "split" {
				if err := os.WriteFile(filepath.Join("users", "next.txt"), []byte("next"), 0o644); err != nil {
					t.Fatal(err)
				}
				run(command.Commit, "-m", "Record more in-domain work")
				run(reflection.Run, consolidate...)
				if got := gitOutput(t, repo, "show", parent.String()+":users/next.txt"); got != "next" {
					t.Fatalf("subsequent consolidation lost new work: %q", got)
				}
			}
		})
	}
}
