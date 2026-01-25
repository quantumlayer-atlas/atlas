package policy

import (
	"log/slog"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
)

// Engine is the Policy Decision Point (PDP).
// It evaluates requests against rules and produces DETERMINISTIC decisions.
//
// CRITICAL: This engine does NOT use AI/ML for decisions.
// All decisions are based on explicit rules that can be audited and tested.
type Engine struct {
	rules  []Rule
	logger *slog.Logger
}

// NewEngine creates a new policy engine with the given rules.
func NewEngine(rules []Rule, logger *slog.Logger) *Engine {
	if logger == nil {
		logger = slog.Default()
	}
	return &Engine{
		rules:  rules,
		logger: logger,
	}
}

// NewDefaultEngine creates an engine with the default rules.
func NewDefaultEngine(logger *slog.Logger) *Engine {
	return NewEngine(DefaultRules(), logger)
}

// Evaluate applies policy rules to the input type and returns a decision.
//
// DETERMINISTIC GUARANTEE:
// Given the same input type, this function will ALWAYS return the same decision.
// There is no randomness, no external service calls, no ML inference.
func (e *Engine) Evaluate(inputType domain.InputType) *domain.PolicyDecision {
	e.logger.Debug("evaluating policy",
		"input_type", inputType,
	)

	// Find matching rule
	rule := FindMatchingRule(e.rules, inputType)

	// No matching rule = deny (fail closed)
	if rule == nil {
		e.logger.Warn("no matching rule, denying",
			"input_type", inputType,
		)
		return &domain.PolicyDecision{
			InputType:    inputType,
			Risk:         domain.RiskHigh,
			Outcome:      domain.OutcomeDeny,
			Obligations:  nil,
			Reason:       "No matching policy rule (fail closed)",
			MatchedRules: nil,
		}
	}

	e.logger.Info("policy decision made",
		"input_type", inputType,
		"rule_id", rule.ID,
		"risk", rule.Risk,
		"outcome", rule.Outcome,
	)

	return &domain.PolicyDecision{
		InputType:    inputType,
		Risk:         rule.Risk,
		Outcome:      rule.Outcome,
		Obligations:  rule.Obligations,
		Reason:       rule.Description,
		MatchedRules: []string{rule.ID},
	}
}

// EvaluateWithContext evaluates with additional context (for future extension).
// Currently delegates to Evaluate, but allows for context-aware rules later.
func (e *Engine) EvaluateWithContext(inputType domain.InputType, ctx EvaluationContext) *domain.PolicyDecision {
	// For now, context is logged but not used in decision
	e.logger.Debug("evaluating with context",
		"input_type", inputType,
		"agent_id", ctx.AgentID,
		"customer_ref", ctx.CustomerRef,
	)

	// Future: could use context for:
	// - Agent trust level adjustments
	// - Customer-specific policies
	// - Time-of-day restrictions
	// - Velocity checks

	return e.Evaluate(inputType)
}

// EvaluationContext provides additional context for policy evaluation.
type EvaluationContext struct {
	AgentID     string
	CustomerRef string
	Amount      float64
	Currency    string
}

// ClassifyRisk returns the risk level for an input type.
// This is a pure function with no side effects.
func ClassifyRisk(inputType domain.InputType) domain.RiskLevel {
	switch inputType {
	case domain.InputTypeBalanceCheck:
		return domain.RiskLow
	case domain.InputTypeTransactions:
		return domain.RiskMedium
	case domain.InputTypePaymentInit:
		return domain.RiskHigh
	default:
		return domain.RiskHigh // Unknown = high risk (fail closed)
	}
}

// Rules returns the current rules (for inspection/testing).
func (e *Engine) Rules() []Rule {
	return e.rules
}
