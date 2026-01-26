package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/quantumlayer/atlas/internal/atlas/aiassist"
	"github.com/quantumlayer/atlas/internal/atlas/audit"
)

func TestParseAIOverride(t *testing.T) {
	tests := []struct {
		name         string
		headerValue  string
		wantOverride bool
		wantHas      bool
	}{
		// Header values that enable AI
		{"on lowercase", "on", true, true},
		{"ON uppercase", "ON", true, true},
		{"true", "true", true, true},
		{"1", "1", true, true},

		// Header values that disable AI
		{"off lowercase", "off", false, true},
		{"OFF uppercase", "OFF", false, true},
		{"false", "false", false, true},
		{"0", "0", false, true},

		// Invalid or absent values (should inherit global)
		{"empty string", "", false, false},
		{"invalid value", "maybe", false, false},
		{"yes (invalid)", "yes", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/agent/request", nil)
			if tt.headerValue != "" {
				req.Header.Set(AIOverrideHeader, tt.headerValue)
			}

			override, hasOverride := parseAIOverride(req)

			if hasOverride != tt.wantHas {
				t.Errorf("parseAIOverride() hasOverride = %v, want %v", hasOverride, tt.wantHas)
			}
			if hasOverride && override != tt.wantOverride {
				t.Errorf("parseAIOverride() override = %v, want %v", override, tt.wantOverride)
			}
		})
	}
}

func TestEffectiveAIEnabled(t *testing.T) {
	// Create a minimal server for testing
	// We'll test the logic paths without a full server

	tests := []struct {
		name          string
		globalEnabled bool
		headerValue   string
		wantEnabled   bool
		wantSourcePfx string
	}{
		// No header - inherit global
		{"global ON, no header", true, "", true, "global"},
		{"global OFF, no header", false, "", false, "global"},

		// Header override ON
		{"global OFF, header ON", false, "on", true, "header_override_on"},
		{"global ON, header ON (redundant)", true, "on", true, "header_override_on"},

		// Header override OFF
		{"global ON, header OFF", true, "off", false, "header_override_off"},
		{"global OFF, header OFF (redundant)", false, "off", false, "header_override_off"},

		// Invalid header - inherit global
		{"global ON, invalid header", true, "maybe", true, "global"},
		{"global OFF, invalid header", false, "maybe", false, "global"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test server with the specified global state
			s := &Server{}
			s.aiAssistEnabled.Store(tt.globalEnabled)

			// Create request with optional header
			req := httptest.NewRequest(http.MethodPost, "/v1/agent/request", nil)
			if tt.headerValue != "" {
				req.Header.Set(AIOverrideHeader, tt.headerValue)
			}

			enabled, source := s.effectiveAIEnabled(req)

			if enabled != tt.wantEnabled {
				t.Errorf("effectiveAIEnabled() enabled = %v, want %v", enabled, tt.wantEnabled)
			}
			if source != tt.wantSourcePfx {
				t.Errorf("effectiveAIEnabled() source = %v, want %v", source, tt.wantSourcePfx)
			}
		})
	}
}

func TestAIOverrideHeaderConstant(t *testing.T) {
	// Verify the header name constant
	if AIOverrideHeader != "X-ATLAS-AI" {
		t.Errorf("AIOverrideHeader = %q, want %q", AIOverrideHeader, "X-ATLAS-AI")
	}
}

// createTestServer creates a minimal server for testing admin endpoints.
func createTestServer(initialEnabled bool, provider, model string) *Server {
	logger := slog.Default()
	auditStore := audit.NewInMemoryStore(false, logger)

	// Initialize instance ID for tests (if not already set)
	initInstanceID(logger)

	s := &Server{
		auditStore: auditStore,
		logger:     logger,
		aiAssistConfig: aiassist.Config{
			Provider: provider,
			Model:    model,
		},
	}
	s.aiAssistEnabled.Store(initialEnabled)
	return s
}

