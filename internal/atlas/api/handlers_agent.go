package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/aiassist"
	"github.com/quantumlayer/atlas/internal/atlas/audit"
	"github.com/quantumlayer/atlas/internal/atlas/domain"
)

// handleAgentRequest processes incoming agent requests.
//
// CRITICAL FLOW:
// 1. Validate request (agent input is UNTRUSTED)
// 2. Check bank connection (if using TrueLayer)
// 3. Create workflow
// 4. Classify intent (DETERMINISTIC)
// 5. Apply policy (DETERMINISTIC - no AI)
// 6. Execute based on decision:
//   - ALLOW: Execute immediately
//   - ALLOW_WITH_OBLIGATIONS: Execute + apply VEIL
//   - REQUIRE_HUMAN: Queue for approval
//   - DENY: Reject
func (s *Server) handleAgentRequest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse request
	var req domain.AgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Failed to parse request body")
		return
	}

	// Validate request (UNTRUSTED INPUT)
	if err := domain.ValidateAgentRequest(&req); err != nil {
		s.logger.Warn("invalid agent request",
			"error", err,
			"agent_id", req.AgentID,
		)
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	// ENFORCE: If using TrueLayer, check connection before proceeding
	if s.useTrueLayer {
		connected, err := s.bankAdapter.IsConnected(ctx, req.CustomerRef)
		if err != nil {
			s.logger.Error("failed to check bank connection",
				"error", err,
				"customer_ref", req.CustomerRef,
			)
		}
		if !connected {
			s.logger.Warn("TrueLayer connection required but not found",
				"customer_ref", req.CustomerRef,
				"action_type", req.Input.Type,
			)
			respondError(w, http.StatusConflict, "BANK_NOT_CONNECTED",
				"No bank account connected via TrueLayer. Please connect your bank first.")
			return
		}
	}

	// Create workflow
	wf, err := s.orchestrator.CreateWorkflow(&req)
	if err != nil {
		s.logger.Error("failed to create workflow", "error", err)
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to process request")
		return
	}

	correlationID := wf.CorrelationID

	// Get bank provider info for audit
	bankProvider, bankEnvironment := s.BankProviderInfo()

	// Log request received (audit errors are non-fatal)
	_ = s.auditStore.Append(&audit.Event{
		CorrelationID: correlationID,
		Type:          audit.EventRequestReceived,
		AgentID:       req.AgentID,
		CustomerRef:   req.CustomerRef,
		Payload: map[string]any{
			"input_type":       req.Input.Type,
			"params":           req.Input.Params,
			"bank_provider":    bankProvider,
			"bank_environment": bankEnvironment,
		},
	})

	// Parse input type (normalize to known type)
	inputType := domain.ParseInputType(string(req.Input.Type))

	// Log classification (audit errors are non-fatal)
	_ = s.auditStore.Append(&audit.Event{
		CorrelationID: correlationID,
		Type:          audit.EventIntentClassified,
		AgentID:       req.AgentID,
		Payload: map[string]any{
			"classified_type": inputType,
			"original_type":   req.Input.Type,
		},
	})

	// Apply policy (DETERMINISTIC - no AI involved)
	decision := s.policyEngine.Evaluate(inputType)

	// Record decision in workflow
	if err := s.orchestrator.SetDecision(correlationID, decision); err != nil {
		s.logger.Error("failed to set decision", "error", err)
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to record decision")
		return
	}

	// Log decision (audit errors are non-fatal)
	_ = s.auditStore.Append(&audit.Event{
		CorrelationID: correlationID,
		Type:          audit.EventDecisionMade,
		AgentID:       req.AgentID,
		Payload: map[string]any{
			"risk":             decision.Risk,
			"outcome":          decision.Outcome,
			"reason":           decision.Reason,
			"rules":            decision.MatchedRules,
			"bank_provider":    bankProvider,
			"bank_environment": bankEnvironment,
		},
	})

	// Process based on decision
	response := s.processDecision(ctx, correlationID, &req, decision, bankProvider, bankEnvironment)

	// Log response (audit errors are non-fatal)
	_ = s.auditStore.Append(&audit.Event{
		CorrelationID: correlationID,
		Type:          audit.EventResponseSent,
		AgentID:       req.AgentID,
		Payload: map[string]any{
			"status": response.Status,
		},
	})

	// Determine HTTP status
	status := http.StatusOK
	if response.Status == domain.StatusPendingHumanApproval {
		status = http.StatusAccepted
	}

	respondJSON(w, status, response)
}

