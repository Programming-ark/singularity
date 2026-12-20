package singularity

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
)

type Handoff struct {
	ID                string              `json:"id" yaml:"id"`
	SourceID          string              `json:"source_id" yaml:"source_id"`
	Source            string              `json:"source" yaml:"source"`
	SourceDomain      string              `json:"source_domain" yaml:"source_domain"`
	TargetDomain      string              `json:"target_domain" yaml:"target_domain"`
	ResolutionContext string              `json:"resolution_context" yaml:"resolution_context"`
	BaseCommit        string              `json:"base_commit" yaml:"base_commit"`
	SourceCommit      string              `json:"source_commit" yaml:"source_commit"`
	Paths             []string            `json:"paths" yaml:"paths"`
	Status            string              `json:"status" yaml:"status"`
	CreatedAt         time.Time           `json:"created_at" yaml:"created_at"`
	Reason            string              `json:"reason,omitempty" yaml:"reason,omitempty"`
	Reviews           []HandoffReview     `json:"reviews,omitempty" yaml:"reviews,omitempty"`
	Decision          *HandoffDecision    `json:"decision,omitempty" yaml:"decision,omitempty"`
	History           []HandoffTransition `json:"history,omitempty" yaml:"history,omitempty"`
}

type HandoffReview struct {
	Reviewer string    `json:"reviewer" yaml:"reviewer"`
	Notes    string    `json:"notes" yaml:"notes"`
	At       time.Time `json:"at" yaml:"at"`
}

type HandoffDecision struct {
	Outcome           string    `json:"outcome" yaml:"outcome"`
	Reason            string    `json:"reason" yaml:"reason"`
	At                time.Time `json:"at" yaml:"at"`
	Reviewer          string    `json:"reviewer,omitempty" yaml:"reviewer,omitempty"`
	ResolutionContext string    `json:"resolution_context,omitempty" yaml:"resolution_context,omitempty"`
	ContextCommit     string    `json:"context_commit,omitempty" yaml:"context_commit,omitempty"`
	PolicyRevision    string    `json:"policy_revision,omitempty" yaml:"policy_revision,omitempty"`
}

type HandoffTransition struct {
	Status string    `json:"status" yaml:"status"`
	Reason string    `json:"reason,omitempty" yaml:"reason,omitempty"`
	At     time.Time `json:"at" yaml:"at"`
}

func (r *Reflections) SetHandoffReason(id, reason string) (Handoff, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return Handoff{}, fmt.Errorf("handoff reason is required")
	}
	var result Handoff
	err := r.update(func(_ map[string]Reflection) error {
		records, err := r.readHandoffs()
		if err != nil {
			return err
		}
		record, err := findHandoff(records, id)
		if err != nil {
			return err
		}
		if record.Reason != reason {
			record.Reason = reason
			records[id] = record
			if err := writeRegistry(r.handoffPath(), records); err != nil {
				return err
			}
		}
		result = record
		return nil
	})
	return result, err
}

func (r *Reflections) ListHandoffs() ([]Handoff, error) {
	records, err := r.readHandoffs()
	if err != nil {
		return nil, err
	}
	result := make([]Handoff, 0, len(records))
	for _, id := range slices.Sorted(maps.Keys(records)) {
		result = append(result, records[id])
	}
	return result, nil
}

func (r *Reflections) ShowHandoff(id string) (Handoff, error) {
	records, err := r.readHandoffs()
	if err != nil {
		return Handoff{}, err
	}
	return findHandoff(records, id)
}

func (r *Reflections) AddHandoffReview(id, reviewer, notes string) (Handoff, error) {
	reviewer, notes = strings.TrimSpace(reviewer), strings.TrimSpace(notes)
	if reviewer == "" || notes == "" {
		return Handoff{}, fmt.Errorf("reviewer and review notes are required")
	}
	return r.updateHandoff(id, func(record *Handoff) error {
		record.Reviews = append(record.Reviews, HandoffReview{Reviewer: reviewer, Notes: notes, At: time.Now().UTC()})
		return nil
	})
}

func (r *Reflections) ChangeHandoffStatus(id, status, reason string) (Handoff, error) {
	reason = strings.TrimSpace(reason)
	decision := status == "Approved" || status == "Rejected"
	if decision && reason == "" {
		return Handoff{}, fmt.Errorf("%s requires a non-empty --reason", strings.ToLower(status))
	}
	return r.updateHandoff(id, func(record *Handoff) error {
		allowed := false
		switch status {
		case "Approved", "Rejected":
			allowed = record.Status == "Pending"
		case "Cancelled":
			allowed = record.Status == "Pending" || record.Status == "Approved"
		case "Archived":
			allowed = slices.Contains([]string{"Rejected", "Cancelled", "Completed"}, record.Status)
		default:
			return fmt.Errorf("unsupported handoff status %q", status)
		}
		if record.Status != status && !allowed {
			return fmt.Errorf("cannot mark handoff %s as %s from %s", id, status, record.Status)
		}
		event := HandoffTransition{Status: status, Reason: reason, At: time.Now().UTC()}
		if decision {
			resolution, err := r.handoffDecision(*record, event)
			if err != nil {
				return err
			}
			if record.Status == status && record.Decision != nil && record.Decision.PolicyRevision == resolution.PolicyRevision && record.Decision.ContextCommit == resolution.ContextCommit {
				return nil
			}
			record.Decision = resolution
		}
		if record.Status == status {
			if decision {
				record.History = append(record.History, event)
			}
			return nil
		}
		record.Status = status
		record.History = append(record.History, event)
		return nil
	})
}

