package api

import (
	"net/http"

	"github.com/quantumlayer/atlas/internal/atlas/audit"
	"github.com/quantumlayer/atlas/internal/atlas/util"
)

// handleTrueLayerAuthStart initiates the TrueLayer OAuth flow.
func (s *Server) handleTrueLayerAuthStart(w http.ResponseWriter, r *http.Request) {
	customerRef := r.URL.Query().Get("customer_ref")
	if customerRef == "" {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "customer_ref is required")
		return
	}

	// Log auth start
	correlationID := util.GenerateCorrelationID()
	_ = s.auditStore.Append(&audit.Event{
		CorrelationID: correlationID,
		Type:          audit.EventTrueLayerAuthStarted,
		CustomerRef:   customerRef,
		Payload: map[string]any{
			"action": "oauth_start",
		},
	})

	authURL, err := s.trueLayerOAuth.GenerateAuthURL(customerRef)
	if err != nil {
		s.logger.Error("failed to generate auth URL", "error", err)

		_ = s.auditStore.Append(&audit.Event{
			CorrelationID: correlationID,
			Type:          audit.EventTrueLayerAuthFailed,
			CustomerRef:   customerRef,
			Payload: map[string]any{
				"error":  "auth_url_generation_failed",
				"reason": err.Error(),
			},
		})

		respondError(w, http.StatusInternalServerError, "AUTH_ERROR", "Failed to start authorization")
		return
	}

	// Redirect to TrueLayer Connect
	http.Redirect(w, r, authURL, http.StatusFound)
}

// handleTrueLayerCallback processes the OAuth callback from TrueLayer.
func (s *Server) handleTrueLayerCallback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()

	// Check for error response from TrueLayer
	if errCode := query.Get("error"); errCode != "" {
		errDesc := query.Get("error_description")
		s.logger.Warn("TrueLayer auth error",
			"error", errCode,
			"description", errDesc,
		)

		_ = s.auditStore.Append(&audit.Event{
			Type: audit.EventTrueLayerAuthFailed,
			Payload: map[string]any{
				"error":       errCode,
				"description": errDesc,
			},
		})

		// Return error response (in production, redirect to error page)
		respondJSON(w, http.StatusOK, map[string]any{
			"status":  "ERROR",
			"error":   errCode,
			"message": errDesc,
		})
		return
	}

	code := query.Get("code")
	state := query.Get("state")

	if code == "" || state == "" {
		respondError(w, http.StatusBadRequest, "INVALID_CALLBACK", "Missing code or state parameter")
		return
	}

	// Process callback - exchange code for tokens
	customerRef, err := s.trueLayerOAuth.HandleCallback(ctx, code, state)
	if err != nil {
		s.logger.Error("callback processing failed", "error", err)

		_ = s.auditStore.Append(&audit.Event{
			Type: audit.EventTrueLayerAuthFailed,
			Payload: map[string]any{
				"error":  "token_exchange_failed",
				"reason": err.Error(),
			},
		})

		respondJSON(w, http.StatusOK, map[string]any{
			"status":  "ERROR",
			"message": err.Error(),
		})
		return
	}

	// Log successful connection
	_ = s.auditStore.Append(&audit.Event{
		Type:        audit.EventTrueLayerAuthCompleted,
		CustomerRef: customerRef,
		Payload: map[string]any{
			"status": "connected",
		},
	})

	// Also log as connected event for backwards compatibility
	_ = s.auditStore.Append(&audit.Event{
		Type:        audit.EventTrueLayerConnected,
		CustomerRef: customerRef,
		Payload: map[string]any{
			"status": "connected",
		},
	})

	s.logger.Info("TrueLayer connection successful",
		"customer_ref", customerRef,
	)

	// Return success page (in production, redirect to app)
	respondJSON(w, http.StatusOK, map[string]any{
		"status":       "CONNECTED",
		"customer_ref": customerRef,
		"message":      "Bank account successfully connected",
	})
}

// handleTrueLayerStatus returns the TrueLayer connection status for a customer.
func (s *Server) handleTrueLayerStatus(w http.ResponseWriter, r *http.Request) {
	customerRef := r.URL.Query().Get("customer_ref")
	if customerRef == "" {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "customer_ref is required")
		return
	}

	status := s.tokenStore.GetStatus(customerRef)

	response := map[string]any{
		"customer_ref": status.CustomerRef,
		"status":       status.Status,
	}

	if status.Status == "CONNECTED" {
		response["connected_at"] = status.ConnectedAt
		response["expires_at"] = status.ExpiresAt
		response["scopes"] = status.Scopes
		response["provider"] = status.Provider
	}

	if status.Status == "NOT_CONNECTED" {
		response["connect_url"] = "/v1/truelayer/auth/start?customer_ref=" + customerRef
	}

	if status.Status == "EXPIRED" {
		response["message"] = "Token expired. Please reconnect your bank account."
		response["connect_url"] = "/v1/truelayer/auth/start?customer_ref=" + customerRef
	}

	respondJSON(w, http.StatusOK, response)
}
