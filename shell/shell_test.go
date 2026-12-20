package shell

import (
	sg "github.com/Programming-ark/singularity/singularity"
	"testing"
)

func TestPrompt(t *testing.T) {
	o := sg.Overview{Name: "main"}
	if got := Prompt(o); got != "(main)" {
		t.Fatal(got)
	}
	o = sg.Overview{Name: "auth", ID: "1", Domain: "users", Incoming: []sg.Handoff{{}}, Outgoing: []sg.Handoff{{Status: "Approved"}, {Status: "Rejected"}, {Status: "Pending"}}}
	if got := Prompt(o); got != "(users/auth in:1 out:1 rejected:1 approved:1)" {
		t.Fatal(got)
	}
}
