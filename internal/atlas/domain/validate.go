package domain

import (
	"errors"
	"fmt"
	"strings"
)

// Validation errors
var (
	ErrEmptyAgentID         = errors.New("agent_id is required")
	ErrEmptyCustomerRef     = errors.New("customer_ref is required")
	ErrInvalidInputType     = errors.New("invalid input type")
	ErrInvalidAmount        = errors.New("amount must be positive")
	ErrMissingPaymentParams = errors.New("payment requires amount and currency")
)

// ValidateAgentRequest validates an incoming agent request.
// CRITICAL: Agent input is UNTRUSTED. Validate thoroughly.
func ValidateAgentRequest(req *AgentRequest) error {
	if req == nil {
		return errors.New("request is nil")
	}

	// Validate required fields
	if strings.TrimSpace(req.AgentID) == "" {
		return ErrEmptyAgentID
	}

	if strings.TrimSpace(req.CustomerRef) == "" {
		return ErrEmptyCustomerRef
	}

	// Validate input type
	if err := ValidateInputType(req.Input.Type); err != nil {
		return err
	}

	// Validate type-specific params
	switch req.Input.Type {
	case InputTypePaymentInit:
		if err := validatePaymentParams(&req.Input.Params); err != nil {
			return err
		}
	case InputTypeTransactions:
		if err := validateTransactionParams(&req.Input.Params); err != nil {
			return err
		}
	}

	return nil
}

// ValidateInputType checks if the input type is valid.
func ValidateInputType(t InputType) error {
	switch t {
	case InputTypeBalanceCheck, InputTypeTransactions, InputTypePaymentInit:
		return nil
	case InputTypeUnknown, "":
		return ErrInvalidInputType
	default:
		return fmt.Errorf("%w: %s", ErrInvalidInputType, t)
	}
}

// ParseInputType parses a string into an InputType.
// Unknown types return InputTypeUnknown (not an error - handled by policy).
func ParseInputType(s string) InputType {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "BALANCE_CHECK", "BALANCE":
		return InputTypeBalanceCheck
	case "TRANSACTIONS", "TRANSACTION_HISTORY":
		return InputTypeTransactions
	case "PAYMENT_INIT", "PAYMENT", "PAYMENT_INITIATION":
		return InputTypePaymentInit
	default:
		return InputTypeUnknown
	}
}

func validatePaymentParams(p *InputParams) error {
	if p.AmountGBP <= 0 {
		return ErrInvalidAmount
	}
	if strings.TrimSpace(p.Currency) == "" {
		p.Currency = "GBP" // Default
	}
	return nil
}

func validateTransactionParams(p *InputParams) error {
	if p.Days <= 0 {
		p.Days = 30 // Default to 30 days
	}
	if p.Days > 365 {
		p.Days = 365 // Cap at 1 year
	}
	return nil
}

// ValidateHumanDecision validates a human decision request.
func ValidateHumanDecision(req *HumanDecisionRequest) error {
	if req == nil {
		return errors.New("decision request is nil")
	}

	if strings.TrimSpace(req.HumanID) == "" {
		return errors.New("human_id is required")
	}

	switch req.Decision {
	case HumanApprove, HumanReject:
		return nil
	default:
		return fmt.Errorf("invalid decision: must be APPROVE or REJECT")
	}
}

// SanitizeString removes potentially dangerous characters from a string.
// Used for logging and display, not for security-critical operations.
func SanitizeString(s string, maxLen int) string {
	// Remove control characters
	s = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, s)

	// Truncate if needed
	if len(s) > maxLen {
		s = s[:maxLen] + "..."
	}

	return s
}
