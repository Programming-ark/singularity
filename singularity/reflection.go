package singularity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	virtualgit "github.com/Programming-ark/singularity/git"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"go.yaml.in/yaml/v3"
)

type Reflection struct {
	ID            string   `json:"id" yaml:"id"`
	Name          string   `json:"name" yaml:"name"`
	Domain        string   `json:"domain" yaml:"domain"`
	Status        string   `json:"status" yaml:"status"`
	Parent        string   `json:"parent" yaml:"parent"`
	Scopes        []string `json:"scopes,omitempty" yaml:"scopes,omitempty"`
	Description   string   `json:"description,omitempty" yaml:"description,omitempty"`
	Priority      string   `json:"priority" yaml:"priority"`
	ArchiveReason string   `json:"archive_reason,omitempty" yaml:"archive_reason,omitempty"`
}

const (
	reflectionActive   = "Active"
	reflectionArchived = "Archived"
)

type Reflections struct {
	policy         RepositoryPolicy
	policyRevision string
	repo           *gogit.Repository
	path           string
}

func OpenReflections(configPath string) (*Reflections, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("read repository policy (run singularity reflection from an initialized workspace root): %w", err)
	}
	var policy RepositoryPolicy
	if err := yaml.Unmarshal(data, &policy); err != nil {
		return nil, fmt.Errorf("decode repository policy: %w", err)
	}
	dir := filepath.Dir(configPath)
	repo, err := gogit.PlainOpen(filepath.Join(dir, "repo"))
	if err != nil {
		return nil, fmt.Errorf("open managed Git repository: %w", err)
	}
	return &Reflections{policy: policy, policyRevision: fmt.Sprintf("sha256:%x", sha256.Sum256(data)),
		repo: repo, path: filepath.Join(dir, "reflections.json")}, nil
}

func (r *Reflections) List() ([]Reflection, error) {
	records, err := r.read()
	if err != nil {
		return nil, err
	}
	var result []Reflection
	for _, name := range slices.Sorted(maps.Keys(records)) {
		result = append(result, records[name])
	}
	return result, nil
}

func (r *Reflections) Show(name string) (Reflection, error) {
	records, err := r.read()
	if err != nil {
		return Reflection{}, err
	}
	return findReflection(records, name)
}

func (r *Reflections) DomainOwnedPaths(domain string) []string {
	return slices.Clone(r.policy.Domains[domain].Paths)
}

func (r *Reflections) Create(draft Reflection) error {
	name, domain := strings.TrimSpace(draft.Name), strings.TrimSpace(draft.Domain)
	description := strings.TrimSpace(draft.Description)
	if description == "" {
		return fmt.Errorf("reflection description is required (--description)")
	}
	priority := draft.Priority
	if priority == "" {
		priority = "normal"
	}
	if !slices.Contains([]string{"low", "normal", "high", "critical"}, priority) {
		return fmt.Errorf("invalid priority %q", priority)
	}
	ref, err := virtualgit.ManagedBranchRef(name)
	if err != nil {
		return err
	}
	return r.update(func(records map[string]Reflection) error {
		if _, exists := records[name]; exists {
			return fmt.Errorf("reflection %q already exists", name)
		}
		if _, exists := r.policy.Domains[name]; exists || name == r.policy.RootBranch || slices.Contains(r.policy.Protected, name) {
			return fmt.Errorf("%q is already a repository context", name)
		}
		parent, err := r.activeContext(records)
		if err != nil {
			return err
		}
		if parent == "" {
			if domain == "" {
				return fmt.Errorf("active context has no owning domain; specify --domain")
			}
			parent = domain
		}
		owner := parent
		if record, exists := records[parent]; exists {
			if record.Status != reflectionActive {
				return fmt.Errorf("parent reflection %q is archived", parent)
			}
			owner = record.Domain
		}
		if _, exists := r.policy.Domains[owner]; !exists {
			return fmt.Errorf("parent %q has no owning domain", parent)
		}
		if domain != "" && domain != owner {
			return fmt.Errorf("parent %q belongs to domain %q", parent, owner)
		}
		parentRef, err := virtualgit.ManagedBranchRef(parent)
		if err != nil {
			return err
		}
		base, err := r.repo.Reference(parentRef, true)
		if err != nil {
			return fmt.Errorf("resolve parent %q: %w", parent, err)
		}
		if _, err := r.repo.Reference(ref, false); err == nil {
			return fmt.Errorf("managed branch for %q already exists", name)
		} else if !errors.Is(err, plumbing.ErrReferenceNotFound) {
			return err
		}
		if err := virtualgit.CreateManagedBranch(r.repo, name, base.Hash()); err != nil {
			return err
		}
		var uniqueScopes []string
		for _, scope := range draft.Scopes {
			if scope = strings.TrimSpace(scope); scope != "" && !slices.Contains(uniqueScopes, scope) {
				uniqueScopes = append(uniqueScopes, scope)
			}
		}
		records[name] = Reflection{
			ID: "ref-" + rand.Text(), Name: name, Domain: owner, Parent: parent,
			Status: reflectionActive, Scopes: uniqueScopes, Priority: priority,
			Description: description,
		}
		if err := r.write(records); err != nil {
			return errors.Join(err, r.repo.Storer.RemoveReference(ref))
		}
		return nil
	})
}

