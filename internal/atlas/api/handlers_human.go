package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/quantumlayer/atlas/internal/atlas/audit"
	"github.com/quantumlayer/atlas/internal/atlas/domain"
	"github.com/quantumlayer/atlas/internal/atlas/workflow"
)

// handleListPendingRequests returns all pending approval requests.
func (s *Server) handleListPendingRequests(w http.ResponseWriter, r *http.Request) {
	pending, err := s.orchestrator.GetPendingApprovals()
	if err != nil {
		s.logger.Error("failed to get pending approvals", "error", err)
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve pending requests")
		return
	}

	// Convert to simplified format
	requests := make([]map[string]any, len(pending))
	for i, wf := range pending {
		var expiresAt string
		if wf.ExpiresAt != nil {
			expiresAt = wf.ExpiresAt.Format(time.RFC3339)
		}

		requests[i] = map[string]any{
			"correlation_id": wf.CorrelationID,
			"agent_id":       wf.AgentID,
			"customer_ref":   wf.CustomerRef,
			"input_type":     wf.Request.Input.Type,
			"params":         wf.Request.Input.Params,
			"risk_level":     wf.Decision.Risk,
			"status":         wf.State,
			"created_at":     wf.CreatedAt.Format(time.RFC3339),
			"expires_at":     expiresAt,
		}
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"requests": requests,
		"total":    len(requests),
	})
}

// handleGetPendingRequest returns details of a specific pending request.
func (s *Server) handleGetPendingRequest(w http.ResponseWriter, r *http.Request) {
	correlationID := chi.URLParam(r, "correlation_id")
	if correlationID == "" {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "correlation_id is required")
		return
	}

	wf, err := s.orchestrator.GetWorkflow(correlationID)
	if err != nil {
		if err == workflow.ErrNotFound {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Request not found")
			return
		}
		s.logger.Error("failed to get workflow", "error", err)
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve request")
		return
	}

	// Get audit events for timeline
	events, _ := s.auditStore.GetByCorrelationID(correlationID)
	timeline := make([]map[string]any, len(events))
	for i, evt := range events {
		timeline[i] = map[string]any{
			"event":     evt.Type,
			"timestamp": evt.Timestamp,
			"data":      evt.Payload,
		}
	}

	var expiresAt string
	if wf.ExpiresAt != nil {
		expiresAt = wf.ExpiresAt.Format(time.RFC3339)
	}

	var riskFactors []string
	if wf.Decision != nil {
		switch wf.Decision.Risk {
		case domain.RiskHigh:
			riskFactors = append(riskFactors, "Action type requires human approval")
		}
		if wf.Decision.Outcome == domain.OutcomeRequireHuman {
			riskFactors = append(riskFactors, wf.Decision.Reason)
		}
	}

	response := map[string]any{
		"correlation_id": wf.CorrelationID,
		"agent_id":       wf.AgentID,
		"customer_ref":   wf.CustomerRef,
		"action":         wf.Request.Input.Type,
		"params":         wf.Request.Input.Params,
		"status":         wf.State,
		"created_at":     wf.CreatedAt.Format(time.RFC3339),
		"expires_at":     expiresAt,
		"timeline":       timeline,
	}

	if wf.Decision != nil {
		response["risk_level"] = wf.Decision.Risk
		response["risk_factors"] = riskFactors
	}

	if wf.HumanDecision != nil {
		response["human_decision"] = map[string]any{
			"decision":  wf.HumanDecision.Decision,
			"human_id":  wf.HumanDecision.HumanID,
			"reason":    wf.HumanDecision.Reason,
			"timestamp": wf.HumanDecision.Timestamp.Format(time.RFC3339),
		}
	}

	if wf.Result != nil {
		response["result"] = wf.Result
	}

	// Include AI-generated brief if available (ADVISORY ONLY)
	if wf.AIBrief != "" {
		response["ai_brief"] = wf.AIBrief
		if wf.AIBriefMeta != nil {
			response["ai_brief_meta"] = map[string]any{
				"provider":   wf.AIBriefMeta.Provider,
				"model":      wf.AIBriefMeta.Model,
				"latency_ms": wf.AIBriefMeta.LatencyMs,
			}
		}
	}

	respondJSON(w, http.StatusOK, response)
}