// processDecision executes the appropriate action based on policy decision.
func (s *Server) processDecision(ctx context.Context, correlationID string, req *domain.AgentRequest, decision *domain.PolicyDecision, bankProvider, bankEnvironment string) *domain.AgentResponse {
	// Build data source label
	var dataSourceLabel string
	if bankProvider == "truelayer" {
		dataSourceLabel = fmt.Sprintf("TrueLayer %s (Open Banking)", capitalizeFirst(bankEnvironment))
	} else {
		dataSourceLabel = "Mock Data (Simulated)"
	}

	response := &domain.AgentResponse{
		CorrelationID: correlationID,
		Decision: &domain.DecisionInfo{
			Risk:          decision.Risk,
			PolicyOutcome: decision.Outcome,
			Reason:        decision.Reason,
		},
		DataSource: &domain.DataSourceInfo{
			Provider:    bankProvider,
			Environment: bankEnvironment,
			Label:       dataSourceLabel,
		},
	}

	switch decision.Outcome {
	case domain.OutcomeAllow:
		return s.executeAllow(ctx, correlationID, req, response)

	case domain.OutcomeAllowWithObligations:
		// Extract obligation types
		obligations := make([]string, len(decision.Obligations))
		for i, o := range decision.Obligations {
			obligations[i] = o.Type
		}
		response.Decision.Obligations = obligations
		return s.executeWithObligations(ctx, correlationID, req, decision.Obligations, response)

	case domain.OutcomeRequireHuman:
		return s.escalateToHuman(ctx, correlationID, req, decision, response)

	case domain.OutcomeDeny:
		response.Status = domain.StatusDenied
		response.Error = &domain.ErrorInfo{
			Code:    "DENIED",
			Message: decision.Reason,
		}
		_ = s.orchestrator.TransitionTo(correlationID, domain.StateRejected)
		return response

	default:
		response.Status = domain.StatusFailed
		response.Error = &domain.ErrorInfo{
			Code:    "UNKNOWN_OUTCOME",
			Message: "Unknown policy outcome",
		}
		return response
	}
}

// capitalizeFirst capitalizes the first letter of a string.
func capitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	if s[0] >= 'a' && s[0] <= 'z' {
		return string(s[0]-32) + s[1:]
	}
	return s
}

// executeAllow executes a LOW risk action immediately.
func (s *Server) executeAllow(ctx context.Context, correlationID string, req *domain.AgentRequest, response *domain.AgentResponse) *domain.AgentResponse {
	_ = s.orchestrator.TransitionTo(correlationID, domain.StateExecuting)

	var result *domain.ActionResult
	var err error

	switch req.Input.Type {
	case domain.InputTypeBalanceCheck:
		result, err = s.executeBalance(ctx, req.CustomerRef)
	default:
		err = fmt.Errorf("unsupported action: %s", req.Input.Type)
	}

	if err != nil {
		s.logger.Error("execution failed", "error", err, "correlation_id", correlationID)
		response.Status = domain.StatusFailed
		response.Error = &domain.ErrorInfo{
			Code:    "EXECUTION_ERROR",
			Message: err.Error(),
		}
		_ = s.orchestrator.SetFailed(correlationID, response.Error)
		return response
	}

	response.Status = domain.StatusCompleted
	response.Result = result
	_ = s.orchestrator.SetResult(correlationID, result)

	// Get bank info for audit
	bankProvider, bankEnvironment := s.BankProviderInfo()

	_ = s.auditStore.Append(&audit.Event{
		CorrelationID: correlationID,
		Type:          audit.EventActionExecuted,
		AgentID:       req.AgentID,
		Payload: map[string]any{
			"result_type":      result.Type,
			"bank_provider":    bankProvider,
			"bank_environment": bankEnvironment,
		},
	})

	return response
}

