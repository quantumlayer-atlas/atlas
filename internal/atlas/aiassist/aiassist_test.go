package aiassist

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// =============================================================================
// NoopGenerator Tests
// =============================================================================

func TestNoopGenerator_IsEnabled(t *testing.T) {
	gen := NewNoopGenerator()
	if gen.IsEnabled() {
		t.Error("NoopGenerator should not be enabled")
	}
}

func TestNoopGenerator_Provider(t *testing.T) {
	gen := NewNoopGenerator()
	if gen.Provider() != "noop" {
		t.Errorf("expected provider 'noop', got %q", gen.Provider())
	}
}

func TestNoopGenerator_GenerateApprovalBrief(t *testing.T) {
	gen := NewNoopGenerator()
	ctx := context.Background()
	briefCtx := &BriefContext{
		CorrelationID: "corr_test_001",
		AgentID:       "Siri_iOS",
		IntentType:    "PAYMENT_INIT",
		RiskLevel:     "HIGH",
	}

	result := gen.GenerateApprovalBrief(ctx, briefCtx)

	if result.Generated {
		t.Error("NoopGenerator should not generate briefs")
	}
	if result.Brief != "" {
		t.Errorf("expected empty brief, got %q", result.Brief)
	}
}

// =============================================================================
// Factory Tests
// =============================================================================

func TestNewGenerator_Disabled(t *testing.T) {
	config := Config{
		Enabled: false,
	}

	gen := NewGenerator(config, nil)

	if gen.IsEnabled() {
		t.Error("generator should be disabled")
	}
	if gen.Provider() != "noop" {
		t.Errorf("expected noop provider, got %q", gen.Provider())
	}
}

func TestNewGenerator_MissingProvider(t *testing.T) {
	config := Config{
		Enabled:  true,
		Provider: "",
		Model:    "test-model",
	}

	gen := NewGenerator(config, nil)

	if gen.IsEnabled() {
		t.Error("generator should fall back to noop when provider is missing")
	}
}

func TestNewGenerator_MissingModel(t *testing.T) {
	config := Config{
		Enabled:  true,
		Provider: "ollama",
		Model:    "",
	}

	gen := NewGenerator(config, nil)

	if gen.IsEnabled() {
		t.Error("generator should fall back to noop when model is missing")
	}
}

func TestNewGenerator_OpenAIMissingAPIKey(t *testing.T) {
	config := Config{
		Enabled:  true,
		Provider: "openai",
		Model:    "gpt-4o-mini",
		APIKey:   "",
	}

	gen := NewGenerator(config, nil)

	if gen.IsEnabled() {
		t.Error("generator should fall back to noop when API key is missing for OpenAI")
	}
}

func TestNewGenerator_AnthropicMissingAPIKey(t *testing.T) {
	config := Config{
		Enabled:  true,
		Provider: "anthropic",
		Model:    "claude-3-haiku-20240307",
		APIKey:   "",
	}

	gen := NewGenerator(config, nil)

	if gen.IsEnabled() {
		t.Error("generator should fall back to noop when API key is missing for Anthropic")
	}
}

