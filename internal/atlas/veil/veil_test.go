package veil

import (
	"testing"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
)

func TestSanitizeTransactions(t *testing.T) {
	transformer := NewTransformer(nil)

	// Create test transactions with PII
	txns := []domain.Transaction{
		{
			TransactionID:   "txn_001",
			AccountID:       "acc_123",
			Timestamp:       "2025-02-10T14:32:15Z",
			Amount:          -42.50,
			Currency:        "GBP",
			TransactionType: "DEBIT",
			MerchantName:    "COSTA COFFEE LONDON",    // Should be REDACTED
			Description:     "POS Purchase London",    // Should be REDACTED
			Category:        "EATING_OUT",
			Reference:       "REF123456",              // Should be REDACTED
		},
		{
			TransactionID:   "txn_002",
			AccountID:       "acc_123",
			Timestamp:       "2025-02-11T09:15:00Z",
			Amount:          100.00,
			Currency:        "GBP",
			TransactionType: "CREDIT",
			MerchantName:    "",
			Description:     "Bank Transfer from John Doe",
			Category:        "INCOME",
			Reference:       "TRF789",
		},
	}

	result, err := transformer.SanitizeTransactions(txns)
	if err != nil {
		t.Fatalf("SanitizeTransactions failed: %v", err)
	}

	sanitized, ok := result.Data.([]domain.SanitizedTransaction)
	if !ok {
		t.Fatalf("Expected []SanitizedTransaction, got %T", result.Data)
	}

	if len(sanitized) != 2 {
		t.Errorf("Expected 2 transactions, got %d", len(sanitized))
	}

	// Verify first transaction
	s1 := sanitized[0]
	if s1.TransactionID != "txn_001" {
		t.Errorf("TransactionID should be preserved")
	}
	if s1.Date != "2025-02-10" {
		t.Errorf("Date should be truncated to date only, got %s", s1.Date)
	}
	if s1.Amount != -42.50 {
		t.Errorf("Amount should be preserved")
	}
	if s1.Category != "EATING_OUT" {
		t.Errorf("Category should be preserved")
	}

	// Verify transformations were logged
	if len(result.TransformationsApplied) == 0 {
		t.Error("Expected transformations to be logged")
	}

	// Verify merchant, description, reference are NOT in sanitized struct
	// (The struct doesn't have these fields, so this is by design)
}

func TestAggregateTransactions(t *testing.T) {
	transformer := NewTransformer(nil)

	txns := []domain.Transaction{
		{TransactionID: "1", Amount: -50.00, Category: "FOOD"},
		{TransactionID: "2", Amount: -30.00, Category: "FOOD"},
		{TransactionID: "3", Amount: -25.00, Category: "TRANSPORT"},
		{TransactionID: "4", Amount: 500.00, Category: "INCOME"},
	}

	result, err := transformer.AggregateTransactions(txns, "2025-02")
	if err != nil {
		t.Fatalf("AggregateTransactions failed: %v", err)
	}

	summary, ok := result.Data.(*domain.TransactionSummary)
	if !ok {
		t.Fatalf("Expected *TransactionSummary, got %T", result.Data)
	}

	if summary.Period != "2025-02" {
		t.Errorf("Period = %s, want 2025-02", summary.Period)
	}

	if summary.TransactionCount != 4 {
		t.Errorf("TransactionCount = %d, want 4", summary.TransactionCount)
	}

	if summary.TotalIn != 500.00 {
		t.Errorf("TotalIn = %f, want 500.00", summary.TotalIn)
	}

	if summary.TotalOut != -105.00 {
		t.Errorf("TotalOut = %f, want -105.00", summary.TotalOut)
	}

	// Check category breakdown
	if len(summary.ByCategory) != 3 {
		t.Errorf("Expected 3 categories, got %d", len(summary.ByCategory))
	}
}

func TestRedactString(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"COSTA COFFEE", RedactedPlaceholder},
		{"John Doe", RedactedPlaceholder},
		{"", ""},
	}

	for _, tt := range tests {
		got := RedactString(tt.input)
		if got != tt.want {
			t.Errorf("RedactString(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestMaskAccountNumber(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"12345678", "****5678"},
		{"1234", "****"},
		{"123", "****"},
		{"", "****"},
	}

	for _, tt := range tests {
		got := MaskAccountNumber(tt.input)
		if got != tt.want {
			t.Errorf("MaskAccountNumber(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestMaskSortCode(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"040004", "**-**-04"},
		{"12", "**-**-**"},
		{"", "**-**-**"},
	}

	for _, tt := range tests {
		got := MaskSortCode(tt.input)
		if got != tt.want {
			t.Errorf("MaskSortCode(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// TestDeterminism verifies VEIL transformations are deterministic.
func TestDeterminism(t *testing.T) {
	transformer := NewTransformer(nil)

	txns := []domain.Transaction{
		{
			TransactionID: "txn_001",
			Timestamp:     "2025-02-10T14:32:15Z",
			Amount:        -42.50,
			Currency:      "GBP",
			MerchantName:  "COSTA COFFEE",
			Category:      "FOOD",
		},
	}

	// Run transformation 100 times
	var firstResult *TransformResult
	for i := 0; i < 100; i++ {
		result, err := transformer.SanitizeTransactions(txns)
		if err != nil {
			t.Fatalf("Iteration %d failed: %v", i, err)
		}

		if firstResult == nil {
			firstResult = result
			continue
		}

		// Compare results
		s1 := firstResult.Data.([]domain.SanitizedTransaction)
		s2 := result.Data.([]domain.SanitizedTransaction)

		if s1[0].Date != s2[0].Date || s1[0].Amount != s2[0].Amount {
			t.Errorf("VEIL transformation is not deterministic on iteration %d", i)
		}
	}
}
