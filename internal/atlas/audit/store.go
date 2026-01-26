// Package audit implements append-only audit logging.
//
// CRITICAL: Audit records are IMMUTABLE.
// Once written, records cannot be modified or deleted.
// This provides a tamper-evident trail of all governance decisions.
package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/util"
)

// EventType represents the type of audit event.
type EventType string

const (
	EventRequestReceived        EventType = "REQUEST_RECEIVED"
	EventRequestValidated       EventType = "REQUEST_VALIDATED"
	EventIntentClassified       EventType = "INTENT_CLASSIFIED"
	EventDecisionMade           EventType = "DECISION_MADE"
	EventVeilApplied            EventType = "VEIL_TRANSFORMATION_APPLIED"
	EventHumanApprovalRequested EventType = "HUMAN_APPROVAL_REQUESTED"
	EventHumanDecisionReceived  EventType = "HUMAN_DECISION_RECEIVED"
	EventActionExecuted         EventType = "ACTION_EXECUTED"
	EventActionFailed           EventType = "ACTION_FAILED"
	EventResponseSent           EventType = "RESPONSE_SENT"
	EventRequestExpired         EventType = "REQUEST_EXPIRED"

	// TrueLayer integration events
	EventTrueLayerAuthStarted   EventType = "TRUELAYER_AUTH_STARTED"
	EventTrueLayerAuthCompleted EventType = "TRUELAYER_AUTH_COMPLETED"
	EventTrueLayerAuthFailed    EventType = "TRUELAYER_AUTH_FAILED"
	EventTrueLayerConnected     EventType = "TRUELAYER_CONNECTED"
	EventTokenRefreshed         EventType = "TRUELAYER_TOKEN_REFRESHED"
	EventTrueLayerDataFetched   EventType = "TRUELAYER_DATA_FETCHED"

	// AI assist events (advisory only - does not affect PDP decisions)
	EventAIAssistBriefCreated EventType = "AIASSIST_APPROVAL_BRIEF_CREATED"
	EventAIModeChanged        EventType = "AI_MODE_CHANGED"
)

// Event is an immutable audit record.
type Event struct {
	// EventID is a unique identifier
	EventID string `json:"event_id"`

	// CorrelationID links events to a request
	CorrelationID string `json:"correlation_id"`

	// Timestamp when the event occurred
	Timestamp string `json:"timestamp"`

	// Type of event
	Type EventType `json:"event_type"`

	// AgentID if applicable
	AgentID string `json:"agent_id,omitempty"`

	// CustomerRef if applicable (note: may be hashed for export)
	CustomerRef string `json:"customer_ref,omitempty"`

	// HumanID if a human was involved
	HumanID string `json:"human_id,omitempty"`

	// Payload contains event-specific data
	Payload map[string]any `json:"payload,omitempty"`

	// PrevHash is the hash of the previous event (for chain integrity)
	PrevHash string `json:"prev_hash,omitempty"`

	// Hash is the SHA256 hash of this event (excluding this field)
	Hash string `json:"hash,omitempty"`
}

// Store is the interface for audit storage.
// CRITICAL: Implementation must be append-only.
type Store interface {
	// Append adds a new event to the ledger
	Append(event *Event) error

	// GetByCorrelationID returns all events for a correlation ID
	GetByCorrelationID(correlationID string) ([]*Event, error)

	// Query returns events matching the filter
	Query(filter QueryFilter) ([]*Event, error)

	// GetAll returns all events (use with caution)
	GetAll() ([]*Event, error)

	// GetLastHash returns the hash of the most recent event
	GetLastHash() string
}

// QueryFilter specifies criteria for querying audit events.
type QueryFilter struct {
	CorrelationID string
	AgentID       string
	CustomerRef   string
	EventType     EventType
	FromTime      *time.Time
	ToTime        *time.Time
	Limit         int
	Offset        int
}

// InMemoryStore is an in-memory, append-only audit store.
// In production, replace with a proper database with write-once semantics.
type InMemoryStore struct {
	mu            sync.RWMutex
	events        []*Event
	byCorrelation map[string][]*Event
	lastHash      string
	hashChain     bool
	logger        *slog.Logger
}

// NewInMemoryStore creates a new in-memory audit store.
func NewInMemoryStore(enableHashChain bool, logger *slog.Logger) *InMemoryStore {
	if logger == nil {
		logger = slog.Default()
	}
	return &InMemoryStore{
		events:        make([]*Event, 0),
		byCorrelation: make(map[string][]*Event),
		hashChain:     enableHashChain,
		logger:        logger,
	}
}