// executeWithObligations executes with VEIL transformations.
func (s *Server) executeWithObligations(ctx context.Context, correlationID string, req *domain.AgentRequest, obligations []domain.Obligation, response *domain.AgentResponse) *domain.AgentResponse {
	_ = s.orchestrator.TransitionTo(correlationID, domain.StateExecuting)

	var result *domain.ActionResult
	var err error

	switch req.Input.Type {
	case domain.InputTypeTransactions:
		result, err = s.executeTransactionsWithVeil(ctx, req.CustomerRef, req.Input.Params.Days)
	default:
		err = fmt.Errorf("unsupported action: %s", req.Input.Type)
	}

	if err != nil {
		s.logger.Error("execution failed", "error", err, "correlation_id", correlationID)
		response.Status = domain.StatusFailed
		response.Error = &domain.ErrorInfo{
			Code:    "EXECUTION_ERROR",
			Message: err.Error(),
		}
		_ = s.orchestrator.SetFailed(correlationID, response.Error)
		return response
	}

	response.Status = domain.StatusCompleted
	response.Result = result
	_ = s.orchestrator.SetResult(correlationID, result)

	// Get bank info for audit
	bankProvider, bankEnvironment := s.BankProviderInfo()

	_ = s.auditStore.Append(&audit.Event{
		CorrelationID: correlationID,
		Type:          audit.EventVeilApplied,
		AgentID:       req.AgentID,
		Payload: map[string]any{
			"obligations":      obligations,
			"bank_provider":    bankProvider,
			"bank_environment": bankEnvironment,
		},
	})

	_ = s.auditStore.Append(&audit.Event{
		CorrelationID: correlationID,
		Type:          audit.EventActionExecuted,
		AgentID:       req.AgentID,
		Payload: map[string]any{
			"result_type":      result.Type,
			"bank_provider":    bankProvider,
			"bank_environment": bankEnvironment,
		},
	})

	return response
}

// escalateToHuman queues the request for human approval.
// Optionally generates an AI brief to assist the human operator (ADVISORY ONLY).
func (s *Server) escalateToHuman(ctx context.Context, correlationID string, req *domain.AgentRequest, decision *domain.PolicyDecision, response *domain.AgentResponse) *domain.AgentResponse {
	_ = s.orchestrator.SetPendingApproval(correlationID)

	// Get workflow to access expiry time
	wf, _ := s.orchestrator.GetWorkflow(correlationID)

	response.Status = domain.StatusPendingHumanApproval
	response.Next = &domain.NextActions{
		HumanApprovalURL: fmt.Sprintf("/v1/human/requests/%s", correlationID),
		PollURL:          fmt.Sprintf("/v1/human/requests/%s", correlationID),
	}

	_ = s.auditStore.Append(&audit.Event{
		CorrelationID: correlationID,
		Type:          audit.EventHumanApprovalRequested,
		AgentID:       req.AgentID,
		CustomerRef:   req.CustomerRef,
		Payload: map[string]any{
			"approval_url": response.Next.HumanApprovalURL,
		},
	})

	// Generate AI brief (ADVISORY ONLY - does not affect decision)
	// This runs asynchronously-ish but with strict timeout, so won't block
	if s.briefGenerator.IsEnabled() {
		briefCtx := s.buildBriefContext(correlationID, req, decision, wf)
		briefResult := s.briefGenerator.GenerateApprovalBrief(ctx, briefCtx)

		if briefResult.Generated && briefResult.Brief != "" {
			// Store brief with metadata in workflow
			meta := &domain.AIBriefMeta{
				Provider:  briefResult.Provider,
				Model:     briefResult.Model,
				LatencyMs: briefResult.LatencyMs,
			}
			_ = s.orchestrator.SetAIBriefWithMeta(correlationID, briefResult.Brief, meta)

			// Audit the AI assist action (no brief text in audit for privacy)
			_ = s.auditStore.Append(&audit.Event{
				CorrelationID: correlationID,
				Type:          audit.EventAIAssistBriefCreated,
				AgentID:       req.AgentID,
				Payload: map[string]any{
					"provider":   briefResult.Provider,
					"model":      briefResult.Model,
					"latency_ms": briefResult.LatencyMs,
					"brief_len":  len(briefResult.Brief),
				},
			})
		}
	}

	return response
}

