package truelayer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGenerateAuthURL(t *testing.T) {
	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	config := Config{
		ClientID:    "test-client-id",
		RedirectURI: "http://localhost:8080/callback",
		Environment: "sandbox",
		Scopes:      "accounts balance transactions",
	}

	handler := NewOAuthHandler(config, stateStore, tokenStore, nil)

	// Generate auth URL
	authURL, err := handler.GenerateAuthURL("cust_123")
	if err != nil {
		t.Fatalf("GenerateAuthURL failed: %v", err)
	}

	// Verify URL contains required parameters
	if !strings.Contains(authURL, "client_id=test-client-id") {
		t.Error("auth URL missing client_id")
	}
	if !strings.Contains(authURL, "redirect_uri=") {
		t.Error("auth URL missing redirect_uri")
	}
	if !strings.Contains(authURL, "code_challenge=") {
		t.Error("auth URL missing code_challenge (PKCE)")
	}
	if !strings.Contains(authURL, "code_challenge_method=S256") {
		t.Error("auth URL missing code_challenge_method")
	}
	if !strings.Contains(authURL, "state=") {
		t.Error("auth URL missing state parameter")
	}
	if !strings.HasPrefix(authURL, SandboxAuthURL) {
		t.Errorf("auth URL should start with sandbox URL, got: %s", authURL)
	}
}

func TestGenerateAuthURL_Production(t *testing.T) {
	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	config := Config{
		ClientID:    "prod-client-id",
		RedirectURI: "https://example.com/callback",
		Environment: "production",
	}

	handler := NewOAuthHandler(config, stateStore, tokenStore, nil)

	authURL, err := handler.GenerateAuthURL("cust_456")
	if err != nil {
		t.Fatalf("GenerateAuthURL failed: %v", err)
	}

	if !strings.HasPrefix(authURL, ProdAuthURL) {
		t.Errorf("production auth URL should start with prod URL, got: %s", authURL)
	}
}

func TestHandleCallback_TokenExchange(t *testing.T) {
	// Create mock TrueLayer token server
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/connect/token" {
			t.Errorf("expected /connect/token, got %s", r.URL.Path)
		}

		// Verify required parameters
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.FormValue("grant_type") != "authorization_code" {
			t.Error("missing or incorrect grant_type")
		}
		if r.FormValue("code") == "" {
			t.Error("missing code")
		}
		if r.FormValue("code_verifier") == "" {
			t.Error("missing code_verifier (PKCE)")
		}

		// Return mock token response
		resp := TokenResponse{
			AccessToken:  "mock_access_token",
			RefreshToken: "mock_refresh_token",
			TokenType:    "Bearer",
			ExpiresIn:    3600,
			Scope:        "accounts balance transactions",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer tokenServer.Close()

	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	config := Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RedirectURI:  "http://localhost:8080/callback",
		Environment:  "sandbox",
		AuthURL:      tokenServer.URL, // Override to use mock server
	}

	handler := NewOAuthHandler(config, stateStore, tokenStore, nil)

	// First, generate auth URL to create state
	_, err := handler.GenerateAuthURL("cust_test_123")
	if err != nil {
		t.Fatalf("GenerateAuthURL failed: %v", err)
	}

	// Get the state from the store (for testing)
	var savedState string
	stateStore.mu.RLock()
	for state := range stateStore.states {
		savedState = state
		break
	}
	stateStore.mu.RUnlock()

	if savedState == "" {
		t.Fatal("no state was saved")
	}

	// Simulate callback
	ctx := context.Background()
	customerRef, err := handler.HandleCallback(ctx, "test_auth_code", savedState)
	if err != nil {
		t.Fatalf("HandleCallback failed: %v", err)
	}

	if customerRef != "cust_test_123" {
		t.Errorf("expected customerRef cust_test_123, got %s", customerRef)
	}

	// Verify tokens were stored
	tokens, err := tokenStore.Get(customerRef)
	if err != nil {
		t.Fatalf("failed to get tokens: %v", err)
	}

	if tokens.AccessToken != "mock_access_token" {
		t.Errorf("unexpected access token: %s", tokens.AccessToken)
	}
	if tokens.RefreshToken != "mock_refresh_token" {
		t.Errorf("unexpected refresh token: %s", tokens.RefreshToken)
	}
}

