// Package util provides utility functions for ATLAS.
package util

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// GenerateCorrelationID creates a unique correlation ID for request tracing.
// Format: corr_{timestamp_hex}_{random}
func GenerateCorrelationID() string {
	timestamp := time.Now().UnixMilli()
	randomBytes := make([]byte, 6)
	_, _ = rand.Read(randomBytes)
	return fmt.Sprintf("corr_%x_%s", timestamp, hex.EncodeToString(randomBytes))
}

// GenerateEventID creates a unique event ID for audit events.
// Format: evt_{timestamp_hex}_{random}
func GenerateEventID() string {
	timestamp := time.Now().UnixMilli()
	randomBytes := make([]byte, 4)
	_, _ = rand.Read(randomBytes)
	return fmt.Sprintf("evt_%x_%s", timestamp, hex.EncodeToString(randomBytes))
}

// GenerateStateParam creates a cryptographically random state parameter for OAuth.
func GenerateStateParam() string {
	randomBytes := make([]byte, 32)
	_, _ = rand.Read(randomBytes)
	return hex.EncodeToString(randomBytes)
}

// GeneratePKCEVerifier creates a PKCE code verifier.
func GeneratePKCEVerifier() string {
	randomBytes := make([]byte, 32)
	_, _ = rand.Read(randomBytes)
	return hex.EncodeToString(randomBytes)
}