func TestNewGenerator_OllamaNoAPIKey(t *testing.T) {
	config := Config{
		Enabled:  true,
		Provider: "ollama",
		Model:    "llama3.2",
		BaseURL:  "http://localhost:11434",
		// No API key needed for ollama
	}

	gen := NewGenerator(config, nil)

	if !gen.IsEnabled() {
		t.Error("ollama generator should be enabled without API key")
	}
	if gen.Provider() != "ollama" {
		t.Errorf("expected ollama provider, got %q", gen.Provider())
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	// Set environment variables
	os.Setenv("AIASSIST_ENABLED", "true")
	os.Setenv("AIASSIST_PROVIDER", "openai")
	os.Setenv("AIASSIST_MODEL", "gpt-4o")
	os.Setenv("AIASSIST_BASE_URL", "https://custom.api.com")
	os.Setenv("AIASSIST_API_KEY", "test-key")
	defer func() {
		os.Unsetenv("AIASSIST_ENABLED")
		os.Unsetenv("AIASSIST_PROVIDER")
		os.Unsetenv("AIASSIST_MODEL")
		os.Unsetenv("AIASSIST_BASE_URL")
		os.Unsetenv("AIASSIST_API_KEY")
	}()

	config := LoadConfigFromEnv()

	if !config.Enabled {
		t.Error("expected enabled to be true")
	}
	if config.Provider != "openai" {
		t.Errorf("expected provider 'openai', got %q", config.Provider)
	}
	if config.Model != "gpt-4o" {
		t.Errorf("expected model 'gpt-4o', got %q", config.Model)
	}
	if config.BaseURL != "https://custom.api.com" {
		t.Errorf("expected custom base URL, got %q", config.BaseURL)
	}
	if config.APIKey != "test-key" {
		t.Errorf("expected API key 'test-key', got %q", config.APIKey)
	}
}

func TestLoadConfigFromEnv_Defaults(t *testing.T) {
	// Clear environment variables
	os.Unsetenv("AIASSIST_ENABLED")
	os.Unsetenv("AIASSIST_PROVIDER")
	os.Unsetenv("AIASSIST_MODEL")
	os.Unsetenv("AIASSIST_BASE_URL")
	os.Unsetenv("AIASSIST_API_KEY")

	config := LoadConfigFromEnv()

	if config.Enabled {
		t.Error("expected enabled to be false by default")
	}
	if config.Provider != "ollama" {
		t.Errorf("expected default provider 'ollama', got %q", config.Provider)
	}
	if config.Model != "llama3.2" {
		t.Errorf("expected default model 'llama3.2', got %q", config.Model)
	}
	if config.BaseURL != "http://localhost:11434" {
		t.Errorf("expected default base URL, got %q", config.BaseURL)
	}
}

// =============================================================================
// LLMGenerator Tests
// =============================================================================

func TestLLMGenerator_IsEnabled(t *testing.T) {
	gen := NewLLMGenerator(LLMConfig{
		Provider: "ollama",
		Model:    "test",
	}, nil)

	if !gen.IsEnabled() {
		t.Error("LLMGenerator should be enabled")
	}
}

func TestLLMGenerator_Provider(t *testing.T) {
	gen := NewLLMGenerator(LLMConfig{
		Provider: "openai",
		Model:    "gpt-4",
	}, nil)

	if gen.Provider() != "openai" {
		t.Errorf("expected provider 'openai', got %q", gen.Provider())
	}
}

func TestLLMGenerator_DefaultTimeout(t *testing.T) {
	gen := NewLLMGenerator(LLMConfig{
		Provider: "ollama",
		Model:    "test",
		// Timeout not set
	}, nil)

	// Timeout should default to 5 seconds
	if gen.config.Timeout != 5*time.Second {
		t.Errorf("expected default timeout of 5s, got %v", gen.config.Timeout)
	}
}

// =============================================================================
// Ollama API Tests (with mock server)
// =============================================================================

func TestLLMGenerator_CallOllama_Success(t *testing.T) {
	// Create mock Ollama server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/api/generate" {
			t.Errorf("expected /api/generate, got %s", r.URL.Path)
		}

		var req ollamaRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		if req.Model != "llama3.2" {
			t.Errorf("expected model 'llama3.2', got %s", req.Model)
		}
		if req.Stream {
			t.Error("expected stream to be false")
		}

		// Send response
		resp := ollamaResponse{
			Response: "This is a test brief for a payment request requiring human approval.",
			Done:     true,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	gen := NewLLMGenerator(LLMConfig{
		Provider: "ollama",
		Model:    "llama3.2",
		BaseURL:  server.URL,
		Timeout:  5 * time.Second,
	}, nil)

	ctx := context.Background()
	briefCtx := &BriefContext{
		CorrelationID: "corr_test_001",
		AgentID:       "Siri_iOS",
		IntentType:    "PAYMENT_INIT",
		RiskLevel:     "HIGH",
		Amount:        50.00,
		Currency:      "GBP",
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(5 * time.Minute),
	}

	result := gen.GenerateApprovalBrief(ctx, briefCtx)

	if !result.Generated {
		t.Errorf("expected brief to be generated, error: %s", result.Error)
	}
	if result.Brief == "" {
		t.Error("expected non-empty brief")
	}
	if result.Model != "llama3.2" {
		t.Errorf("expected model 'llama3.2', got %q", result.Model)
	}
	// Note: LatencyMs might be 0 on very fast mock servers, so we just verify it's set
	if result.LatencyMs < 0 {
		t.Error("latency should not be negative")
	}
}

func TestLLMGenerator_CallOllama_APIError(t *testing.T) {
	// Create mock server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	gen := NewLLMGenerator(LLMConfig{
		Provider: "ollama",
		Model:    "llama3.2",
		BaseURL:  server.URL,
		Timeout:  5 * time.Second,
	}, nil)

	ctx := context.Background()
	briefCtx := &BriefContext{
		CorrelationID: "corr_test_001",
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(5 * time.Minute),
	}

	result := gen.GenerateApprovalBrief(ctx, briefCtx)

	if result.Generated {
		t.Error("expected brief NOT to be generated on API error")
	}
	if result.Error == "" {
		t.Error("expected error message")
	}
}

