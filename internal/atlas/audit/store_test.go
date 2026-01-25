package audit

import (
	"testing"
)

func TestAppendOnly(t *testing.T) {
	store := NewInMemoryStore(true, nil)

	// Append first event
	event1 := &Event{
		CorrelationID: "test_123",
		Type:          EventRequestReceived,
		AgentID:       "test_agent",
		Payload:       map[string]any{"action": "balance"},
	}
	if err := store.Append(event1); err != nil {
		t.Fatalf("Failed to append event: %v", err)
	}

	// Verify event was added
	events, err := store.GetByCorrelationID("test_123")
	if err != nil {
		t.Fatalf("Failed to get events: %v", err)
	}
	if len(events) != 1 {
		t.Errorf("Expected 1 event, got %d", len(events))
	}

	// Verify event ID and timestamp were set
	if events[0].EventID == "" {
		t.Error("EventID should be auto-generated")
	}
	if events[0].Timestamp == "" {
		t.Error("Timestamp should be auto-set")
	}

	// Verify hash was computed
	if events[0].Hash == "" {
		t.Error("Hash should be computed")
	}
}

func TestHashChain(t *testing.T) {
	store := NewInMemoryStore(true, nil)

	// Append several events
	for i := 0; i < 5; i++ {
		event := &Event{
			CorrelationID: "chain_test",
			Type:          EventRequestReceived,
			Payload:       map[string]any{"index": i},
		}
		if err := store.Append(event); err != nil {
			t.Fatalf("Failed to append event %d: %v", i, err)
		}
	}

	// Verify chain integrity
	valid, err := store.VerifyChain()
	if err != nil {
		t.Fatalf("Failed to verify chain: %v", err)
	}
	if !valid {
		t.Error("Chain should be valid")
	}

	// Get all events and verify linkage
	events, _ := store.GetAll()
	if len(events) != 5 {
		t.Errorf("Expected 5 events, got %d", len(events))
	}

	// First event should have empty PrevHash
	if events[0].PrevHash != "" {
		t.Error("First event should have empty PrevHash")
	}

	// Subsequent events should link to previous
	for i := 1; i < len(events); i++ {
		if events[i].PrevHash != events[i-1].Hash {
			t.Errorf("Event %d PrevHash doesn't match event %d Hash", i, i-1)
		}
	}
}

func TestQuery(t *testing.T) {
	store := NewInMemoryStore(false, nil)

	// Add events with different attributes
	events := []*Event{
		{CorrelationID: "corr_1", Type: EventRequestReceived, AgentID: "agent_a"},
		{CorrelationID: "corr_1", Type: EventDecisionMade, AgentID: "agent_a"},
		{CorrelationID: "corr_2", Type: EventRequestReceived, AgentID: "agent_b"},
		{CorrelationID: "corr_2", Type: EventActionExecuted, AgentID: "agent_b"},
	}
	for _, e := range events {
		store.Append(e)
	}

	// Query by correlation ID
	results, _ := store.Query(QueryFilter{CorrelationID: "corr_1"})
	if len(results) != 2 {
		t.Errorf("Expected 2 events for corr_1, got %d", len(results))
	}

	// Query by agent ID
	results, _ = store.Query(QueryFilter{AgentID: "agent_b"})
	if len(results) != 2 {
		t.Errorf("Expected 2 events for agent_b, got %d", len(results))
	}

	// Query by event type
	results, _ = store.Query(QueryFilter{EventType: EventRequestReceived})
	if len(results) != 2 {
		t.Errorf("Expected 2 REQUEST_RECEIVED events, got %d", len(results))
	}
}

func TestLimitOffset(t *testing.T) {
	store := NewInMemoryStore(false, nil)

	// Add 10 events
	for i := 0; i < 10; i++ {
		store.Append(&Event{CorrelationID: "test", Type: EventRequestReceived})
	}

	// Test limit
	results, _ := store.Query(QueryFilter{CorrelationID: "test", Limit: 5})
	if len(results) != 5 {
		t.Errorf("Expected 5 events with limit, got %d", len(results))
	}

	// Test offset
	results, _ = store.Query(QueryFilter{CorrelationID: "test", Offset: 8})
	if len(results) != 2 {
		t.Errorf("Expected 2 events with offset 8, got %d", len(results))
	}

	// Test limit + offset
	results, _ = store.Query(QueryFilter{CorrelationID: "test", Limit: 3, Offset: 2})
	if len(results) != 3 {
		t.Errorf("Expected 3 events with limit 3 offset 2, got %d", len(results))
	}
}

func TestHashComputation(t *testing.T) {
	event := &Event{
		EventID:       "evt_123",
		CorrelationID: "corr_456",
		Timestamp:     "2025-02-15T10:30:00.000Z",
		Type:          EventDecisionMade,
		AgentID:       "test_agent",
		Payload:       map[string]any{"outcome": "ALLOW"},
	}

	hash1 := computeEventHash(event)
	hash2 := computeEventHash(event)

	// Hash should be deterministic
	if hash1 != hash2 {
		t.Error("Hash computation should be deterministic")
	}

	// Hash should be non-empty
	if hash1 == "" {
		t.Error("Hash should not be empty")
	}

	// Modifying payload should change hash
	event.Payload["extra"] = "data"
	hash3 := computeEventHash(event)
	if hash1 == hash3 {
		t.Error("Hash should change when payload changes")
	}
}
