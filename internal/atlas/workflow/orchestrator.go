package workflow

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
	"github.com/quantumlayer/atlas/internal/atlas/util"
)

// DefaultApprovalTimeout is the default timeout for human approvals.
const DefaultApprovalTimeout = 5 * time.Minute

// Orchestrator manages the lifecycle of agent requests.
type Orchestrator struct {
	store   Store
	timeout time.Duration
	logger  *slog.Logger
}

// NewOrchestrator creates a new workflow orchestrator.
func NewOrchestrator(store Store, logger *slog.Logger) *Orchestrator {
	if logger == nil {
		logger = slog.Default()
	}
	return &Orchestrator{
		store:   store,
		timeout: DefaultApprovalTimeout,
		logger:  logger,
	}
}

// CreateWorkflow initializes a new workflow for an agent request.
func (o *Orchestrator) CreateWorkflow(req *domain.AgentRequest) (*domain.Workflow, error) {
	correlationID := util.GenerateCorrelationID()

	wf := &domain.Workflow{
		CorrelationID: correlationID,
		AgentID:       req.AgentID,
		CustomerRef:   req.CustomerRef,
		State:         domain.StateReceived,
		Request:       req,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := o.store.Save(wf); err != nil {
		return nil, fmt.Errorf("failed to save workflow: %w", err)
	}

	o.logger.Info("workflow created",
		"correlation_id", correlationID,
		"agent_id", req.AgentID,
		"input_type", req.Input.Type,
	)

	return wf, nil
}

// GetWorkflow retrieves a workflow by correlation ID.
func (o *Orchestrator) GetWorkflow(correlationID string) (*domain.Workflow, error) {
	return o.store.Get(correlationID)
}

// TransitionTo moves a workflow to a new state.
func (o *Orchestrator) TransitionTo(correlationID string, newState domain.WorkflowState) error {
	wf, err := o.store.Get(correlationID)
	if err != nil {
		return err
	}

	if !CanTransition(wf.State, newState) {
		return fmt.Errorf("%w: cannot go from %s to %s", ErrInvalidTransition, wf.State, newState)
	}

	oldState := wf.State
	wf.State = newState
	wf.UpdatedAt = time.Now()

	if err := o.store.Save(wf); err != nil {
		return fmt.Errorf("failed to save state transition: %w", err)
	}

	o.logger.Info("workflow state transition",
		"correlation_id", correlationID,
		"from", oldState,
		"to", newState,
	)

	return nil
}

// SetDecision records the policy decision on a workflow.
func (o *Orchestrator) SetDecision(correlationID string, decision *domain.PolicyDecision) error {
	wf, err := o.store.Get(correlationID)
	if err != nil {
		return err
	}

	wf.Decision = decision
	wf.State = domain.StateEvaluated

	if err := o.store.Save(wf); err != nil {
		return fmt.Errorf("failed to save decision: %w", err)
	}

	o.logger.Info("policy decision recorded",
		"correlation_id", correlationID,
		"outcome", decision.Outcome,
		"risk", decision.Risk,
	)

	return nil
}

// SetPendingApproval marks a workflow as pending human approval.
func (o *Orchestrator) SetPendingApproval(correlationID string) error {
	wf, err := o.store.Get(correlationID)
	if err != nil {
		return err
	}

	expiresAt := time.Now().Add(o.timeout)
	wf.State = domain.StatePendingApproval
	wf.ExpiresAt = &expiresAt

	if err := o.store.Save(wf); err != nil {
		return fmt.Errorf("failed to save pending approval: %w", err)
	}

	o.logger.Info("workflow pending approval",
		"correlation_id", correlationID,
		"expires_at", expiresAt,
	)

	return nil
}

// SetAIBrief stores an AI-generated brief on a workflow.
// IMPORTANT: AI briefs are ADVISORY ONLY and do not affect policy decisions.
func (o *Orchestrator) SetAIBrief(correlationID string, brief string) error {
	return o.SetAIBriefWithMeta(correlationID, brief, nil)
}

// SetAIBriefWithMeta stores an AI-generated brief with metadata on a workflow.
// IMPORTANT: AI briefs are ADVISORY ONLY and do not affect policy decisions.
func (o *Orchestrator) SetAIBriefWithMeta(correlationID string, brief string, meta *domain.AIBriefMeta) error {
	wf, err := o.store.Get(correlationID)
	if err != nil {
		return err
	}

	wf.AIBrief = brief
	wf.AIBriefMeta = meta
	wf.UpdatedAt = time.Now()

	if err := o.store.Save(wf); err != nil {
		return fmt.Errorf("failed to save AI brief: %w", err)
	}

	o.logger.Debug("AI brief saved",
		"correlation_id", correlationID,
		"brief_length", len(brief),
	)

	return nil
}

// RecordHumanDecision records a human operator's decision.
func (o *Orchestrator) RecordHumanDecision(correlationID string, decision *domain.HumanDecision) error {
	wf, err := o.store.Get(correlationID)
	if err != nil {
		return err
	}

	// Check if already decided
	if wf.HumanDecision != nil {
		return ErrAlreadyDecided
	}

	// Check if expired
	if wf.ExpiresAt != nil && time.Now().After(*wf.ExpiresAt) {
		return ErrExpired
	}

	wf.HumanDecision = decision

	// Transition based on decision
	if decision.Decision == domain.HumanApprove {
		wf.State = domain.StateExecuting
	} else {
		wf.State = domain.StateRejected
	}

	if err := o.store.Save(wf); err != nil {
		return fmt.Errorf("failed to save human decision: %w", err)
	}

	o.logger.Info("human decision recorded",
		"correlation_id", correlationID,
		"decision", decision.Decision,
		"human_id", decision.HumanID,
	)

	return nil
}

// SetResult records the execution result.
func (o *Orchestrator) SetResult(correlationID string, result *domain.ActionResult) error {
	wf, err := o.store.Get(correlationID)
	if err != nil {
		return err
	}

	wf.Result = result
	wf.State = domain.StateCompleted

	if err := o.store.Save(wf); err != nil {
		return fmt.Errorf("failed to save result: %w", err)
	}

	o.logger.Info("workflow completed",
		"correlation_id", correlationID,
		"result_type", result.Type,
	)

	return nil
}

// SetFailed marks a workflow as failed.
func (o *Orchestrator) SetFailed(correlationID string, errInfo *domain.ErrorInfo) error {
	wf, err := o.store.Get(correlationID)
	if err != nil {
		return err
	}

	wf.Error = errInfo
	wf.State = domain.StateFailed

	if err := o.store.Save(wf); err != nil {
		return fmt.Errorf("failed to save error: %w", err)
	}

	o.logger.Warn("workflow failed",
		"correlation_id", correlationID,
		"error_code", errInfo.Code,
	)

	return nil
}

// GetPendingApprovals returns all pending approval requests.
func (o *Orchestrator) GetPendingApprovals() ([]*domain.Workflow, error) {
	return o.store.GetPendingApprovals()
}

// ExpireStaleApprovals finds and expires workflows that have timed out.
func (o *Orchestrator) ExpireStaleApprovals() (int, error) {
	pending, err := o.store.GetPendingApprovals()
	if err != nil {
		return 0, err
	}

	expired := 0
	now := time.Now()

	for _, wf := range pending {
		if wf.ExpiresAt != nil && now.After(*wf.ExpiresAt) {
			wf.State = domain.StateRejected
			wf.Error = &domain.ErrorInfo{
				Code:    "APPROVAL_TIMEOUT",
				Message: "Human approval not received within timeout period",
			}
			if err := o.store.Save(wf); err != nil {
				o.logger.Error("failed to expire workflow",
					"correlation_id", wf.CorrelationID,
					"error", err,
				)
				continue
			}
			expired++
			o.logger.Info("workflow expired",
				"correlation_id", wf.CorrelationID,
			)
		}
	}

	return expired, nil
}
