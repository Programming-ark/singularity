package singularity

import (
	"fmt"

	"github.com/go-git/go-git/v5/plumbing"
)

// SelectReflection makes the named reflection the active managed context.
func (r *Reflections) SelectReflection(identifier string) (Reflection, error) {
	var selected Reflection
	err := r.update(func(records map[string]Reflection) error {
		record, err := findReflection(records, identifier)
		if err != nil {
			return err
		}
		if record.Status != reflectionActive {
			return fmt.Errorf("reflection %q is %s", record.Name, record.Status)
		}
		tip, err := r.branchTip(record.Name)
		if err != nil {
			return err
		}
		if _, err := r.repo.CommitObject(tip.Hash()); err != nil {
			return fmt.Errorf("resolve reflection commit: %w", err)
		}
		if err := r.repo.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, tip.Name())); err != nil {
			return fmt.Errorf("select reflection %q: %w", record.Name, err)
		}
		selected = record
		return nil
	})
	return selected, err
}

// CurrentReflection resolves the active managed context to a reflection.
func (r *Reflections) CurrentReflection() (Reflection, error) {
	records, err := r.read()
	if err != nil {
		return Reflection{}, err
	}
	name, err := r.activeContext(records)
	if err != nil {
		return Reflection{}, err
	}
	if record, ok := records[name]; ok {
		return record, nil
	}
	return Reflection{}, fmt.Errorf("no active reflection; select one with singularity reflection context <name-or-id>")
}