// handleHumanDecision processes a human operator's approval/denial.
func (s *Server) handleHumanDecision(w http.ResponseWriter, r *http.Request) {
	correlationID := chi.URLParam(r, "correlation_id")
	if correlationID == "" {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "correlation_id is required")
		return
	}

	// Parse decision request
	var req domain.HumanDecisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Failed to parse request body")
		return
	}

	// Validate decision
	if err := domain.ValidateHumanDecision(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	// Get workflow
	wf, err := s.orchestrator.GetWorkflow(correlationID)
	if err != nil {
		if err == workflow.ErrNotFound {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Request not found")
			return
		}
		s.logger.Error("failed to get workflow", "error", err)
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve request")
		return
	}

	// Check if in correct state
	if wf.State != domain.StatePendingApproval {
		respondError(w, http.StatusConflict, "INVALID_STATE", "Request is not pending approval")
		return
	}

	// Record human decision
	decision := &domain.HumanDecision{
		Decision:  req.Decision,
		HumanID:   req.HumanID,
		Reason:    req.Reason,
		Timestamp: time.Now(),
	}

	if err := s.orchestrator.RecordHumanDecision(correlationID, decision); err != nil {
		switch err {
		case workflow.ErrAlreadyDecided:
			respondError(w, http.StatusConflict, "ALREADY_DECIDED", "Decision already submitted")
		case workflow.ErrExpired:
			respondError(w, http.StatusGone, "EXPIRED", "Request has expired")
		default:
			s.logger.Error("failed to record decision", "error", err)
			respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to record decision")
		}
		return
	}

	// Log human decision
	_ = s.auditStore.Append(&audit.Event{
		CorrelationID: correlationID,
		Type:          audit.EventHumanDecisionReceived,
		HumanID:       req.HumanID,
		Payload: map[string]any{
			"decision": req.Decision,
			"reason":   req.Reason,
		},
	})

	// If approved, execute the action
	if req.Decision == domain.HumanApprove {
		s.executeApprovedAction(r.Context(), correlationID, wf)
	}

	// Refresh workflow state
	wf, _ = s.orchestrator.GetWorkflow(correlationID)

	respondJSON(w, http.StatusOK, map[string]any{
		"correlation_id": correlationID,
		"status":         "DECISION_RECORDED",
		"decision":       req.Decision,
		"user_id":        req.HumanID,
		"next_state":     wf.State,
	})
}

// executeApprovedAction executes the action after human approval.
func (s *Server) executeApprovedAction(ctx context.Context, correlationID string, wf *domain.Workflow) {
	// For payment initiation
	if wf.Request.Input.Type == domain.InputTypePaymentInit {
		payment := &domain.PaymentRequest{
			PayeeName: wf.Request.Input.Params.ToAccountHint,
			Amount:    wf.Request.Input.Params.AmountGBP,
			Currency:  wf.Request.Input.Params.Currency,
		}

		result, err := s.bankAdapter.InitiatePayment(ctx, wf.CustomerRef, payment)
		if err != nil {
			s.logger.Error("payment initiation failed", "error", err, "correlation_id", correlationID)
			_ = s.orchestrator.SetFailed(correlationID, &domain.ErrorInfo{
				Code:    "PAYMENT_FAILED",
				Message: err.Error(),
			})

			_ = s.auditStore.Append(&audit.Event{
				CorrelationID: correlationID,
				Type:          audit.EventActionFailed,
				Payload: map[string]any{
					"error": err.Error(),
				},
			})
			return
		}

		_ = s.orchestrator.SetResult(correlationID, &domain.ActionResult{
			Type: domain.ResultTypePayment,
			Data: result,
		})

		_ = s.auditStore.Append(&audit.Event{
			CorrelationID: correlationID,
			Type:          audit.EventActionExecuted,
			Payload: map[string]any{
				"payment_id": result.PaymentID,
				"status":     result.Status,
				"amount":     fmt.Sprintf("%.2f %s", result.Amount, result.Currency),
			},
		})
	}
}
