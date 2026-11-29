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
	for _, reject := range []bool{false, true} {
		name := "approved"
		if reject {
			name = "rejected"
		}
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			policy := singularity.RepositoryPolicy{
				RootBranch: "main",
				Domains: map[string]singularity.DomainPolicy{
					"users":   {Paths: []string{"users/**"}},
					"finance": {Paths: []string{"finance/**"}},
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
			assertBlocked := func(reason string) {
				t.Helper()
				if err := reflection.Run([]string{"consolidate"}, io.Discard); err == nil || !strings.Contains(err.Error(), reason) {
					t.Fatalf("expected %s consolidation, got %v", reason, err)
				}
				if got := gitOutput(t, repo, "rev-parse", parent.String()); got != base {
					t.Fatalf("blocked consolidation advanced the parent to %s", got)
				}
			}
			assertBlocked("blocked")
			var handoffs []singularity.Handoff
			if err := json.Unmarshal([]byte(run(handoff.Run, "list", "--output", "json")), &handoffs); err != nil {
				t.Fatal(err)
			}
			if len(handoffs) != 2 {
				t.Fatalf("expected two handoff requests, got %v", handoffs)
			}
			run(handoff.Run, "approve", handoffs[0].ID, "--reason", "Ownership review passed")
			assertBlocked("blocked")
			if reject {
				run(handoff.Run, "reject", handoffs[1].ID, "--reason", "Changes need another review")
				assertBlocked("rejected")
				return
			}
			run(handoff.Run, "approve", handoffs[1].ID, "--reason", "Ownership review passed")
			run(reflection.Run, "consolidate")
			if got := gitOutput(t, repo, "rev-parse", parent.String()); got != source {
				t.Fatalf("parent = %s, want whole approved commit %s", got, source)
			}
		})
	}
}
