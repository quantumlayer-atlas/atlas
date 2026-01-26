// Package domain defines the core types for ATLAS governance.
//
// IMPORTANT PRINCIPLES:
// - Agent input is UNTRUSTED
// - Policy decisions are DETERMINISTIC (not AI-driven)
// - Privacy transformations apply BEFORE any external system sees data
// - Human-in-the-loop required for HIGH risk actions
package domain

import "time"

// =============================================================================
// Request Types
// =============================================================================

// InputType represents the type of action requested by an agent.
// This is classified deterministically - no AI involved in classification.
type InputType string

const (
	InputTypeBalanceCheck InputType = "BALANCE_CHECK"
	InputTypeTransactions InputType = "TRANSACTIONS"
	InputTypePaymentInit  InputType = "PAYMENT_INIT"
	InputTypeUnknown      InputType = "UNKNOWN"
)

// AgentRequest represents an incoming request from an external agent.
// CRITICAL: All agent input is UNTRUSTED and must be validated.
type AgentRequest struct {
	// AgentID identifies the requesting agent (e.g., "Siri_iOS", "Alexa")
	AgentID string `json:"agent_id"`

	// CustomerRef identifies the customer context for this request
	CustomerRef string `json:"customer_ref"`

	// RequestID is an optional idempotency key provided by the agent
	RequestID string `json:"request_id,omitempty"`

	// Input contains the action details
	Input AgentInput `json:"input"`
}

// AgentInput contains the action type and parameters.
type AgentInput struct {
	// Type is the action type (BALANCE_CHECK, TRANSACTIONS, PAYMENT_INIT)
	Type InputType `json:"type"`

	// Params contains action-specific parameters
	Params InputParams `json:"params,omitempty"`
}

// InputParams contains optional parameters for different action types.
type InputParams struct {
	// For PAYMENT_INIT
	AmountGBP     float64 `json:"amount_gbp,omitempty"`
	Currency      string  `json:"currency,omitempty"`
	ToAccountHint string  `json:"to_account_hint,omitempty"`

	// For TRANSACTIONS
	Days int `json:"days,omitempty"`
}

// =============================================================================
// Response Types
// =============================================================================

// RequestStatus represents the current status of a request.
type RequestStatus string

const (
	StatusCompleted            RequestStatus = "COMPLETED"
	StatusPendingHumanApproval RequestStatus = "PENDING_HUMAN_APPROVAL"
	StatusDenied               RequestStatus = "DENIED"
	StatusFailed               RequestStatus = "FAILED"
)

// AgentResponse is returned to the agent after processing.
type AgentResponse struct {
	// CorrelationID links all events for this request
	CorrelationID string `json:"correlation_id"`

	// Status indicates the outcome
	Status RequestStatus `json:"status"`

	// Decision contains the policy decision details
	Decision *DecisionInfo `json:"decision,omitempty"`

	// Result contains the action result (if completed)
	Result *ActionResult `json:"result,omitempty"`

	// DataSource indicates where the bank data came from
	DataSource *DataSourceInfo `json:"data_source,omitempty"`

	// Next contains URLs for follow-up actions
	Next *NextActions `json:"next,omitempty"`

	// Error contains error details if failed
	Error *ErrorInfo `json:"error,omitempty"`
}

// DataSourceInfo indicates the origin of the bank data.
type DataSourceInfo struct {
	// Provider is the bank data provider (truelayer, mock)
	Provider string `json:"provider"`

	// Environment is the provider environment (sandbox, live, simulated)
	Environment string `json:"environment"`

	// Label is a human-readable description
	Label string `json:"label"`
}

// DecisionInfo contains details about the policy decision.
type DecisionInfo struct {
	Risk          RiskLevel     `json:"risk"`
	PolicyOutcome PolicyOutcome `json:"policy_outcome"`
	Obligations   []string      `json:"obligations,omitempty"`
	Reason        string        `json:"reason,omitempty"`
}

// ActionResult contains the result of an executed action.
type ActionResult struct {
	Type ResultType `json:"type"`
	Data any        `json:"data"`
}

// ResultType indicates what kind of result is returned.
type ResultType string

const (
	ResultTypeBalance             ResultType = "BALANCE"
	ResultTypeTransactionsSummary ResultType = "TRANSACTIONS_SUMMARY"
	ResultTypePayment             ResultType = "PAYMENT"
)

