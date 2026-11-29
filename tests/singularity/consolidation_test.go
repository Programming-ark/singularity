package singularity_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Programming-ark/singularity/command/handoff"
	"github.com/Programming-ark/singularity/command/reflection"
	virtualgit "github.com/Programming-ark/singularity/git"
	"github.com/Programming-ark/singularity/singularity"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func TestConsolidateCurrentReflection(t *testing.T) {
	workdir := t.TempDir()
	t.Chdir(workdir)
	policy := singularity.RepositoryPolicy{
		RootBranch: "main",
		Domains: map[string]singularity.DomainPolicy{
			"users":   {Paths: []string{"users/**"}},
			"finance": {Paths: []string{"finance/**"}},
		},
	}
	policy.CrossDomain.Strategy = "handoff"
	if err := singularity.InitializeRepository(singularity.PolicyPath, policy); err != nil {
		t.Fatal(err)
	}
	if err := reflection.Run([]string{"create", "--name", "auth", "--domain", "users", "--description", "Implement auth"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	repoPath := filepath.Join(workdir, ".singularity", "repo")
	repo, err := gogit.PlainOpen(repoPath)
	if err != nil {
		t.Fatal(err)
	}
	target, err := virtualgit.ManagedBranchRef("users")
	if err != nil {
		t.Fatal(err)
	}
	if err := reflection.Run([]string{"consolidate"}, io.Discard); err == nil {
		t.Fatal("expected root context to be rejected")
	}
	if err := reflection.Run([]string{"context", "auth"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	var context bytes.Buffer
	if err := reflection.Run([]string{"context"}, &context); err != nil || !strings.Contains(context.String(), "auth") {
		t.Fatalf("unexpected active context: %v, %s", err, context.String())
	}
	tree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	commit := func(name string) plumbing.Hash {
		t.Helper()
		file := filepath.Join(repoPath, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("work"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := tree.Add(name); err != nil {
			t.Fatal(err)
		}
		hash, err := tree.Commit(name, &gogit.CommitOptions{
			Author: &object.Signature{Name: "Test", Email: "test@example.com"},
		})
		if err != nil {
			t.Fatal(err)
		}
		return hash
	}
	assertTarget := func(want plumbing.Hash) {
		t.Helper()
		ref, err := repo.Reference(target, false)
		if err != nil {
			t.Fatal(err)
		}
		if ref.Hash() != want {
			t.Fatalf("target points to %s, want %s", ref.Hash(), want)
		}
	}
	allowed := commit("users/auth/login.go")
	var out bytes.Buffer
	if err := reflection.Run([]string{"consolidate"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "ownership validated") || !strings.Contains(out.String(), "completed") {
		t.Fatalf("unexpected consolidation output: %s", out.String())
	}
	assertTarget(allowed)
	out.Reset()
	if err := reflection.Run([]string{"consolidate"}, &out); err != nil || !strings.Contains(out.String(), "already up to date") {
		t.Fatalf("unexpected repeat result: %v, %s", err, out.String())
	}
	crossDomainCommit := commit("finance/ledger.go")
	if err := handoff.Run([]string{"create", "finance"}, io.Discard); err == nil {
		t.Fatal("expected manual creation to be rejected")
	}
	for range 2 {
		out.Reset()
		if err := reflection.Run([]string{"consolidate"}, &out); err == nil || !strings.Contains(out.String(), "users → finance") {
			t.Fatalf("expected consolidation to report a handoff, got %v, %s", err, out.String())
		}
	}
	assertTarget(allowed)
	out.Reset()
	if err := reflection.Run([]string{"show", "--handoffs", "--output", "json", "auth"}, &out); err != nil {
		t.Fatal(err)
	}
	var details struct {
		Handoffs []singularity.Handoff `json:"handoffs"`
	}
	if err := json.Unmarshal(out.Bytes(), &details); err != nil {
		t.Fatal(err)
	}
	if len(details.Handoffs) != 1 || details.Handoffs[0].SourceCommit != crossDomainCommit.String() ||
		details.Handoffs[0].TargetDomain != "finance" || strings.Join(details.Handoffs[0].Paths, ",") != "finance/ledger.go" {
		t.Fatalf("unexpected handoffs: %+v", details.Handoffs)
	}
	if err := reflection.Run([]string{"archive", "auth"}, io.Discard); err == nil || !strings.Contains(err.Error(), "pending handoff") {
		t.Fatalf("expected pending handoff to prevent archive, got %v", err)
	}
	id := details.Handoffs[0].ID
	runHandoff := func(args ...string) string {
		t.Helper()
		var result bytes.Buffer
		if err := handoff.Run(args, &result); err != nil {
			t.Fatal(err)
		}
		return result.String()
	}
	if got := runHandoff("list", "--target", "finance", "--status", "pending"); !strings.Contains(got, id) {
		t.Fatalf("missing handoff in list: %s", got)
	}
	if err := handoff.Run([]string{"reason", id, "   "}, io.Discard); err == nil {
		t.Fatal("expected blank reason to be rejected")
	}
	runHandoff("reason", id, " Finance review ")
	var annotated singularity.Handoff
	if err := json.Unmarshal([]byte(runHandoff("show", "--output", "json", id)), &annotated); err != nil {
		t.Fatal(err)
	}
	want := details.Handoffs[0]
	want.Reason = "Finance review"
	if !reflect.DeepEqual(annotated, want) {
		t.Fatalf("attaching a reason should preserve other metadata: got %+v, want %+v", annotated, want)
	}
	for _, args := range [][]string{{"approve", id}, {"reject", id, "--reason", "  "}} {
		if err := handoff.Run(args, io.Discard); err == nil || !strings.Contains(err.Error(), "non-empty --reason") {
			t.Fatalf("expected a missing decision reason error, got %v", err)
		}
	}
	runHandoff("review", id, "--reviewer", "alice", "--notes", "Ownership validation passed.")
	var reviewed singularity.Handoff
	if err := json.Unmarshal([]byte(runHandoff("show", "--output", "json", id)), &reviewed); err != nil {
		t.Fatal(err)
	}
	if reviewed.Status != "Pending" || reviewed.Decision != nil || len(reviewed.Reviews) != 1 || reviewed.Reviews[0].Reviewer != "alice" {
		t.Fatalf("review should preserve pending status: %+v", reviewed)
	}
	runHandoff("approve", id, "--reason", "Reviewed")
	assertTarget(allowed)
	if err := handoff.Run([]string{"reject", id, "--reason", "Conflicting decision"}, io.Discard); err == nil {
		t.Fatal("expected rejection of an approved handoff to fail")
	}
	runHandoff("cancel", id)
	runHandoff("archive", id)
	var archived singularity.Handoff
	if err := json.Unmarshal([]byte(runHandoff("show", "--output", "json", id)), &archived); err != nil {
		t.Fatal(err)
	}
	if archived.Status != "Archived" || len(archived.History) != 3 || archived.History[0].Reason != "Reviewed" {
		t.Fatalf("unexpected handoff state: %+v", archived)
	}
	if archived.Decision == nil || archived.Decision.Outcome != "approved" || archived.Decision.Reason != "Reviewed" || len(archived.Reviews) != 1 {
		t.Fatalf("review and decision should survive archiving: %+v", archived)
	}
}
