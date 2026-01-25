package truelayer

import (
	"errors"
	"sync"
	"time"
)

// Common errors
var (
	ErrStateNotFound = errors.New("auth state not found")
	ErrTokenNotFound = errors.New("tokens not found for customer")
)

// Tokens holds OAuth tokens for a customer.
type Tokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	Scopes       []string
	Provider     string
	ConnectedAt  time.Time
}

// IsExpired checks if the access token has expired.
func (t *Tokens) IsExpired() bool {
	// Add 5-minute buffer
	return time.Now().Add(5 * time.Minute).After(t.ExpiresAt)
}

// StateStore stores OAuth state during the authorization flow.
type StateStore interface {
	Save(state *AuthState) error
	Get(stateParam string) (*AuthState, error)
	Delete(stateParam string) error
}

// TokenStore stores OAuth tokens for customers.
type TokenStore interface {
	Save(customerRef string, tokens *Tokens) error
	Get(customerRef string) (*Tokens, error)
	Delete(customerRef string) error
}

// InMemoryStateStore is an in-memory implementation of StateStore.
type InMemoryStateStore struct {
	mu     sync.RWMutex
	states map[string]*AuthState
}

// NewInMemoryStateStore creates a new in-memory state store.
func NewInMemoryStateStore() *InMemoryStateStore {
	return &InMemoryStateStore{
		states: make(map[string]*AuthState),
	}
}

// Save stores an auth state.
func (s *InMemoryStateStore) Save(state *AuthState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.states[state.State] = state
	return nil
}

// Get retrieves an auth state.
func (s *InMemoryStateStore) Get(stateParam string) (*AuthState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.states[stateParam]
	if !ok {
		return nil, ErrStateNotFound
	}
	return state, nil
}

// Delete removes an auth state.
func (s *InMemoryStateStore) Delete(stateParam string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.states, stateParam)
	return nil
}

// InMemoryTokenStore is an in-memory implementation of TokenStore.
type InMemoryTokenStore struct {
	mu     sync.RWMutex
	tokens map[string]*Tokens
}

// NewInMemoryTokenStore creates a new in-memory token store.
func NewInMemoryTokenStore() *InMemoryTokenStore {
	return &InMemoryTokenStore{
		tokens: make(map[string]*Tokens),
	}
}

// Save stores tokens for a customer.
func (s *InMemoryTokenStore) Save(customerRef string, tokens *Tokens) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tokens.ConnectedAt = time.Now()
	s.tokens[customerRef] = tokens
	return nil
}

// Get retrieves tokens for a customer.
func (s *InMemoryTokenStore) Get(customerRef string) (*Tokens, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tokens, ok := s.tokens[customerRef]
	if !ok {
		return nil, ErrTokenNotFound
	}
	return tokens, nil
}

// Delete removes tokens for a customer.
func (s *InMemoryTokenStore) Delete(customerRef string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tokens, customerRef)
	return nil
}

// ConnectionStatus represents the status of a bank connection.
type ConnectionStatus struct {
	CustomerRef string    `json:"customer_ref"`
	Status      string    `json:"status"` // CONNECTED, NOT_CONNECTED, EXPIRED
	ConnectedAt time.Time `json:"connected_at,omitempty"`
	ExpiresAt   time.Time `json:"expires_at,omitempty"`
	Provider    string    `json:"provider,omitempty"`
	Scopes      []string  `json:"scopes,omitempty"`
}

// GetStatus returns the connection status for a customer.
func (s *InMemoryTokenStore) GetStatus(customerRef string) ConnectionStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tokens, ok := s.tokens[customerRef]
	if !ok {
		return ConnectionStatus{
			CustomerRef: customerRef,
			Status:      "NOT_CONNECTED",
		}
	}

	if tokens.IsExpired() {
		return ConnectionStatus{
			CustomerRef: customerRef,
			Status:      "EXPIRED",
			ConnectedAt: tokens.ConnectedAt,
			ExpiresAt:   tokens.ExpiresAt,
		}
	}

	return ConnectionStatus{
		CustomerRef: customerRef,
		Status:      "CONNECTED",
		ConnectedAt: tokens.ConnectedAt,
		ExpiresAt:   tokens.ExpiresAt,
		Provider:    tokens.Provider,
		Scopes:      tokens.Scopes,
	}
}
