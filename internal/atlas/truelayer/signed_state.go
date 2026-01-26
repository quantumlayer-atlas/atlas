package truelayer

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// SignedStateStore implements StateStore using signed, self-contained state tokens.
// This eliminates the need for server-side state storage and works across container
// restarts and multiple replicas.
type SignedStateStore struct {
	secret []byte
}

// signedStatePayload is the data encoded in the state parameter.
type signedStatePayload struct {
	CustomerRef  string `json:"c"`
	CodeVerifier string `json:"v"`
	ExpiresAt    int64  `json:"e"`
	Nonce        string `json:"n"` // Random nonce for uniqueness
}

// NewSignedStateStore creates a new signed state store.
// Uses OAUTH_STATE_SECRET env var or generates a random secret.
func NewSignedStateStore() *SignedStateStore {
	secret := os.Getenv("OAUTH_STATE_SECRET")
	if secret == "" {
		// Generate a random secret if not provided
		// Note: This means state won't survive container restarts if secret not set
		randomBytes := make([]byte, 32)
		_, _ = rand.Read(randomBytes)
		secret = hex.EncodeToString(randomBytes)
	}
	return &SignedStateStore{
		secret: []byte(secret),
	}
}

// Save encodes the auth state into a signed token.
// The state parameter returned contains all necessary data.
func (s *SignedStateStore) Save(state *AuthState) error {
	// Generate nonce for uniqueness
	nonceBytes := make([]byte, 8)
	_, _ = rand.Read(nonceBytes)

	payload := signedStatePayload{
		CustomerRef:  state.CustomerRef,
		CodeVerifier: state.CodeVerifier,
		ExpiresAt:    state.ExpiresAt.Unix(),
		Nonce:        hex.EncodeToString(nonceBytes),
	}

	// Encode payload to JSON
	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to encode state: %w", err)
	}

	// Base64 encode
	encoded := base64.RawURLEncoding.EncodeToString(jsonBytes)

	// Sign with HMAC-SHA256
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(encoded))
	signature := hex.EncodeToString(mac.Sum(nil))

	// Combine: encoded.signature
	state.State = encoded + "." + signature

	return nil
}

// Get validates and decodes the state parameter.
func (s *SignedStateStore) Get(stateParam string) (*AuthState, error) {
	// Split state into encoded data and signature
	parts := strings.SplitN(stateParam, ".", 2)
	if len(parts) != 2 {
		return nil, errors.New("invalid state format")
	}

	encoded := parts[0]
	providedSig := parts[1]

	// Verify signature
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(encoded))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(providedSig), []byte(expectedSig)) {
		return nil, errors.New("invalid state signature")
	}

	// Decode payload
	jsonBytes, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode state: %w", err)
	}

	var payload signedStatePayload
	if err := json.Unmarshal(jsonBytes, &payload); err != nil {
		return nil, fmt.Errorf("failed to parse state: %w", err)
	}

	// Reconstruct AuthState
	return &AuthState{
		State:        stateParam,
		CustomerRef:  payload.CustomerRef,
		CodeVerifier: payload.CodeVerifier,
		ExpiresAt:    time.Unix(payload.ExpiresAt, 0),
		CreatedAt:    time.Unix(payload.ExpiresAt-600, 0), // 10 min before expiry
	}, nil
}

// Delete is a no-op for signed state (stateless).
func (s *SignedStateStore) Delete(stateParam string) error {
	// No-op: signed state is stateless, nothing to delete
	return nil
}
