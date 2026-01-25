// Package aiassist provides optional AI-generated decision support for human operators.
//
// CRITICAL: AI is ADVISORY ONLY. Policy decisions remain deterministic.
// The BriefGenerator provides contextual summaries to assist humans during HITL approval,
// but AI output NEVER influences the PDP (Policy Decision Point).
//
// If AI is disabled or fails, the system continues normally - AI assist is optional.
package aiassist

import (
	"context"
	"time"
)

// BriefContext contains the minimal, privacy-safe context for generating an approval brief.
// IMPORTANT: This struct must NOT contain raw PII or tokens.
type BriefContext struct {
	// CorrelationID links to the workflow
	CorrelationID string `json:"correlation_id"`

	// AgentID identifies the requesting agent (e.g., "Siri_iOS")
	AgentID string `json:"agent_id"`

	// CustomerRefHash is a hashed/redacted customer reference (never raw)
	CustomerRefHash string `json:"customer_ref_hash"`

	// IntentType is the classified action type
	IntentType string `json:"intent_type"`

	// Risk level assigned by policy
	RiskLevel string `json:"risk_level"`

	// PolicyOutcome from the deterministic PDP
	PolicyOutcome string `json:"policy_outcome"`

	// Obligations that will be applied
	Obligations []string `json:"obligations,omitempty"`

	// Amount and currency for payment requests
	Amount   float64 `json:"amount,omitempty"`
	Currency string  `json:"currency,omitempty"`

	// PayeeHint for payment requests (redacted/partial)
	PayeeHint string `json:"payee_hint,omitempty"`

	// AuditSummary is a brief summary of audit events
	AuditSummary string `json:"audit_summary,omitempty"`

	// CreatedAt when the request was received
	CreatedAt time.Time `json:"created_at"`

	// ExpiresAt when approval will timeout
	ExpiresAt time.Time `json:"expires_at"`
}

// BriefMeta contains metadata about the AI brief generation.
// This is exposed in API responses to provide transparency.
type BriefMeta struct {
	// Provider is the AI provider used (ollama, openai, azure_openai, anthropic)
	Provider string `json:"provider"`

	// Model is the model name used
	Model string `json:"model"`

	// LatencyMs is how long generation took
	LatencyMs int64 `json:"latency_ms"`
}

// BriefResult contains the generated brief and metadata.
type BriefResult struct {
	// Brief is the AI-generated text for the human operator
	Brief string `json:"brief"`

	// Model used to generate the brief
	Model string `json:"model,omitempty"`

	// Provider used to generate the brief
	Provider string `json:"provider,omitempty"`

	// LatencyMs is how long generation took
	LatencyMs int64 `json:"latency_ms"`

	// Generated is false if AI is disabled or failed
	Generated bool `json:"generated"`

	// Error message if generation failed (not exposed to user)
	Error string `json:"error,omitempty"`
}

// Meta returns BriefMeta for API responses.
func (r *BriefResult) Meta() *BriefMeta {
	if !r.Generated {
		return nil
	}
	return &BriefMeta{
		Provider:  r.Provider,
		Model:     r.Model,
		LatencyMs: r.LatencyMs,
	}
}

// BriefGenerator generates approval briefs to assist human operators.
// CRITICAL: This is ADVISORY ONLY. Implementations must:
// - Never include raw PII in prompts
// - Never log tokens or sensitive data
// - Fail gracefully (return empty brief, don't block workflow)
// - Use strict timeouts (3-5 seconds max)
type BriefGenerator interface {
	// GenerateApprovalBrief creates a brief to help a human operator make a decision.
	// Returns an empty BriefResult if AI is disabled or on failure (never blocks).
	GenerateApprovalBrief(ctx context.Context, briefCtx *BriefContext) *BriefResult

	// IsEnabled returns true if AI assistance is active.
	IsEnabled() bool

	// Provider returns the AI provider name (e.g., "ollama", "openai", "noop").
	Provider() string
}
