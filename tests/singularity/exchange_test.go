package singularity_test

import (
	sg "github.com/Programming-ark/singularity/singularity"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewExchange(t *testing.T) {
	root := t.TempDir()
	if _, err := exec.LookPath("ssh-keygen"); err != nil {
		t.Skip("ssh-keygen unavailable")
	}
	key := filepath.Join(root, "review")
	if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key).CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	fingerprint, err := exec.Command("ssh-keygen", "-lf", key+".pub").Output()
	requireRemoteOK(t, err)
	pub, err := os.ReadFile(key + ".pub")
	requireRemoteOK(t, err)
	allowed := filepath.Join(root, "allowed")
	requireRemoteOK(t, os.WriteFile(allowed, append([]byte("tester "), pub...), 0600))
	policy := sg.RepositoryPolicy{RootBranch: "main", Domains: map[string]sg.DomainPolicy{
		"users":   {Paths: []string{"users/**"}},
		"finance": {Paths: []string{"finance/**"}, ReviewerKeys: []string{strings.Fields(string(fingerprint))[1]}},
	}}
	policy.CrossDomain.Strategy = "handoff"
	upstream := filepath.Join(root, "remote.git")
	gitOutput(t, root, "init", "--bare", upstream)
	setup := func(name string) *sg.Reflections {
		path := filepath.Join(root, name, sg.PolicyPath)
		requireRemoteOK(t, sg.InitializeRepository(path, policy))
		requireRemoteOK(t, sg.SetOrigin(path, upstream))
		dir := filepath.Join(filepath.Dir(path), "repo")
		for k, v := range map[string]string{"user.name": "Tester", "user.email": "test@example.com", "gpg.format": "ssh", "user.signingkey": filepath.ToSlash(key), "gpg.ssh.allowedSignersFile": filepath.ToSlash(allowed)} {
			gitOutput(t, dir, "config", k, v)
		}
		repo, err := sg.OpenReflections(path)
		requireRemoteOK(t, err)
		return repo
	}
	a, b := setup("a"), setup("b")
	requireRemoteOK(t, a.Create(sg.Reflection{Name: "login", Domain: "users", Description: "Test"}))
	_, err = a.Checkout("login")
	requireRemoteOK(t, err)
	requireRemoteOK(t, os.Mkdir(filepath.Join(root, "a", "finance"), 0755))
	requireRemoteOK(t, os.WriteFile(filepath.Join(root, "a", "finance", "test"), []byte("proposal"), 0644))
	_, err = a.CommitWorkspace("Cross domain")
	requireRemoteOK(t, err)
	result, err := a.Consolidate(sg.HandoffWait)
	requireRemoteOK(t, err)
	id := result.Handoffs[0].ID
	requireRemoteOK(t, a.PublishHandoff(id))
	requireRemoteOK(t, b.ReceiveHandoff(id))
	diff, err := b.HandoffDiff(id)
	requireRemoteOK(t, err)
	if !strings.Contains(diff, "+proposal") {
		t.Fatal(diff)
	}
	_, err = b.Checkout("finance")
	requireRemoteOK(t, err)
	_, err = b.ChangeHandoffStatus(id, "Approved", "Reviewed")
	requireRemoteOK(t, err)
	requireRemoteOK(t, b.PublishHandoff(id))
	requireRemoteOK(t, a.ReceiveHandoff(id))
	result, err = a.Consolidate(sg.HandoffWait)
	requireRemoteOK(t, err)
	if !result.Changed {
		t.Fatal("signed approval did not unblock consolidation")
	}
}
