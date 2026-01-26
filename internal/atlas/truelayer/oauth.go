// Package truelayer provides TrueLayer Open Banking integration.
//
// This package handles OAuth 2.0 flows with PKCE, token management, and API calls
// to TrueLayer for account data and payment initiation.
package truelayer

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/util"
)

// Config contains TrueLayer configuration.
type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Environment  string // "sandbox" or "production"
	Scopes       string // Space-separated scopes (e.g., "accounts balance transactions")
	AuthURL      string // Override auth URL (optional)
	APIURL       string // Override API URL (optional)
}

// URLs for TrueLayer environments
const (
	SandboxAuthURL = "https://auth.truelayer-sandbox.com"
	SandboxAPIURL  = "https://api.truelayer-sandbox.com"
	ProdAuthURL    = "https://auth.truelayer.com"
	ProdAPIURL     = "https://api.truelayer.com"

	// Default scopes for Open Banking
	DefaultScopes = "accounts balance transactions"
)

// OAuthHandler handles TrueLayer OAuth flows.
type OAuthHandler struct {
	config     Config
	stateStore StateStore
	tokenStore TokenStore
	httpClient *http.Client
	logger     *slog.Logger
}

// NewOAuthHandler creates a new OAuth handler.
func NewOAuthHandler(config Config, stateStore StateStore, tokenStore TokenStore, logger *slog.Logger) *OAuthHandler {
	if logger == nil {
		logger = slog.Default()
	}
	if config.Scopes == "" {
		config.Scopes = DefaultScopes
	}
	return &OAuthHandler{
		config:     config,
		stateStore: stateStore,
		tokenStore: tokenStore,
		httpClient: &http.Client{Timeout: 30 * time.Second},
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

// TokenResponse represents TrueLayer's token endpoint response.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
}

// GenerateAuthURL creates the authorization URL for TrueLayer Connect.
// Uses PKCE (Proof Key for Code Exchange) for enhanced security.
func (h *OAuthHandler) GenerateAuthURL(customerRef string) (string, error) {
	// Generate PKCE code verifier (43-128 characters)
	codeVerifier := util.GeneratePKCEVerifier()
	codeChallenge := generateCodeChallenge(codeVerifier)

	// Generate state parameter for CSRF protection
	state := util.GenerateStateParam()

	// Store state for validation in callback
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
	// IMPORTANT: Use authState.State (the signed token) not the original random state
	authURL := h.getAuthBaseURL()
	params := url.Values{
		"response_type":         {"code"},
		"client_id":             {h.config.ClientID},
		"redirect_uri":          {h.config.RedirectURI},
		"scope":                 {h.config.Scopes},
		"state":                 {authState.State},
		"code_challenge":        {codeChallenge},
		"code_challenge_method": {"S256"},
	}

	// Set providers based on environment
	// Sandbox only supports "mock" provider, production supports UK Open Banking
	if h.config.Environment == "sandbox" {
		params.Set("providers", "mock")
	} else {
		params.Set("providers", "uk-ob-all uk-oauth-all")
	}

	h.logger.Info("generated auth URL",
		"customer_ref", customerRef,
		"state_len", len(authState.State),
	)

	return authURL + "/?" + params.Encode(), nil
}

// HandleCallback processes the OAuth callback and exchanges the code for tokens.
func (h *OAuthHandler) HandleCallback(ctx context.Context, code, state string) (string, error) {
	// Validate state parameter
	authState, err := h.stateStore.Get(state)
	if err != nil {
		return "", fmt.Errorf("invalid state parameter: %w", err)
	}

	// Check if authorization request has expired
	if time.Now().After(authState.ExpiresAt) {
		_ = h.stateStore.Delete(state)
		return "", fmt.Errorf("authorization request expired")
	}

	// Clean up state immediately (one-time use)
	_ = h.stateStore.Delete(state)

	// Exchange authorization code for tokens
	tokens, err := h.exchangeCodeForTokens(ctx, code, authState.CodeVerifier)
	if err != nil {
		return "", fmt.Errorf("token exchange failed: %w", err)
	}

	// Store tokens for the customer
	if err := h.tokenStore.Save(authState.CustomerRef, tokens); err != nil {
		return "", fmt.Errorf("failed to save tokens: %w", err)
	}

	h.logger.Info("OAuth callback completed successfully",
		"customer_ref", authState.CustomerRef,
		"scopes", tokens.Scopes,
	)

	return authState.CustomerRef, nil
}

// exchangeCodeForTokens exchanges the authorization code for access/refresh tokens.
func (h *OAuthHandler) exchangeCodeForTokens(ctx context.Context, code, codeVerifier string) (*Tokens, error) {
	tokenURL := h.getAuthBaseURL() + "/connect/token"

	// Build token request
	data := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {h.config.ClientID},
		"client_secret": {h.config.ClientSecret},
		"redirect_uri":  {h.config.RedirectURI},
		"code":          {code},
		"code_verifier": {codeVerifier},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		h.logger.Error("token exchange failed",
			"status", resp.StatusCode,
			"body", string(body),
		)
		return nil, fmt.Errorf("token exchange failed with status %d", resp.StatusCode)
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}

	// Convert to internal Tokens struct
	scopes := strings.Split(tokenResp.Scope, " ")
	tokens := &Tokens{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
		Scopes:       scopes,
		Provider:     "truelayer",
		ConnectedAt:  time.Now(),
	}

	return tokens, nil
}