func TestHandleCallback_InvalidState(t *testing.T) {
	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	config := Config{
		ClientID: "test-client-id",
	}

	handler := NewOAuthHandler(config, stateStore, tokenStore, nil)

	ctx := context.Background()
	_, err := handler.HandleCallback(ctx, "test_code", "invalid_state")
	if err == nil {
		t.Error("expected error for invalid state")
	}
	if !strings.Contains(err.Error(), "invalid state") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestHandleCallback_ExpiredState(t *testing.T) {
	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	// Save an expired state
	expiredState := &AuthState{
		State:        "expired_state_123",
		CustomerRef:  "cust_expired",
		CodeVerifier: "verifier123",
		CreatedAt:    time.Now().Add(-20 * time.Minute),
		ExpiresAt:    time.Now().Add(-10 * time.Minute), // Already expired
	}
	_ = stateStore.Save(expiredState)

	config := Config{
		ClientID: "test-client-id",
	}

	handler := NewOAuthHandler(config, stateStore, tokenStore, nil)

	ctx := context.Background()
	_, err := handler.HandleCallback(ctx, "test_code", "expired_state_123")
	if err == nil {
		t.Error("expected error for expired state")
	}
	if !strings.Contains(err.Error(), "expired") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRefreshTokens(t *testing.T) {
	// Create mock TrueLayer token server
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}

		if r.FormValue("grant_type") != "refresh_token" {
			t.Errorf("expected grant_type=refresh_token, got %s", r.FormValue("grant_type"))
		}

		resp := TokenResponse{
			AccessToken:  "new_access_token",
			RefreshToken: "new_refresh_token",
			TokenType:    "Bearer",
			ExpiresIn:    3600,
			Scope:        "accounts balance transactions",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer tokenServer.Close()

	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	// Pre-populate tokens
	oldTokens := &Tokens{
		AccessToken:  "old_access_token",
		RefreshToken: "old_refresh_token",
		ExpiresAt:    time.Now().Add(-1 * time.Hour), // Expired
		ConnectedAt:  time.Now().Add(-2 * time.Hour),
	}
	_ = tokenStore.Save("cust_refresh_test", oldTokens)

	config := Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		AuthURL:      tokenServer.URL,
	}

	handler := NewOAuthHandler(config, stateStore, tokenStore, nil)

	ctx := context.Background()
	newTokens, err := handler.RefreshTokens(ctx, "cust_refresh_test")
	if err != nil {
		t.Fatalf("RefreshTokens failed: %v", err)
	}

	if newTokens.AccessToken != "new_access_token" {
		t.Errorf("unexpected access token: %s", newTokens.AccessToken)
	}
	if newTokens.RefreshToken != "new_refresh_token" {
		t.Errorf("unexpected refresh token: %s", newTokens.RefreshToken)
	}
}

func TestGetValidToken_NotExpired(t *testing.T) {
	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	// Pre-populate valid tokens
	validTokens := &Tokens{
		AccessToken:  "valid_access_token",
		RefreshToken: "refresh_token",
		ExpiresAt:    time.Now().Add(1 * time.Hour), // Not expired
	}
	_ = tokenStore.Save("cust_valid", validTokens)

	config := Config{
		ClientID: "test-client-id",
	}

	handler := NewOAuthHandler(config, stateStore, tokenStore, nil)

	ctx := context.Background()
	token, err := handler.GetValidToken(ctx, "cust_valid")
	if err != nil {
		t.Fatalf("GetValidToken failed: %v", err)
	}

	if token != "valid_access_token" {
		t.Errorf("expected valid_access_token, got %s", token)
	}
}

func TestTokensIsExpired(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt time.Time
		expected  bool
	}{
		{
			name:      "not expired",
			expiresAt: time.Now().Add(1 * time.Hour),
			expected:  false,
		},
		{
			name:      "expired",
			expiresAt: time.Now().Add(-1 * time.Hour),
			expected:  true,
		},
		{
			name:      "expiring within buffer (5 min)",
			expiresAt: time.Now().Add(3 * time.Minute),
			expected:  true, // Should be considered expired due to 5-min buffer
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := &Tokens{ExpiresAt: tt.expiresAt}
			if tokens.IsExpired() != tt.expected {
				t.Errorf("IsExpired() = %v, expected %v", tokens.IsExpired(), tt.expected)
			}
		})
	}
}