func TestHandleGetAIMode(t *testing.T) {
	tests := []struct {
		name           string
		initialEnabled bool
		provider       string
		model          string
		wantEnabled    bool
	}{
		{
			name:           "AI enabled with ollama",
			initialEnabled: true,
			provider:       "ollama",
			model:          "llama3.2",
			wantEnabled:    true,
		},
		{
			name:           "AI disabled",
			initialEnabled: false,
			provider:       "openai",
			model:          "gpt-4o-mini",
			wantEnabled:    false,
		},
		{
			name:           "AI enabled with no provider",
			initialEnabled: true,
			provider:       "",
			model:          "",
			wantEnabled:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := createTestServer(tt.initialEnabled, tt.provider, tt.model)

			req := httptest.NewRequest(http.MethodGet, "/v1/admin/ai/mode", nil)
			w := httptest.NewRecorder()

			s.handleGetAIMode(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("handleGetAIMode() status = %d, want %d", w.Code, http.StatusOK)
			}

			var resp AIModeResponse
			if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
				t.Fatalf("Failed to decode response: %v", err)
			}

			if resp.Enabled != tt.wantEnabled {
				t.Errorf("handleGetAIMode() enabled = %v, want %v", resp.Enabled, tt.wantEnabled)
			}

			// Verify instance_id is present
			if resp.InstanceID == "" {
				t.Errorf("handleGetAIMode() instance_id is empty, expected non-empty value")
			}
		})
	}
}

func TestHandleSetAIMode(t *testing.T) {
	tests := []struct {
		name           string
		initialEnabled bool
		setEnabled     bool
		wantEnabled    bool
	}{
		{
			name:           "Enable AI (was disabled)",
			initialEnabled: false,
			setEnabled:     true,
			wantEnabled:    true,
		},
		{
			name:           "Disable AI (was enabled)",
			initialEnabled: true,
			setEnabled:     false,
			wantEnabled:    false,
		},
		{
			name:           "Enable AI (already enabled)",
			initialEnabled: true,
			setEnabled:     true,
			wantEnabled:    true,
		},
		{
			name:           "Disable AI (already disabled)",
			initialEnabled: false,
			setEnabled:     false,
			wantEnabled:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := createTestServer(tt.initialEnabled, "ollama", "llama3.2")

			body, _ := json.Marshal(AIModeRequest{Enabled: tt.setEnabled})
			req := httptest.NewRequest(http.MethodPost, "/v1/admin/ai/mode", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			s.handleSetAIMode(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("handleSetAIMode() status = %d, want %d", w.Code, http.StatusOK)
			}

			var resp AIModeResponse
			if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
				t.Fatalf("Failed to decode response: %v", err)
			}

			if resp.Enabled != tt.wantEnabled {
				t.Errorf("handleSetAIMode() response enabled = %v, want %v", resp.Enabled, tt.wantEnabled)
			}

			// Verify instance_id is present
			if resp.InstanceID == "" {
				t.Errorf("handleSetAIMode() instance_id is empty, expected non-empty value")
			}

			// Verify the server state was actually updated
			if s.IsAIAssistEnabled() != tt.wantEnabled {
				t.Errorf("handleSetAIMode() server state = %v, want %v", s.IsAIAssistEnabled(), tt.wantEnabled)
			}
		})
	}
}

func TestHandleSetAIModeInvalidJSON(t *testing.T) {
	s := createTestServer(false, "ollama", "llama3.2")

	req := httptest.NewRequest(http.MethodPost, "/v1/admin/ai/mode", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	s.handleSetAIMode(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("handleSetAIMode() status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestGlobalToggleWithHeaderOverride(t *testing.T) {
	// Test that header override takes precedence over global toggle

	tests := []struct {
		name          string
		globalEnabled bool
		headerValue   string
		wantEffective bool
		wantSource    string
	}{
		{
			name:          "Global OFF, no header -> effective OFF",
			globalEnabled: false,
			headerValue:   "",
			wantEffective: false,
			wantSource:    "global",
		},
		{
			name:          "Global ON, no header -> effective ON",
			globalEnabled: true,
			headerValue:   "",
			wantEffective: true,
			wantSource:    "global",
		},
		{
			name:          "Global OFF, header ON -> effective ON (override)",
			globalEnabled: false,
			headerValue:   "on",
			wantEffective: true,
			wantSource:    "header_override_on",
		},
		{
			name:          "Global ON, header OFF -> effective OFF (override)",
			globalEnabled: true,
			headerValue:   "off",
			wantEffective: false,
			wantSource:    "header_override_off",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := createTestServer(tt.globalEnabled, "ollama", "llama3.2")

			req := httptest.NewRequest(http.MethodPost, "/v1/agent/request", nil)
			if tt.headerValue != "" {
				req.Header.Set(AIOverrideHeader, tt.headerValue)
			}

			effective, source := s.effectiveAIEnabled(req)

			if effective != tt.wantEffective {
				t.Errorf("effectiveAIEnabled() = %v, want %v", effective, tt.wantEffective)
			}
			if source != tt.wantSource {
				t.Errorf("effectiveAIEnabled() source = %v, want %v", source, tt.wantSource)
			}
		})
	}
}