// NextActions contains URLs for follow-up actions.
type NextActions struct {
	HumanApprovalURL string `json:"human_approval_url,omitempty"`
	PollURL          string `json:"poll_url,omitempty"`
}

// ErrorInfo contains error details.
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// =============================================================================
// Risk and Policy Types
// =============================================================================

// RiskLevel represents the assessed risk of an action.
// Classification is DETERMINISTIC based on action type.
type RiskLevel string

const (
	RiskLow     RiskLevel = "LOW"
	RiskMedium  RiskLevel = "MEDIUM"
	RiskHigh    RiskLevel = "HIGH"
	RiskUnknown RiskLevel = "UNKNOWN"
)

// PolicyOutcome represents the deterministic policy decision.
// CRITICAL: This is NOT AI-driven. It is rule-based.
type PolicyOutcome string

const (
	// OutcomeAllow means the action is permitted immediately
	OutcomeAllow PolicyOutcome = "ALLOW"

	// OutcomeAllowWithObligations means the action is permitted with conditions
	// (e.g., data must be sanitized via VEIL-lite before returning)
	OutcomeAllowWithObligations PolicyOutcome = "ALLOW_WITH_OBLIGATIONS"

	// OutcomeRequireHuman means human approval is required before execution
	OutcomeRequireHuman PolicyOutcome = "REQUIRE_HUMAN"

	// OutcomeDeny means the action is not permitted
	OutcomeDeny PolicyOutcome = "DENY"
)

// PolicyDecision is the output of the Policy Decision Point (PDP).
type PolicyDecision struct {
	// InputType that was evaluated
	InputType InputType

	// Risk level assigned (deterministic based on input type)
	Risk RiskLevel

	// Outcome of policy evaluation (deterministic)
	Outcome PolicyOutcome

	// Obligations to apply (e.g., VEIL transformations)
	Obligations []Obligation

	// Reason explaining the decision
	Reason string

	// MatchedRules lists which policy rules contributed to this decision
	MatchedRules []string
}

// Obligation represents a requirement that must be fulfilled.
type Obligation struct {
	Type   string         `json:"type"`
	Config map[string]any `json:"config,omitempty"`
}

// =============================================================================
// Workflow Types
// =============================================================================

// WorkflowState represents the current state of a request workflow.
type WorkflowState string

const (
	StateReceived        WorkflowState = "RECEIVED"
	StateClassified      WorkflowState = "CLASSIFIED"
	StateEvaluated       WorkflowState = "EVALUATED"
	StatePendingApproval WorkflowState = "PENDING_APPROVAL"
	StateExecuting       WorkflowState = "EXECUTING"
	StateCompleted       WorkflowState = "COMPLETED"
	StateRejected        WorkflowState = "REJECTED"
	StateFailed          WorkflowState = "FAILED"
)