func (r *Reflections) handoffDecision(record Handoff, event HandoffTransition) (*HandoffDecision, error) {
	contextTip, err := r.branchTip(record.ResolutionContext)
	if err != nil {
		return nil, fmt.Errorf("resolve handoff decision context: %w", err)
	}
	head, err := r.repo.Reference(plumbing.HEAD, false)
	if err != nil {
		return nil, err
	}
	if head.Type() != plumbing.SymbolicReference || head.Target() != contextTip.Name() {
		return nil, fmt.Errorf("handoff %s must be decided in context %q; run singularity checkout %s",
			record.ID, record.ResolutionContext, record.ResolutionContext)
	}
	account, err := user.Current()
	if err != nil {
		return nil, fmt.Errorf("identify local reviewer: %w", err)
	}
	if allowed := r.policy.Domains[record.TargetDomain].Reviewers; len(allowed) > 0 && !slices.Contains(allowed, account.Username) {
		return nil, fmt.Errorf("local account %q cannot decide handoffs for %q", account.Username, record.TargetDomain)
	}
	decision := event.decision()
	decision.Reviewer = account.Username
	decision.ResolutionContext = record.ResolutionContext
	decision.ContextCommit = contextTip.Hash().String()
	decision.PolicyRevision = r.policyRevision
	return decision, nil
}

func (event HandoffTransition) decision() *HandoffDecision {
	return &HandoffDecision{Outcome: strings.ToLower(event.Status), Reason: event.Reason, At: event.At}
}

func (r *Reflections) updateHandoff(id string, change func(*Handoff) error) (Handoff, error) {
	var result Handoff
	err := r.update(func(_ map[string]Reflection) error {
		records, err := r.readHandoffs()
		if err != nil {
			return err
		}
		record, err := findHandoff(records, id)
		if err != nil {
			return err
		}
		if err := change(&record); err != nil {
			return err
		}
		records[id] = record
		if err := writeRegistry(r.handoffPath(), records); err != nil {
			return err
		}
		result = record
		return nil
	})
	return result, err
}

func (r *Reflections) completeHandoffs(items []Handoff) error {
	if len(items) == 0 {
		return nil
	}
	records, err := r.readHandoffs()
	if err != nil {
		return err
	}
	for _, h := range items {
		h.Status = "Completed"
		h.History = append(h.History, HandoffTransition{Status: h.Status, At: time.Now().UTC(), Reason: "Consolidated into parent"})
		records[h.ID] = h
	}
	return writeRegistry(r.handoffPath(), records)
}

func findHandoff(records map[string]Handoff, id string) (Handoff, error) {
	if record, ok := records[id]; ok {
		return record, nil
	}
	return Handoff{}, fmt.Errorf("handoff %q does not exist", id)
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
	for id, record := range records {
		if record.ResolutionContext == "" {
			record.ResolutionContext = record.TargetDomain
			records[id] = record
		}
		if record.Decision != nil {
			continue
		}
		for i := len(record.History) - 1; i >= 0; i-- {
			event := record.History[i]
			if event.Status == "Approved" || event.Status == "Rejected" {
				record.Decision = event.decision()
				records[id] = record
				break
			}
		}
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
		if handoff.Status == "Pending" || handoff.Status == "Approved" {
			return fmt.Errorf("reflection %q has %s handoff %s", reflection.Name, strings.ToLower(handoff.Status), handoff.ID)
		}
	}
	return nil
}

// registerHandoffs runs under the reflection registry lock.
func handoffID(source, base, tip, domain string) string {
	digest := sha256.Sum256([]byte(strings.Join([]string{source, base, tip, domain}, "\x00")))
	return fmt.Sprintf("handoff-%x", digest[:12])
}

func (r *Reflections) registerHandoffs(source Reflection, base, tip plumbing.Hash, destinations map[string]map[string]struct{}) ([]Handoff, error) {
	records, err := r.readHandoffs()
	if err != nil {
		return nil, err
	}
	result := make([]Handoff, 0, len(destinations))
	changed := false
	for _, domain := range slices.Sorted(maps.Keys(destinations)) {
		id := handoffID(source.ID, base.String(), tip.String(), domain)
		record, exists := records[id]
		if !exists {
			resolution := strings.TrimSpace(r.policy.Domains[domain].HandoffResolutionContext)
			if resolution == "" {
				resolution = domain
			}
			if _, err := r.branchTip(resolution); err != nil {
				return nil, fmt.Errorf("invalid handoff resolution context for domain %q: %w", domain, err)
			}
			record = Handoff{
				ID: id, SourceID: source.ID, Source: source.Name, SourceDomain: source.Domain,
				TargetDomain: domain, ResolutionContext: resolution, BaseCommit: base.String(), SourceCommit: tip.String(),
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