// Append adds a new event to the ledger.
// CRITICAL: This is append-only. Events cannot be modified after creation.
func (s *InMemoryStore) Append(event *Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Set event ID and timestamp if not provided
	if event.EventID == "" {
		event.EventID = util.GenerateEventID()
	}
	if event.Timestamp == "" {
		event.Timestamp = util.NowISO()
	}

	// Add hash chain if enabled
	if s.hashChain {
		event.PrevHash = s.lastHash
		event.Hash = computeEventHash(event)
		s.lastHash = event.Hash
	}

	// Append (never modify existing)
	s.events = append(s.events, event)

	// Index by correlation ID
	if event.CorrelationID != "" {
		s.byCorrelation[event.CorrelationID] = append(
			s.byCorrelation[event.CorrelationID],
			event,
		)
	}

	s.logger.Debug("audit event appended",
		"event_id", event.EventID,
		"type", event.Type,
		"correlation_id", event.CorrelationID,
	)

	return nil
}

// GetByCorrelationID returns all events for a correlation ID.
func (s *InMemoryStore) GetByCorrelationID(correlationID string) ([]*Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	events, ok := s.byCorrelation[correlationID]
	if !ok {
		return []*Event{}, nil
	}
	return events, nil
}

// Query returns events matching the filter.
func (s *InMemoryStore) Query(filter QueryFilter) ([]*Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*Event

	for _, event := range s.events {
		if matchesFilter(event, filter) {
			result = append(result, event)
		}
	}

	// Apply limit and offset
	if filter.Offset > 0 && filter.Offset < len(result) {
		result = result[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(result) {
		result = result[:filter.Limit]
	}

	return result, nil
}

// GetAll returns all events.
func (s *InMemoryStore) GetAll() ([]*Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.events, nil
}

// GetLastHash returns the hash of the most recent event.
func (s *InMemoryStore) GetLastHash() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastHash
}

func matchesFilter(event *Event, filter QueryFilter) bool {
	if filter.CorrelationID != "" && event.CorrelationID != filter.CorrelationID {
		return false
	}
	if filter.AgentID != "" && event.AgentID != filter.AgentID {
		return false
	}
	if filter.CustomerRef != "" && event.CustomerRef != filter.CustomerRef {
		return false
	}
	if filter.EventType != "" && event.Type != filter.EventType {
		return false
	}
	if filter.FromTime != nil {
		eventTime, _ := util.ParseISO(event.Timestamp)
		if eventTime.Before(*filter.FromTime) {
			return false
		}
	}
	if filter.ToTime != nil {
		eventTime, _ := util.ParseISO(event.Timestamp)
		if eventTime.After(*filter.ToTime) {
			return false
		}
	}
	return true
}

// computeEventHash computes a SHA256 hash of the event (excluding the hash field).
func computeEventHash(event *Event) string {
	// Create a copy without the hash field
	hashInput := struct {
		EventID       string         `json:"event_id"`
		CorrelationID string         `json:"correlation_id"`
		Timestamp     string         `json:"timestamp"`
		Type          EventType      `json:"event_type"`
		AgentID       string         `json:"agent_id,omitempty"`
		CustomerRef   string         `json:"customer_ref,omitempty"`
		HumanID       string         `json:"human_id,omitempty"`
		Payload       map[string]any `json:"payload,omitempty"`
		PrevHash      string         `json:"prev_hash,omitempty"`
	}{
		EventID:       event.EventID,
		CorrelationID: event.CorrelationID,
		Timestamp:     event.Timestamp,
		Type:          event.Type,
		AgentID:       event.AgentID,
		CustomerRef:   event.CustomerRef,
		HumanID:       event.HumanID,
		Payload:       event.Payload,
		PrevHash:      event.PrevHash,
	}

	data, _ := json.Marshal(hashInput)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// VerifyChain verifies the integrity of the hash chain.
func (s *InMemoryStore) VerifyChain() (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.hashChain {
		return true, nil
	}

	var prevHash string
	for i, event := range s.events {
		// Verify prev_hash links correctly
		if event.PrevHash != prevHash {
			s.logger.Error("chain broken",
				"event_index", i,
				"expected_prev", prevHash,
				"actual_prev", event.PrevHash,
			)
			return false, nil
		}

		// Verify hash is correct
		expectedHash := computeEventHash(event)
		if event.Hash != expectedHash {
			s.logger.Error("hash mismatch",
				"event_index", i,
				"expected", expectedHash,
				"actual", event.Hash,
			)
			return false, nil
		}

		prevHash = event.Hash
	}

	return true, nil
}
