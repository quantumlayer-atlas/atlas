// Package policy implements the deterministic Policy Decision Point (PDP).
//
// CRITICAL DESIGN PRINCIPLE:
// Policy decisions are DETERMINISTIC and RULE-BASED.
// AI/ML is NOT used for policy decisions.
// AI may only assist in optional pre-processing (intent parsing) but NEVER
// makes final allow/deny/escalate decisions.
//
// This is the authoritative decision point. No external system overrides it.
package policy

import "github.com/quantumlayer/atlas/internal/atlas/domain"

// Rule represents a policy rule that maps input types to outcomes.
type Rule struct {
	// ID uniquely identifies this rule
	ID string

	// Name is a human-readable name
	Name string

	// Description explains what this rule does
	Description string

	// Priority determines evaluation order (higher = evaluated first)
	Priority int

	// InputType that this rule matches (empty = match all)
	InputType domain.InputType

	// Risk level assigned when this rule matches
	Risk domain.RiskLevel

	// Outcome when this rule matches
	Outcome domain.PolicyOutcome

	// Obligations to apply when this rule matches
	Obligations []domain.Obligation

	// Active indicates if this rule is enabled
	Active bool
}

// DefaultRules returns the default policy rules for the Banking PoC.
//
// RULE LOGIC (DETERMINISTIC):
// - BALANCE_CHECK => LOW risk => ALLOW (immediate execution)
// - TRANSACTIONS  => MEDIUM risk => ALLOW_WITH_OBLIGATIONS (sanitize data)
// - PAYMENT_INIT  => HIGH risk => REQUIRE_HUMAN (human approval required)
// - UNKNOWN       => HIGH risk => DENY (fail closed)
func DefaultRules() []Rule {
	return []Rule{
		{
			ID:          "rule_balance_allow",
			Name:        "Allow Balance Check",
			Description: "Balance checks are low risk and always allowed",
			Priority:    100,
			InputType:   domain.InputTypeBalanceCheck,
			Risk:        domain.RiskLow,
			Outcome:     domain.OutcomeAllow,
			Obligations: nil,
			Active:      true,
		},
		{
			ID:          "rule_transactions_veil",
			Name:        "Transactions with VEIL Sanitization",
			Description: "Transaction history requires privacy transformation before return",
			Priority:    100,
			InputType:   domain.InputTypeTransactions,
			Risk:        domain.RiskMedium,
			Outcome:     domain.OutcomeAllowWithObligations,
			Obligations: []domain.Obligation{
				{Type: "SANITIZE_TRANSACTIONS", Config: nil},
				{Type: "MINIMIZE_FIELDS", Config: nil},
			},
			Active: true,
		},
		{
			ID:          "rule_payment_human",
			Name:        "Payment Requires Human Approval",
			Description: "All payment initiations require human-in-the-loop approval",
			Priority:    100,
			InputType:   domain.InputTypePaymentInit,
			Risk:        domain.RiskHigh,
			Outcome:     domain.OutcomeRequireHuman,
			Obligations: nil,
			Active:      true,
		},
		{
			ID:          "rule_unknown_deny",
			Name:        "Deny Unknown Actions",
			Description: "Unknown or unclassified actions are denied (fail closed)",
			Priority:    1, // Lowest priority - catches everything else
			InputType:   domain.InputTypeUnknown,
			Risk:        domain.RiskHigh,
			Outcome:     domain.OutcomeDeny,
			Obligations: nil,
			Active:      true,
		},
	}
}

// FindMatchingRule returns the first active rule that matches the input type.
// Rules are evaluated in priority order (highest first).
func FindMatchingRule(rules []Rule, inputType domain.InputType) *Rule {
	var matched *Rule
	highestPriority := -1

	for i := range rules {
		rule := &rules[i]
		if !rule.Active {
			continue
		}

		if rule.InputType == inputType && rule.Priority > highestPriority {
			matched = rule
			highestPriority = rule.Priority
		}
	}

	// If no specific rule matched and input is unknown, use unknown rule
	if matched == nil && inputType == domain.InputTypeUnknown {
		for i := range rules {
			rule := &rules[i]
			if rule.Active && rule.InputType == domain.InputTypeUnknown {
				return rule
			}
		}
	}

	return matched
}
