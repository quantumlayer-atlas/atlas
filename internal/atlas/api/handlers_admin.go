package api

import (
	"encoding/json"
	"net/http"

	"github.com/quantumlayer/atlas/internal/atlas/audit"
)

// AIModeResponse represents the response for AI mode endpoints.
type AIModeResponse struct {
	Enabled    bool   `json:"enabled"`
	Provider   string `json:"provider"`
	Model      string `json:"model"`
	ModeLabel  string `json:"mode_label"`
	InstanceID string `json:"instance_id"`
}

// AIModeRequest represents the request body for setting AI mode.
type AIModeRequest struct {
	Enabled bool `json:"enabled"`
}

// handleGetAIMode returns the current AI assist mode.
// GET /v1/admin/ai/mode
func (s *Server) handleGetAIMode(w http.ResponseWriter, r *http.Request) {
	provider, model, modeLabel := s.AIAssistInfo()

	response := AIModeResponse{
		Enabled:    s.IsAIAssistEnabled(),
		Provider:   provider,
		Model:      model,
		ModeLabel:  modeLabel,
		InstanceID: GetInstanceID(),
	}

	// If disabled, show configured provider/model info anyway
	if !response.Enabled {
		response.Provider = s.aiAssistConfig.Provider
		response.Model = s.aiAssistConfig.Model
		if response.Provider == "" {
			response.Provider = "none"
		}
		if response.Model == "" {
			response.Model = "none"
		}
		response.ModeLabel = "Disabled"
	}

	respondJSON(w, http.StatusOK, response)
}

// handleSetAIMode enables or disables AI assist at runtime.
// POST /v1/admin/ai/mode
// CRITICAL: AI is ADVISORY ONLY - this toggle NEVER affects policy decisions.
func (s *Server) handleSetAIMode(w http.ResponseWriter, r *http.Request) {
	var req AIModeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	// Get previous state
	previousEnabled := s.IsAIAssistEnabled()

	// Only log audit event if state actually changed
	if previousEnabled != req.Enabled {
		// Set new state
		s.SetAIAssistEnabled(req.Enabled)

		// Audit the mode change
		_ = s.auditStore.Append(&audit.Event{
			Type: audit.EventAIModeChanged,
			Payload: map[string]any{
				"previous_enabled": previousEnabled,
				"new_enabled":      req.Enabled,
				"actor":            "demo_ui",
				"provider":         s.aiAssistConfig.Provider,
				"model":            s.aiAssistConfig.Model,
			},
		})

		action := "DISABLED"
		if req.Enabled {
			action = "ENABLED"
		}
		s.logger.Info("AI assist mode changed",
			"action", action,
			"previous", previousEnabled,
			"provider", s.aiAssistConfig.Provider,
			"model", s.aiAssistConfig.Model,
		)
	}

	// Return current state
	provider, model, modeLabel := s.AIAssistInfo()

	response := AIModeResponse{
		Enabled:    s.IsAIAssistEnabled(),
		Provider:   provider,
		Model:      model,
		ModeLabel:  modeLabel,
		InstanceID: GetInstanceID(),
	}

	// If disabled, show configured provider/model info anyway
	if !response.Enabled {
		response.Provider = s.aiAssistConfig.Provider
		response.Model = s.aiAssistConfig.Model
		if response.Provider == "" {
			response.Provider = "none"
		}
		if response.Model == "" {
			response.Model = "none"
		}
		response.ModeLabel = "Disabled"
	}

	respondJSON(w, http.StatusOK, response)
}
