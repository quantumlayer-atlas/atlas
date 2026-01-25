// Package truelayer provides TrueLayer Open Banking integration.
//
// This package handles OAuth 2.0 flows, token management, and API calls
// to TrueLayer for account data and payment initiation.
//
// IMPORTANT: This is a stub implementation for the PoC scaffold.
// Full integration requires TrueLayer API credentials and implementation
// of the actual HTTP calls.
package truelayer

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/util"
)

// Config contains TrueLayer configuration.
type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Environment  string // "sandbox" or "production"
}

// URLs for TrueLayer environments
const (
	SandboxAuthURL = "https://auth.truelayer-sandbox.com"
	SandboxAPIURL  = "https://api.truelayer-sandbox.com"
	ProdAuthURL    = "https://auth.truelayer.com"
	ProdAPIURL     = "https://api.truelayer.com"
)

// OAuthHandler handles TrueLayer OAuth flows.
type OAuthHandler struct {
	config     Config
	stateStore StateStore
	tokenStore TokenStore
	logger     *slog.Logger
}

// NewOAuthHandler creates a new OAuth handler.
func NewOAuthHandler(config Config, stateStore StateStore, tokenStore TokenStore, logger *slog.Logger) *OAuthHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &OAuthHandler{
		config:     config,
		stateStore: stateStore,
		tokenStore: tokenStore,
		logger:     logger,
	}
}

// AuthState holds OAuth state information during the flow.
type AuthState struct {
	State        string
	CustomerRef  string
	CodeVerifier string
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

// GenerateAuthURL creates the authorization URL for TrueLayer Connect.
func (h *OAuthHandler) GenerateAuthURL(customerRef string) (string, error) {
	// Generate PKCE code verifier
	codeVerifier := util.GeneratePKCEVerifier()
	codeChallenge := generateCodeChallenge(codeVerifier)

	// Generate state parameter
	state := util.GenerateStateParam()

	// Store state for validation
	authState := &AuthState{
		State:        state,
		CustomerRef:  customerRef,
		CodeVerifier: codeVerifier,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(10 * time.Minute),
	}
	if err := h.stateStore.Save(authState); err != nil {
		return "", fmt.Errorf("failed to save auth state: %w", err)
	}

	// Build authorization URL
	authURL := h.getAuthBaseURL()
	params := url.Values{
		"response_type":         {"code"},
		"client_id":             {h.config.ClientID},
		"redirect_uri":          {h.config.RedirectURI},
		"scope":                 {"accounts balance transactions payments"},
		"state":                 {state},
		"code_challenge":        {codeChallenge},
		"code_challenge_method": {"S256"},
		"providers":             {"uk-ob-all uk-oauth-all"},
	}

	h.logger.Info("generated auth URL",
		"customer_ref", customerRef,
		"state", state[:8]+"...",
	)

	return authURL + "/?" + params.Encode(), nil
}

// HandleCallback processes the OAuth callback.
// STUB: In production, this would exchange the code for tokens via HTTP.
func (h *OAuthHandler) HandleCallback(code, state string) (string, error) {
	// Validate state
	authState, err := h.stateStore.Get(state)
	if err != nil {
		return "", fmt.Errorf("invalid state: %w", err)
	}

	// Check expiry
	if time.Now().After(authState.ExpiresAt) {
		_ = h.stateStore.Delete(state)
		return "", fmt.Errorf("authorization request expired")
	}

	// Clean up state
	_ = h.stateStore.Delete(state)

	// STUB: Exchange code for tokens
	// In production, this would make an HTTP POST to token endpoint
	h.logger.Info("exchanging code for tokens (STUB)",
		"customer_ref", authState.CustomerRef,
		"code", code[:8]+"...",
	)

	// STUB: Store tokens
	tokens := &Tokens{
		AccessToken:  "stub_access_token_" + util.GenerateCorrelationID(),
		RefreshToken: "stub_refresh_token_" + util.GenerateCorrelationID(),
		ExpiresAt:    time.Now().Add(1 * time.Hour),
		Scopes:       []string{"accounts", "balance", "transactions", "payments"},
	}
	if err := h.tokenStore.Save(authState.CustomerRef, tokens); err != nil {
		return "", fmt.Errorf("failed to save tokens: %w", err)
	}

	return authState.CustomerRef, nil
}

// getAuthBaseURL returns the base URL for authentication.
func (h *OAuthHandler) getAuthBaseURL() string {
	if h.config.Environment == "production" {
		return ProdAuthURL
	}
	return SandboxAuthURL
}

// getAPIBaseURL returns the base URL for API calls.
func (h *OAuthHandler) getAPIBaseURL() string {
	if h.config.Environment == "production" {
		return ProdAPIURL
	}
	return SandboxAPIURL
}

// generateCodeChallenge creates a PKCE code challenge from a verifier.
func generateCodeChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}