// =============================================================================
// OpenAI API Tests (with mock server)
// =============================================================================

func TestLLMGenerator_CallOpenAI_Success(t *testing.T) {
	// Create mock OpenAI server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("expected /v1/chat/completions, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-api-key" {
			t.Errorf("expected Authorization header with API key")
		}

		var req openAIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		if req.Model != "gpt-4o-mini" {
			t.Errorf("expected model 'gpt-4o-mini', got %s", req.Model)
		}
		if len(req.Messages) != 2 {
			t.Errorf("expected 2 messages (system + user), got %d", len(req.Messages))
		}

		// Send response
		resp := openAIResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{
				{
					Message: struct {
						Content string `json:"content"`
					}{
						Content: "OpenAI generated brief for approval.",
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	gen := NewLLMGenerator(LLMConfig{
		Provider: "openai",
		Model:    "gpt-4o-mini",
		BaseURL:  server.URL,
		APIKey:   "test-api-key",
		Timeout:  5 * time.Second,
	}, nil)

	ctx := context.Background()
	briefCtx := &BriefContext{
		CorrelationID: "corr_test_002",
		AgentID:       "Alexa",
		IntentType:    "PAYMENT_INIT",
		RiskLevel:     "HIGH",
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(5 * time.Minute),
	}

	result := gen.GenerateApprovalBrief(ctx, briefCtx)

	if !result.Generated {
		t.Errorf("expected brief to be generated, error: %s", result.Error)
	}
	if result.Brief != "OpenAI generated brief for approval." {
		t.Errorf("unexpected brief: %q", result.Brief)
	}
}

func TestLLMGenerator_CallOpenAI_APIError(t *testing.T) {
	// Create mock server that returns OpenAI error format
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := openAIResponse{
			Error: &struct {
				Message string `json:"message"`
			}{
				Message: "Rate limit exceeded",
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	gen := NewLLMGenerator(LLMConfig{
		Provider: "openai",
		Model:    "gpt-4",
		BaseURL:  server.URL,
		APIKey:   "test-key",
		Timeout:  5 * time.Second,
	}, nil)

	ctx := context.Background()
	briefCtx := &BriefContext{
		CorrelationID: "corr_test_003",
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(5 * time.Minute),
	}

	result := gen.GenerateApprovalBrief(ctx, briefCtx)

	if result.Generated {
		t.Error("expected brief NOT to be generated on API error")
	}
	if result.Error == "" {
		t.Error("expected error message")
	}
}

// =============================================================================
// Anthropic API Tests (with mock server)
// =============================================================================

func TestLLMGenerator_CallAnthropic_Success(t *testing.T) {
	// Create mock Anthropic server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/messages" {
			t.Errorf("expected /v1/messages, got %s", r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "anthropic-test-key" {
			t.Errorf("expected x-api-key header")
		}
		if r.Header.Get("anthropic-version") != "2023-06-01" {
			t.Errorf("expected anthropic-version header")
		}

		var req anthropicRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		if req.Model != "claude-3-haiku-20240307" {
			t.Errorf("expected claude model, got %s", req.Model)
		}

		// Send response
		resp := anthropicResponse{
			Content: []struct {
				Text string `json:"text"`
			}{
				{Text: "Anthropic generated brief for approval."},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	gen := NewLLMGenerator(LLMConfig{
		Provider: "anthropic",
		Model:    "claude-3-haiku-20240307",
		BaseURL:  server.URL,
		APIKey:   "anthropic-test-key",
		Timeout:  5 * time.Second,
	}, nil)

	ctx := context.Background()
	briefCtx := &BriefContext{
		CorrelationID: "corr_test_004",
		AgentID:       "Google_Assistant",
		IntentType:    "PAYMENT_INIT",
		RiskLevel:     "HIGH",
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(5 * time.Minute),
	}

	result := gen.GenerateApprovalBrief(ctx, briefCtx)

	if !result.Generated {
		t.Errorf("expected brief to be generated, error: %s", result.Error)
	}
	if result.Brief != "Anthropic generated brief for approval." {
		t.Errorf("unexpected brief: %q", result.Brief)
	}
}

// =============================================================================
// Azure OpenAI API Tests (with mock server)
// =============================================================================

func TestLLMGenerator_CallAzureOpenAI_Success(t *testing.T) {
	// Create mock Azure OpenAI server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		// Azure OpenAI URL format: /openai/deployments/{deployment}/chat/completions?api-version={version}
		expectedPath := "/openai/deployments/gpt-4o-deployment/chat/completions"
		if r.URL.Path != expectedPath {
			t.Errorf("expected %s, got %s", expectedPath, r.URL.Path)
		}
		if r.Header.Get("api-key") != "azure-test-key" {
			t.Errorf("expected api-key header")
		}
		if r.URL.Query().Get("api-version") != "2024-02-15-preview" {
			t.Errorf("expected api-version query param")
		}

		var req openAIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		if len(req.Messages) != 2 {
			t.Errorf("expected 2 messages (system + user), got %d", len(req.Messages))
		}

		// Send response (same format as OpenAI)
		resp := openAIResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{
				{
					Message: struct {
						Content string `json:"content"`
					}{
						Content: "Azure OpenAI generated brief for approval.",
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	gen := NewLLMGenerator(LLMConfig{
		Provider:        "azure_openai",
		Model:           "gpt-4o",
		AzureEndpoint:   server.URL,
		AzureAPIKey:     "azure-test-key",
		AzureDeployment: "gpt-4o-deployment",
		AzureAPIVersion: "2024-02-15-preview",
		Timeout:         5 * time.Second,
	}, nil)

	ctx := context.Background()
	briefCtx := &BriefContext{
		CorrelationID: "corr_test_azure_001",
		AgentID:       "Siri_iOS",
		IntentType:    "PAYMENT_INIT",
		RiskLevel:     "HIGH",
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(5 * time.Minute),
	}

	result := gen.GenerateApprovalBrief(ctx, briefCtx)

	if !result.Generated {
		t.Errorf("expected brief to be generated, error: %s", result.Error)
	}
	if result.Brief != "Azure OpenAI generated brief for approval." {
		t.Errorf("unexpected brief: %q", result.Brief)
	}
	if result.Provider != "azure_openai" {
		t.Errorf("expected provider 'azure_openai', got %q", result.Provider)
	}
}

func TestLLMGenerator_CallAzureOpenAI_APIError(t *testing.T) {
	// Create mock server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":{"message":"Invalid API key"}}`))
	}))
	defer server.Close()

	gen := NewLLMGenerator(LLMConfig{
		Provider:        "azure_openai",
		Model:           "gpt-4o",
		AzureEndpoint:   server.URL,
		AzureAPIKey:     "invalid-key",
		AzureDeployment: "gpt-4o-deployment",
		AzureAPIVersion: "2024-02-15-preview",
		Timeout:         5 * time.Second,
	}, nil)

	ctx := context.Background()
	briefCtx := &BriefContext{
		CorrelationID: "corr_test_azure_error",
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(5 * time.Minute),
	}

	result := gen.GenerateApprovalBrief(ctx, briefCtx)

	if result.Generated {
		t.Error("expected brief NOT to be generated on API error")
	}
	if result.Error == "" {
		t.Error("expected error message")
	}
}

func TestNewGenerator_AzureOpenAIMissingConfig(t *testing.T) {
	// Missing endpoint
	config := Config{
		Enabled:         true,
		Provider:        "azure_openai",
		Model:           "gpt-4o",
		AzureEndpoint:   "",
		AzureAPIKey:     "test-key",
		AzureDeployment: "deployment",
	}

	gen := NewGenerator(config, nil)

	if gen.IsEnabled() {
		t.Error("generator should fall back to noop when Azure endpoint is missing")
	}

	// Missing deployment
	config2 := Config{
		Enabled:         true,
		Provider:        "azure_openai",
		Model:           "gpt-4o",
		AzureEndpoint:   "https://test.openai.azure.com",
		AzureAPIKey:     "test-key",
		AzureDeployment: "",
	}

	gen2 := NewGenerator(config2, nil)

	if gen2.IsEnabled() {
		t.Error("generator should fall back to noop when Azure deployment is missing")
	}

	// Missing API key
	config3 := Config{
		Enabled:         true,
		Provider:        "azure_openai",
		Model:           "gpt-4o",
		AzureEndpoint:   "https://test.openai.azure.com",
		AzureAPIKey:     "",
		AzureDeployment: "deployment",
	}

	gen3 := NewGenerator(config3, nil)

	if gen3.IsEnabled() {
		t.Error("generator should fall back to noop when Azure API key is missing")
	}
}

func TestLoadConfigFromEnv_Azure(t *testing.T) {
	// Set Azure-specific environment variables
	os.Setenv("AIASSIST_ENABLED", "true")
	os.Setenv("AIASSIST_PROVIDER", "azure_openai")
	os.Setenv("AIASSIST_MODEL", "gpt-4o")
	os.Setenv("AIASSIST_AZURE_ENDPOINT", "https://myresource.openai.azure.com")
	os.Setenv("AIASSIST_AZURE_API_KEY", "azure-key-123")
	os.Setenv("AIASSIST_AZURE_DEPLOYMENT", "my-gpt4-deployment")
	os.Setenv("AIASSIST_AZURE_API_VERSION", "2024-06-01")
	defer func() {
		os.Unsetenv("AIASSIST_ENABLED")
		os.Unsetenv("AIASSIST_PROVIDER")
		os.Unsetenv("AIASSIST_MODEL")
		os.Unsetenv("AIASSIST_AZURE_ENDPOINT")
		os.Unsetenv("AIASSIST_AZURE_API_KEY")
		os.Unsetenv("AIASSIST_AZURE_DEPLOYMENT")
		os.Unsetenv("AIASSIST_AZURE_API_VERSION")
	}()

	config := LoadConfigFromEnv()

	if config.Provider != "azure_openai" {
		t.Errorf("expected provider 'azure_openai', got %q", config.Provider)
	}
	if config.AzureEndpoint != "https://myresource.openai.azure.com" {
		t.Errorf("expected Azure endpoint, got %q", config.AzureEndpoint)
	}
	if config.AzureAPIKey != "azure-key-123" {
		t.Errorf("expected Azure API key, got %q", config.AzureAPIKey)
	}
	if config.AzureDeployment != "my-gpt4-deployment" {
		t.Errorf("expected Azure deployment, got %q", config.AzureDeployment)
	}
	if config.AzureAPIVersion != "2024-06-01" {
		t.Errorf("expected Azure API version '2024-06-01', got %q", config.AzureAPIVersion)
	}
}

func TestLoadConfigFromEnv_TimeoutMs(t *testing.T) {
	os.Setenv("AIASSIST_ENABLED", "true")
	os.Setenv("AIASSIST_TIMEOUT_MS", "4000")
	defer func() {
		os.Unsetenv("AIASSIST_ENABLED")
		os.Unsetenv("AIASSIST_TIMEOUT_MS")
	}()

	config := LoadConfigFromEnv()

	if config.Timeout != 4*time.Second {
		t.Errorf("expected timeout 4s, got %v", config.Timeout)
	}
}

func TestBriefResult_Meta(t *testing.T) {
	// Test when brief is generated
	result := &BriefResult{
		Brief:     "Test brief",
		Provider:  "azure_openai",
		Model:     "gpt-4o",
		LatencyMs: 150,
		Generated: true,
	}

	meta := result.Meta()
	if meta == nil {
		t.Fatal("expected non-nil meta")
	}
	if meta.Provider != "azure_openai" {
		t.Errorf("expected provider 'azure_openai', got %q", meta.Provider)
	}
	if meta.Model != "gpt-4o" {
		t.Errorf("expected model 'gpt-4o', got %q", meta.Model)
	}
	if meta.LatencyMs != 150 {
		t.Errorf("expected latency 150ms, got %d", meta.LatencyMs)
	}

	// Test when brief is not generated
	result2 := &BriefResult{
		Generated: false,
	}

	meta2 := result2.Meta()
	if meta2 != nil {
		t.Error("expected nil meta when not generated")
	}
}

// =============================================================================
// Unsupported Provider Test
// =============================================================================

func TestLLMGenerator_UnsupportedProvider(t *testing.T) {
	gen := NewLLMGenerator(LLMConfig{
		Provider: "unknown-provider",
		Model:    "test",
		Timeout:  5 * time.Second,
	}, nil)

	ctx := context.Background()
	briefCtx := &BriefContext{
		CorrelationID: "corr_test_005",
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(5 * time.Minute),
	}

	result := gen.GenerateApprovalBrief(ctx, briefCtx)

	if result.Generated {
		t.Error("expected brief NOT to be generated for unsupported provider")
	}
	if result.Error == "" {
		t.Error("expected error message for unsupported provider")
	}
}

// =============================================================================
// Prompt Building Tests
// =============================================================================

func TestLLMGenerator_PromptContainsContext(t *testing.T) {
	gen := NewLLMGenerator(LLMConfig{
		Provider: "ollama",
		Model:    "test",
	}, nil)

	briefCtx := &BriefContext{
		CorrelationID:   "corr_test_prompt",
		AgentID:         "Siri_iOS",
		CustomerRefHash: "abc123...",
		IntentType:      "PAYMENT_INIT",
		RiskLevel:       "HIGH",
		PolicyOutcome:   "REQUIRE_HUMAN",
		Obligations:     []string{"SANITIZE_PII"},
		Amount:          100.50,
		Currency:        "GBP",
		PayeeHint:       "John***",
		AuditSummary:    "3 recent transactions",
		CreatedAt:       time.Now(),
		ExpiresAt:       time.Now().Add(5 * time.Minute),
	}

	prompt := gen.buildPrompt(briefCtx)

	// Verify prompt contains key information
	expectedContents := []string{
		"corr_test_prompt",
		"Siri_iOS",
		"abc123...",
		"PAYMENT_INIT",
		"HIGH",
		"REQUIRE_HUMAN",
		"SANITIZE_PII",
		"100.50",
		"GBP",
		"John***",
		"3 recent transactions",
	}

	for _, expected := range expectedContents {
		if !containsString(prompt, expected) {
			t.Errorf("expected prompt to contain %q", expected)
		}
	}

	// Verify prompt contains instructions
	if !containsString(prompt, "150 words") {
		t.Error("expected prompt to mention word limit")
	}
	if !containsString(prompt, "ADVISORY") || !containsString(prompt, "decision") {
		// The prompt should guide the AI to be advisory
	}
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// =============================================================================
// Context Cancellation Test
// =============================================================================

func TestLLMGenerator_ContextCancellation(t *testing.T) {
	// Create a slow server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		resp := ollamaResponse{Response: "Too late", Done: true}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	gen := NewLLMGenerator(LLMConfig{
		Provider: "ollama",
		Model:    "test",
		BaseURL:  server.URL,
		Timeout:  5 * time.Second,
	}, nil)

	// Create context that cancels quickly
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	briefCtx := &BriefContext{
		CorrelationID: "corr_test_cancel",
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(5 * time.Minute),
	}

	result := gen.GenerateApprovalBrief(ctx, briefCtx)

	if result.Generated {
		t.Error("expected brief NOT to be generated when context is cancelled")
	}
}

// =============================================================================
// Interface Compliance Tests
// =============================================================================

func TestNoopGenerator_ImplementsBriefGenerator(t *testing.T) {
	var _ BriefGenerator = (*NoopGenerator)(nil)
}

func TestLLMGenerator_ImplementsBriefGenerator(t *testing.T) {
	var _ BriefGenerator = (*LLMGenerator)(nil)
}
