package singularity

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
)

type Handoff struct {
	ID           string    `json:"id" yaml:"id"`
	SourceID     string    `json:"source_id" yaml:"source_id"`
	Source       string    `json:"source" yaml:"source"`
	SourceDomain string    `json:"source_domain" yaml:"source_domain"`
	TargetDomain string    `json:"target_domain" yaml:"target_domain"`
	BaseCommit   string    `json:"base_commit" yaml:"base_commit"`
	SourceCommit string    `json:"source_commit" yaml:"source_commit"`
	Paths        []string  `json:"paths" yaml:"paths"`
	Status       string    `json:"status" yaml:"status"`
	CreatedAt    time.Time `json:"created_at" yaml:"created_at"`
}

func (r *Reflections) handoffPath() string {
	return filepath.Join(filepath.Dir(r.path), "handoffs.json")
}

func (r *Reflections) readHandoffs() (map[string]Handoff, error) {
	records := make(map[string]Handoff)
	data, err := os.ReadFile(r.handoffPath())
	if errors.Is(err, os.ErrNotExist) {
		return records, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read handoff registry: %w", err)
	}
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("decode handoff registry: %w", err)
	}
	if records == nil {
		return nil, fmt.Errorf("invalid handoff registry: expected an object")
	}
	return records, nil
}

// Handoffs lists the handoffs registered for a reflection ID.
func (r *Reflections) Handoffs(reflectionID string) ([]Handoff, error) {
	records, err := r.readHandoffs()
	if err != nil {
		return nil, err
	}
	result := []Handoff{}
	for _, id := range slices.Sorted(maps.Keys(records)) {
		if records[id].SourceID == reflectionID {
			result = append(result, records[id])
		}
	}
	return result, nil
}

func (r *Reflections) checkPendingHandoffs(reflection Reflection) error {
	records, err := r.Handoffs(reflection.ID)
	if err != nil {
		return err
	}
	for _, handoff := range records {
		if handoff.Status == "Pending" {
			return fmt.Errorf("reflection %q has pending handoff %s", reflection.Name, handoff.ID)
		}
	}
	return nil
}

// registerHandoffs runs under the reflection registry lock.
func (r *Reflections) registerHandoffs(source Reflection, base, tip plumbing.Hash, destinations map[string]map[string]struct{}) ([]Handoff, error) {
	records, err := r.readHandoffs()
	if err != nil {
		return nil, err
	}
	result := make([]Handoff, 0, len(destinations))
	changed := false
	for _, domain := range slices.Sorted(maps.Keys(destinations)) {
		key := fmt.Sprintf("%s\x00%s\x00%s\x00%s", source.ID, base, tip, domain)
		digest := sha256.Sum256([]byte(key))
		id := fmt.Sprintf("handoff-%x", digest[:12])
		record, exists := records[id]
		if !exists {
			record = Handoff{
				ID: id, SourceID: source.ID, Source: source.Name, SourceDomain: source.Domain,
				TargetDomain: domain, BaseCommit: base.String(), SourceCommit: tip.String(),
				Paths: slices.Sorted(maps.Keys(destinations[domain])), Status: "Pending", CreatedAt: time.Now().UTC(),
			}
			records[id] = record
			changed = true
		}
		result = append(result, record)
	}
	if changed {
		if err := writeRegistry(r.handoffPath(), records); err != nil {
			return nil, err
		}
	}
	return result, nil
}
