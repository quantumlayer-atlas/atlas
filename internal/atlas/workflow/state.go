// Package workflow implements the request lifecycle state machine.
package workflow

import (
	"errors"
	"sync"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
)

// ErrNotFound is returned when a workflow is not found.
var ErrNotFound = errors.New("workflow not found")

// ErrInvalidTransition is returned for invalid state transitions.
var ErrInvalidTransition = errors.New("invalid state transition")

// ErrAlreadyDecided is returned when a decision has already been made.
var ErrAlreadyDecided = errors.New("decision already submitted")

// ErrExpired is returned when an approval request has expired.
var ErrExpired = errors.New("approval request expired")

// Store is the interface for workflow persistence.
// In-memory implementation provided; can be replaced with Postgres.
type Store interface {
	// Save creates or updates a workflow
	Save(wf *domain.Workflow) error

	// Get retrieves a workflow by correlation ID
	Get(correlationID string) (*domain.Workflow, error)

	// GetPendingApprovals returns all workflows awaiting human approval
	GetPendingApprovals() ([]*domain.Workflow, error)

	// Delete removes a workflow (for cleanup)
	Delete(correlationID string) error
}

// InMemoryStore is an in-memory workflow store for PoC.
type InMemoryStore struct {
	mu        sync.RWMutex
	workflows map[string]*domain.Workflow
}

// NewInMemoryStore creates a new in-memory store.
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		workflows: make(map[string]*domain.Workflow),
	}
}

// Save creates or updates a workflow.
func (s *InMemoryStore) Save(wf *domain.Workflow) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	wf.UpdatedAt = time.Now()
	s.workflows[wf.CorrelationID] = wf
	return nil
}

// Get retrieves a workflow by correlation ID.
func (s *InMemoryStore) Get(correlationID string) (*domain.Workflow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	wf, ok := s.workflows[correlationID]
	if !ok {
		return nil, ErrNotFound
	}
	return wf, nil
}

// GetPendingApprovals returns all workflows awaiting human approval.
func (s *InMemoryStore) GetPendingApprovals() ([]*domain.Workflow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var pending []*domain.Workflow
	for _, wf := range s.workflows {
		if wf.State == domain.StatePendingApproval {
			pending = append(pending, wf)
		}
	}
	return pending, nil
}

// Delete removes a workflow.
func (s *InMemoryStore) Delete(correlationID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.workflows, correlationID)
	return nil
}

// ValidTransitions defines which state transitions are allowed.
var ValidTransitions = map[domain.WorkflowState][]domain.WorkflowState{
	domain.StateReceived:        {domain.StateClassified, domain.StateFailed},
	domain.StateClassified:      {domain.StateEvaluated, domain.StateFailed},
	domain.StateEvaluated:       {domain.StateExecuting, domain.StatePendingApproval, domain.StateRejected, domain.StateFailed},
	domain.StatePendingApproval: {domain.StateExecuting, domain.StateRejected, domain.StateFailed},
	domain.StateExecuting:       {domain.StateCompleted, domain.StateFailed},
	domain.StateCompleted:       {},
	domain.StateRejected:        {},
	domain.StateFailed:          {},
}

// CanTransition checks if a state transition is valid.
func CanTransition(from, to domain.WorkflowState) bool {
	allowed, ok := ValidTransitions[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}
