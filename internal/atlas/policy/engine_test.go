package policy

import (
	"testing"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
)

// TestClassifyRisk verifies risk classification is DETERMINISTIC.
func TestClassifyRisk(t *testing.T) {
	tests := []struct {
		name      string
		inputType domain.InputType
		wantRisk  domain.RiskLevel
	}{
		{
			name:      "balance check is LOW risk",
			inputType: domain.InputTypeBalanceCheck,
			wantRisk:  domain.RiskLow,
		},
		{
			name:      "transactions is MEDIUM risk",
			inputType: domain.InputTypeTransactions,
			wantRisk:  domain.RiskMedium,
		},
		{
			name:      "payment init is HIGH risk",
			inputType: domain.InputTypePaymentInit,
			wantRisk:  domain.RiskHigh,
		},
		{
			name:      "unknown is HIGH risk (fail closed)",
			inputType: domain.InputTypeUnknown,
			wantRisk:  domain.RiskHigh,
		},
		{
			name:      "empty string is HIGH risk",
			inputType: domain.InputType(""),
			wantRisk:  domain.RiskHigh,
		},
		{
			name:      "arbitrary string is HIGH risk",
			inputType: domain.InputType("HACK_THE_BANK"),
			wantRisk:  domain.RiskHigh,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ClassifyRisk(tt.inputType)
			if got != tt.wantRisk {
				t.Errorf("ClassifyRisk(%q) = %q, want %q", tt.inputType, got, tt.wantRisk)
			}

			// CRITICAL: Verify determinism - same input = same output
			got2 := ClassifyRisk(tt.inputType)
			if got != got2 {
				t.Errorf("ClassifyRisk is not deterministic: %q != %q", got, got2)
			}
		})
	}
}

// TestEngineEvaluate verifies policy evaluation is DETERMINISTIC.
func TestEngineEvaluate(t *testing.T) {
	engine := NewDefaultEngine(nil)

	tests := []struct {
		name        string
		inputType   domain.InputType
		wantRisk    domain.RiskLevel
		wantOutcome domain.PolicyOutcome
		wantObligs  int
	}{
		{
			name:        "BALANCE_CHECK => ALLOW",
			inputType:   domain.InputTypeBalanceCheck,
			wantRisk:    domain.RiskLow,
			wantOutcome: domain.OutcomeAllow,
			wantObligs:  0,
		},
		{
			name:        "TRANSACTIONS => ALLOW_WITH_OBLIGATIONS",
			inputType:   domain.InputTypeTransactions,
			wantRisk:    domain.RiskMedium,
			wantOutcome: domain.OutcomeAllowWithObligations,
			wantObligs:  2, // SANITIZE_TRANSACTIONS, MINIMIZE_FIELDS
		},
		{
			name:        "PAYMENT_INIT => REQUIRE_HUMAN",
			inputType:   domain.InputTypePaymentInit,
			wantRisk:    domain.RiskHigh,
			wantOutcome: domain.OutcomeRequireHuman,
			wantObligs:  0,
		},
		{
			name:        "UNKNOWN => DENY",
			inputType:   domain.InputTypeUnknown,
			wantRisk:    domain.RiskHigh,
			wantOutcome: domain.OutcomeDeny,
			wantObligs:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision := engine.Evaluate(tt.inputType)

			if decision.Risk != tt.wantRisk {
				t.Errorf("Risk = %q, want %q", decision.Risk, tt.wantRisk)
			}

			if decision.Outcome != tt.wantOutcome {
				t.Errorf("Outcome = %q, want %q", decision.Outcome, tt.wantOutcome)
			}

			if len(decision.Obligations) != tt.wantObligs {
				t.Errorf("Obligations count = %d, want %d", len(decision.Obligations), tt.wantObligs)
			}

			// CRITICAL: Verify determinism - run 100 times, same result
			for i := 0; i < 100; i++ {
				d2 := engine.Evaluate(tt.inputType)
				if d2.Outcome != decision.Outcome || d2.Risk != decision.Risk {
					t.Fatalf("Engine is not deterministic on iteration %d", i)
				}
			}
		})
	}
}

// TestEngineNoMatchingRule verifies fail-closed behavior.
func TestEngineNoMatchingRule(t *testing.T) {
	// Create engine with only one rule
	engine := NewEngine([]Rule{
		{
			ID:        "rule_balance_only",
			InputType: domain.InputTypeBalanceCheck,
			Risk:      domain.RiskLow,
			Outcome:   domain.OutcomeAllow,
			Active:    true,
		},
	}, nil)

	// Try an input type with no matching rule
	decision := engine.Evaluate(domain.InputTypePaymentInit)

	// Should deny (fail closed)
	if decision.Outcome != domain.OutcomeDeny {
		t.Errorf("Expected DENY for unmatched input, got %q", decision.Outcome)
	}

	if decision.Risk != domain.RiskHigh {
		t.Errorf("Expected HIGH risk for unmatched input, got %q", decision.Risk)
	}
}

// TestFindMatchingRule verifies rule matching logic.
func TestFindMatchingRule(t *testing.T) {
	rules := DefaultRules()

	// Test each input type finds correct rule
	testCases := []struct {
		inputType domain.InputType
		wantID    string
	}{
		{domain.InputTypeBalanceCheck, "rule_balance_allow"},
		{domain.InputTypeTransactions, "rule_transactions_veil"},
		{domain.InputTypePaymentInit, "rule_payment_human"},
		{domain.InputTypeUnknown, "rule_unknown_deny"},
	}

	for _, tc := range testCases {
		rule := FindMatchingRule(rules, tc.inputType)
		if rule == nil {
			t.Errorf("No rule found for %q", tc.inputType)
			continue
		}
		if rule.ID != tc.wantID {
			t.Errorf("For %q, got rule %q, want %q", tc.inputType, rule.ID, tc.wantID)
		}
	}
}

// TestObligationsForTransactions verifies VEIL obligations are set.
func TestObligationsForTransactions(t *testing.T) {
	engine := NewDefaultEngine(nil)
	decision := engine.Evaluate(domain.InputTypeTransactions)

	expectedObligs := map[string]bool{
		"SANITIZE_TRANSACTIONS": false,
		"MINIMIZE_FIELDS":       false,
	}

	for _, oblig := range decision.Obligations {
		if _, ok := expectedObligs[oblig.Type]; ok {
			expectedObligs[oblig.Type] = true
		}
	}

	for name, found := range expectedObligs {
		if !found {
			t.Errorf("Missing obligation: %s", name)
		}
	}
}