// buildBriefContext creates a privacy-safe context for AI brief generation.
// CRITICAL: Never include raw PII or tokens.
func (s *Server) buildBriefContext(correlationID string, req *domain.AgentRequest, decision *domain.PolicyDecision, wf *domain.Workflow) *aiassist.BriefContext {
	// Hash customer ref for privacy
	hash := sha256.Sum256([]byte(req.CustomerRef))
	customerRefHash := hex.EncodeToString(hash[:8]) + "..."

	// Extract obligation names
	obligations := make([]string, len(decision.Obligations))
	for i, o := range decision.Obligations {
		obligations[i] = o.Type
	}

	briefCtx := &aiassist.BriefContext{
		CorrelationID:   correlationID,
		AgentID:         req.AgentID,
		CustomerRefHash: customerRefHash,
		IntentType:      string(req.Input.Type),
		RiskLevel:       string(decision.Risk),
		PolicyOutcome:   string(decision.Outcome),
		Obligations:     obligations,
		CreatedAt:       time.Now(),
	}

	// Add payment details if applicable (redacted)
	if req.Input.Type == domain.InputTypePaymentInit {
		briefCtx.Amount = req.Input.Params.AmountGBP
		briefCtx.Currency = req.Input.Params.Currency
		if briefCtx.Currency == "" {
			briefCtx.Currency = "GBP"
		}
		// Redact payee hint
		if req.Input.Params.ToAccountHint != "" {
			if len(req.Input.Params.ToAccountHint) > 4 {
				briefCtx.PayeeHint = req.Input.Params.ToAccountHint[:4] + "***"
			} else {
				briefCtx.PayeeHint = "***"
			}
		}
	}

	// Set expiry from workflow if available
	if wf != nil && wf.ExpiresAt != nil {
		briefCtx.ExpiresAt = *wf.ExpiresAt
	} else {
		briefCtx.ExpiresAt = time.Now().Add(5 * time.Minute)
	}

	return briefCtx
}

// executeBalance calls the bank adapter for balance.
func (s *Server) executeBalance(ctx context.Context, customerRef string) (*domain.ActionResult, error) {
	balance, err := s.bankAdapter.GetBalance(ctx, customerRef)
	if err != nil {
		return nil, err
	}

	return &domain.ActionResult{
		Type: domain.ResultTypeBalance,
		Data: balance,
	}, nil
}

// executeTransactionsWithVeil calls bank adapter and applies VEIL.
func (s *Server) executeTransactionsWithVeil(ctx context.Context, customerRef string, days int) (*domain.ActionResult, error) {
	if days <= 0 {
		days = 30
	}

	transactions, err := s.bankAdapter.GetTransactions(ctx, customerRef, days)
	if err != nil {
		return nil, err
	}

	// Apply VEIL transformations (PRIVACY-BEFORE-INTELLIGENCE)
	veilResult, err := s.veilTransformer.AggregateTransactions(transactions, fmt.Sprintf("last_%d_days", days))
	if err != nil {
		return nil, err
	}

	return &domain.ActionResult{
		Type: domain.ResultTypeTransactionsSummary,
		Data: veilResult.Data,
	}, nil
}
