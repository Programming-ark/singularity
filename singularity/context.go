package singularity

import "fmt"

// SelectReflection makes the named reflection the active managed context.
func (r *Reflections) SelectReflection(identifier string) (Reflection, error) {
	record, err := r.Show(identifier)
	if err != nil {
		return Reflection{}, err
	}
	_, err = r.Checkout(record.ID)
	return record, err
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
