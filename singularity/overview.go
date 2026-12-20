package singularity

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	virtualgit "github.com/Programming-ark/singularity/git"
	"github.com/go-git/go-git/v5/plumbing"
)

type Overview struct {
	Name, Domain, Parent, ID string
	Incoming, Outgoing       []Handoff
}

// DiscoverPolicy walks upward only for read-only commands.
func DiscoverPolicy() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		path := filepath.Join(dir, PolicyPath)
		if _, err := os.Stat(path); err == nil {
			return path, nil
		} else if !os.IsNotExist(err) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no Singularity workspace found")
		}
		dir = parent
	}
}

// Overview reads metadata only. Root and protected contexts can resolve handoffs too.
func (r *Reflections) Overview() (Overview, error) {
	var o Overview
	records, err := r.read()
	if err != nil {
		return o, err
	}
	name, err := r.activeContext(records)
	if err != nil {
		return o, err
	}
	if name == "" {
		head, err := r.repo.Reference(plumbing.HEAD, false)
		if err != nil {
			return o, err
		}
		for _, candidate := range append(slices.Clone(r.policy.Protected), r.policy.RootBranch) {
			ref, err := virtualgit.ManagedBranchRef(candidate)
			if err == nil && head.Target() == ref {
				name = candidate
				break
			}
		}
		if name == "" {
			return o, fmt.Errorf("unknown managed context")
		}
	}
	o.Name = name
	if rec, ok := records[name]; ok {
		o.Domain, o.Parent, o.ID = rec.Domain, rec.Parent, rec.ID
	} else if _, ok := r.policy.Domains[name]; ok {
		o.Domain = name
	}
	items, err := r.ListHandoffs()
	if err != nil {
		return o, err
	}
	o.filter(items)
	return o, nil
}

func (o *Overview) filter(items []Handoff) {
	for _, h := range items {
		if h.Status == "Pending" && h.ResolutionContext == o.Name {
			o.Incoming = append(o.Incoming, h)
		}
		if o.ID != "" && h.SourceID == o.ID && slices.Contains([]string{"Pending", "Approved", "Rejected"}, h.Status) {
			o.Outgoing = append(o.Outgoing, h)
		}
	}
}

func (r *Reflections) Ownership(path, domain string) (string, bool) {
	var matches []string
	for name, rule := range r.policy.Domains {
		if ownsPath(rule.Paths, path) {
			matches = append(matches, name)
		}
	}
	switch len(matches) {
	case 0:
		return "unowned", false
	case 1:
		owner := matches[0]
		if domain == "" || owner == domain {
			return owner, true
		}
		if r.policy.CrossDomain.Strategy == "handoff" {
			return "handoff to " + owner, false
		}
		return "blocked by policy (" + owner + ")", false
	default:
		slices.Sort(matches)
		return fmt.Sprintf("ambiguous %v", matches), false
	}
}

func (r *Reflections) Domains() []string { return slices.Sorted(maps.Keys(r.policy.Domains)) }