// RefreshTokens refreshes expired access tokens using the refresh token.
func (h *OAuthHandler) RefreshTokens(ctx context.Context, customerRef string) (*Tokens, error) {
	// Get current tokens
	currentTokens, err := h.tokenStore.Get(customerRef)
	if err != nil {
		return nil, fmt.Errorf("no tokens found for customer: %w", err)
	}

	if currentTokens.RefreshToken == "" {
		return nil, fmt.Errorf("no refresh token available")
	}

	tokenURL := h.getAuthBaseURL() + "/connect/token"

	// Build refresh request
	data := url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {h.config.ClientID},
		"client_secret": {h.config.ClientSecret},
		"refresh_token": {currentTokens.RefreshToken},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("refresh request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read refresh response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		h.logger.Error("token refresh failed",
			"status", resp.StatusCode,
			"customer_ref", customerRef,
		)
		// If refresh fails, customer needs to re-authenticate
		return nil, fmt.Errorf("token refresh failed with status %d", resp.StatusCode)
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("failed to parse refresh response: %w", err)
	}

	// Create new tokens (preserve connected_at from original)
	scopes := strings.Split(tokenResp.Scope, " ")
	newTokens := &Tokens{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
		Scopes:       scopes,
		Provider:     "truelayer",
		ConnectedAt:  currentTokens.ConnectedAt,
	}

	// Store updated tokens
	if err := h.tokenStore.Save(customerRef, newTokens); err != nil {
		return nil, fmt.Errorf("failed to save refreshed tokens: %w", err)
	}

	h.logger.Info("tokens refreshed successfully",
		"customer_ref", customerRef,
	)

	return newTokens, nil
}

// GetValidToken returns a valid access token, refreshing if necessary.
func (h *OAuthHandler) GetValidToken(ctx context.Context, customerRef string) (string, error) {
	tokens, err := h.tokenStore.Get(customerRef)
	if err != nil {
		return "", fmt.Errorf("customer not connected: %w", err)
	}

	// If token is not expired, return it
	if !tokens.IsExpired() {
		return tokens.AccessToken, nil
	}

	// Try to refresh
	newTokens, err := h.RefreshTokens(ctx, customerRef)
	if err != nil {
		return "", fmt.Errorf("token refresh failed: %w", err)
	}

	return newTokens.AccessToken, nil
}

// getAuthBaseURL returns the base URL for authentication.
func (h *OAuthHandler) getAuthBaseURL() string {
	// Use override if provided
	if h.config.AuthURL != "" {
		return h.config.AuthURL
	}
	if h.config.Environment == "production" {
		return ProdAuthURL
	}
	return SandboxAuthURL
}

// GetAPIBaseURL returns the base URL for API calls.
func (h *OAuthHandler) GetAPIBaseURL() string {
	// Use override if provided
	if h.config.APIURL != "" {
		return h.config.APIURL
	}
	if h.config.Environment == "production" {
		return ProdAPIURL
	}
	return SandboxAPIURL
}

// generateCodeChallenge creates a PKCE code challenge from a verifier.
// Uses S256 method: BASE64URL(SHA256(code_verifier))
func generateCodeChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}