func (r *Reflections) Archive(identifier, reason string, force bool) error {
	return r.update(func(records map[string]Reflection) error {
		record, err := findReflection(records, identifier)
		if err != nil {
			return err
		}
		if record.Status == reflectionArchived {
			return nil
		}
		if record.Status == "Blocked" && !force {
			return fmt.Errorf("reflection %q is blocked; resolve the block or specify --force", record.Name)
		}
		if !force {
			if err := r.checkPendingHandoffs(record); err != nil {
				return err
			}
		}
		record.Status = reflectionArchived
		record.ArchiveReason = strings.TrimSpace(reason)
		records[record.Name] = record
		return r.write(records)
	})
}

func (r *Reflections) Delete(identifier, reason string, force bool) error {
	if !force || strings.TrimSpace(reason) == "" {
		return fmt.Errorf("permanent deletion requires --force and a non-empty --reason")
	}
	return r.update(func(records map[string]Reflection) error {
		target, err := findReflection(records, identifier)
		if err != nil {
			return err
		}
		name := target.Name
		if err := r.checkPendingHandoffs(target); err != nil {
			return err
		}
		for _, record := range records {
			if record.Parent == name {
				return fmt.Errorf("reflection %q is the parent of %q", name, record.Name)
			}
		}
		ref, err := virtualgit.ManagedBranchRef(name)
		if err != nil {
			return err
		}
		head, err := r.repo.Reference(plumbing.HEAD, false)
		if err != nil {
			return err
		}
		if head.Target() == ref {
			return fmt.Errorf("cannot delete the active reflection %q", name)
		}
		branch, err := r.repo.Reference(ref, false)
		if err != nil {
			return err
		}
		savedRef := snapshotRef(ref, target.ID)
		snapshot, err := r.repo.Reference(savedRef, false)
		if err != nil && !errors.Is(err, plumbing.ErrReferenceNotFound) {
			return err
		}
		if err := r.repo.Storer.RemoveReference(ref); err != nil {
			return err
		}
		if snapshot != nil {
			if err := r.repo.Storer.RemoveReference(savedRef); err != nil {
				return errors.Join(err, r.repo.Storer.SetReference(branch))
			}
		}
		delete(records, name)
		if err := r.write(records); err != nil {
			if snapshot != nil {
				err = errors.Join(err, r.repo.Storer.SetReference(snapshot))
			}
			return errors.Join(err, r.repo.Storer.SetReference(branch))
		}
		return nil
	})
}

func (r *Reflections) activeContext(records map[string]Reflection) (string, error) {
	head, err := r.repo.Reference(plumbing.HEAD, false)
	if err != nil {
		return "", err
	}
	names := append(slices.Collect(maps.Keys(r.policy.Domains)), slices.Collect(maps.Keys(records))...)
	for _, name := range names {
		ref, err := virtualgit.ManagedBranchRef(name)
		if err == nil && head.Target() == ref {
			return name, nil
		}
	}
	return "", nil
}

func findReflection(records map[string]Reflection, name string) (Reflection, error) {
	record, exists := records[name]
	if exists {
		return record, nil
	}
	for _, record := range records {
		if record.ID == name {
			return record, nil
		}
	}
	return Reflection{}, fmt.Errorf("reflection %q does not exist", name)
}

func (r *Reflections) update(fn func(map[string]Reflection) error) (err error) {
	lock := r.path + ".lock"
	if err := os.Mkdir(lock, 0o700); err != nil {
		return fmt.Errorf("lock reflection registry: %w", err)
	}
	defer func() { err = errors.Join(err, os.Remove(lock)) }()
	records, err := r.read()
	if err != nil {
		return err
	}
	return fn(records)
}

func (r *Reflections) read() (map[string]Reflection, error) {
	records := make(map[string]Reflection)
	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return records, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read reflection registry: %w", err)
	}
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("decode reflection registry: %w", err)
	}
	if records == nil {
		return nil, fmt.Errorf("invalid reflection registry: expected an object")
	}
	for name, record := range records {
		if record.ID == "" {
			digest := sha256.Sum256([]byte(name))
			record.ID = fmt.Sprintf("ref-legacy-%x", digest[:8])
		}
		if record.Priority == "" {
			record.Priority = "normal"
		}
		records[name] = record
	}
	return records, nil
}

func (r *Reflections) write(records map[string]Reflection) error {
	return writeRegistry(r.path, records)
}

func writeRegistry(path string, records any) error {
	file, err := os.CreateTemp(filepath.Dir(path), "registry-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := errors.Join(encoder.Encode(records), file.Close()); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("publish registry %s: %w", path, err)
	}
	return nil
}