// Workflow tracks the lifecycle of a request.
type Workflow struct {
	CorrelationID string        `json:"correlation_id"`
	AgentID       string        `json:"agent_id"`
	CustomerRef   string        `json:"customer_ref"`
	State         WorkflowState `json:"state"`

	// Request is the original agent request
	Request *AgentRequest `json:"request"`

	// Decision is the policy decision (set after evaluation)
	Decision *PolicyDecision `json:"decision,omitempty"`

	// HumanDecision is the human operator's decision (if required)
	HumanDecision *HumanDecision `json:"human_decision,omitempty"`

	// AIBrief is an optional AI-generated summary to assist human operators.
	// IMPORTANT: This is ADVISORY ONLY and does not affect policy decisions.
	AIBrief string `json:"ai_brief,omitempty"`

	// AIBriefMeta contains metadata about the AI brief generation.
	AIBriefMeta *AIBriefMeta `json:"ai_brief_meta,omitempty"`

	// Result is the execution result (if completed)
	Result *ActionResult `json:"result,omitempty"`

	// Error details if failed
	Error *ErrorInfo `json:"error,omitempty"`

	// Timestamps
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// =============================================================================
// AI Assist Types (ADVISORY ONLY)
// =============================================================================

// AIBriefMeta contains metadata about the AI brief generation.
// IMPORTANT: AI briefs are ADVISORY ONLY and do not affect policy decisions.
type AIBriefMeta struct {
	// Provider is the AI provider used (ollama, openai, azure_openai, anthropic)
	Provider string `json:"provider"`

	// Model is the model name used
	Model string `json:"model"`

	// LatencyMs is how long generation took
	LatencyMs int64 `json:"latency_ms"`

	// DisabledReason indicates why AI brief was not generated (if applicable)
	// Values: "AI_DISABLED", "AI_ERROR", "" (empty if generated successfully)
	DisabledReason string `json:"disabled_reason,omitempty"`
}

// =============================================================================
// Human-in-the-Loop Types
// =============================================================================

// HumanDecisionType is the decision made by a human operator.
type HumanDecisionType string

const (
	HumanApprove HumanDecisionType = "APPROVE"
	HumanReject  HumanDecisionType = "REJECT"
)

// HumanDecisionRequest is the request body for human decision submission.
type HumanDecisionRequest struct {
	Decision HumanDecisionType `json:"decision"`
	HumanID  string            `json:"human_id"`
	Reason   string            `json:"reason,omitempty"`
}

// HumanDecision records a decision made by a human operator.
type HumanDecision struct {
	Decision  HumanDecisionType `json:"decision"`
	HumanID   string            `json:"human_id"`
	Reason    string            `json:"reason,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

// PendingApproval represents a request awaiting human approval.
type PendingApproval struct {
	CorrelationID string      `json:"correlation_id"`
	AgentID       string      `json:"agent_id"`
	CustomerRef   string      `json:"customer_ref"`
	InputType     InputType   `json:"input_type"`
	Params        InputParams `json:"params"`
	Risk          RiskLevel   `json:"risk"`
	CreatedAt     time.Time   `json:"created_at"`
	ExpiresAt     time.Time   `json:"expires_at"`
}

// =============================================================================
// Banking Types
// =============================================================================

// Balance represents an account balance.
type Balance struct {
	AccountID string  `json:"account_id"`
	Current   float64 `json:"current"`
	Available float64 `json:"available"`
	Currency  string  `json:"currency"`
	UpdatedAt string  `json:"updated_at"`
}

// Transaction represents a bank transaction.
type Transaction struct {
	TransactionID   string  `json:"transaction_id"`
	AccountID       string  `json:"account_id"`
	Timestamp       string  `json:"timestamp"`
	Amount          float64 `json:"amount"`
	Currency        string  `json:"currency"`
	TransactionType string  `json:"transaction_type"`
	MerchantName    string  `json:"merchant_name,omitempty"`
	Description     string  `json:"description,omitempty"`
	Category        string  `json:"category,omitempty"`
	Reference       string  `json:"reference,omitempty"`
}

// PaymentRequest represents a payment initiation request.
type PaymentRequest struct {
	PayeeName string  `json:"payee_name"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Reference string  `json:"reference,omitempty"`
}

// PaymentResult represents the result of a payment initiation.
type PaymentResult struct {
	PaymentID string  `json:"payment_id"`
	Status    string  `json:"status"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	PayeeName string  `json:"payee_name"`
	CreatedAt string  `json:"created_at"`
}

// =============================================================================
// VEIL-lite Types (Privacy Transformations)
// =============================================================================

// SanitizedTransaction is a privacy-transformed transaction.
// CRITICAL: Apply BEFORE returning to agent. Privacy-before-intelligence.
type SanitizedTransaction struct {
	TransactionID   string  `json:"transaction_id"`
	Date            string  `json:"date"` // Date only, no timestamp
	Amount          float64 `json:"amount"`
	Currency        string  `json:"currency"`
	TransactionType string  `json:"transaction_type"`
	Category        string  `json:"category,omitempty"`
	// MerchantName, Description, Reference are REDACTED
}

// TransactionSummary is an aggregated summary of transactions.
type TransactionSummary struct {
	Period           string            `json:"period"`
	TotalIn          float64           `json:"total_in"`
	TotalOut         float64           `json:"total_out"`
	TransactionCount int               `json:"transaction_count"`
	ByCategory       []CategorySummary `json:"by_category,omitempty"`
}

// CategorySummary summarizes transactions by category.
type CategorySummary struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
	Count    int     `json:"count"`
}
