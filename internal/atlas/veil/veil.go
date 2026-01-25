// Package veil implements VEIL-lite privacy transformations.
//
// CRITICAL PRINCIPLE: Privacy-Before-Intelligence
//
// VEIL-lite applies BEFORE any data is returned to untrusted agents or
// processed by AI systems. This ensures:
// 1. Sensitive PII never leaves the governance boundary unprotected
// 2. AI systems only see sanitized data
// 3. Audit trail shows what transformations were applied
//
// Transformations are DETERMINISTIC and REVERSIBLE (for authorized users).
package veil

import (
	"fmt"
	"log/slog"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
	"github.com/quantumlayer/atlas/internal/atlas/util"
)

const (
	// RedactedPlaceholder is used to replace sensitive values.
	RedactedPlaceholder = "[REDACTED]"
)

// Transformer applies privacy transformations to data.
type Transformer struct {
	logger *slog.Logger
}

// NewTransformer creates a new VEIL-lite transformer.
func NewTransformer(logger *slog.Logger) *Transformer {
	if logger == nil {
		logger = slog.Default()
	}
	return &Transformer{logger: logger}
}

// TransformResult contains the transformed data and metadata.
type TransformResult struct {
	// Data is the transformed output
	Data any

	// TransformationsApplied lists what was done
	TransformationsApplied []TransformationLog
}

// TransformationLog records a single transformation.
type TransformationLog struct {
	Field          string `json:"field"`
	TransformType  string `json:"transform_type"`
	OriginalType   string `json:"original_type"`
	ResultType     string `json:"result_type"`
}

// SanitizeTransactions applies privacy transformations to transaction data.
//
// Transformations:
// - Merchant names: REDACTED
// - Descriptions: REDACTED
// - References: REDACTED
// - Timestamps: Truncated to date only
// - Categories: Preserved (useful for budgeting)
// - Amounts: Preserved (needed for summaries)
func (t *Transformer) SanitizeTransactions(txns []domain.Transaction) (*TransformResult, error) {
	t.logger.Info("applying VEIL transformations",
		"transaction_count", len(txns),
	)

	sanitized := make([]domain.SanitizedTransaction, len(txns))
	logs := []TransformationLog{}

	for i, txn := range txns {
		// Transform each field
		sanitized[i] = domain.SanitizedTransaction{
			TransactionID:   txn.TransactionID,
			Date:            util.DateOnlyFromISO(txn.Timestamp),
			Amount:          txn.Amount,
			Currency:        txn.Currency,
			TransactionType: txn.TransactionType,
			Category:        txn.Category,
			// MerchantName, Description, Reference are NOT included (REDACTED)
		}

		// Log transformations for first transaction (representative)
		if i == 0 {
			if txn.MerchantName != "" {
				logs = append(logs, TransformationLog{
					Field:         "merchant_name",
					TransformType: "REDACT",
					OriginalType:  "string",
					ResultType:    "omitted",
				})
			}
			if txn.Description != "" {
				logs = append(logs, TransformationLog{
					Field:         "description",
					TransformType: "REDACT",
					OriginalType:  "string",
					ResultType:    "omitted",
				})
			}
			if txn.Reference != "" {
				logs = append(logs, TransformationLog{
					Field:         "reference",
					TransformType: "REDACT",
					OriginalType:  "string",
					ResultType:    "omitted",
				})
			}
			logs = append(logs, TransformationLog{
				Field:         "timestamp",
				TransformType: "TRUNCATE_TO_DATE",
				OriginalType:  "datetime",
				ResultType:    "date",
			})
		}
	}

	t.logger.Info("VEIL transformations complete",
		"transformations_applied", len(logs),
	)

	return &TransformResult{
		Data:                   sanitized,
		TransformationsApplied: logs,
	}, nil
}

// AggregateTransactions creates a summary from raw transactions.
// This is a more aggressive privacy transformation that only returns totals.
func (t *Transformer) AggregateTransactions(txns []domain.Transaction, period string) (*TransformResult, error) {
	t.logger.Info("aggregating transactions",
		"transaction_count", len(txns),
		"period", period,
	)

	// Calculate totals
	var totalIn, totalOut float64
	categoryTotals := make(map[string]*domain.CategorySummary)

	for _, txn := range txns {
		if txn.Amount >= 0 {
			totalIn += txn.Amount
		} else {
			totalOut += txn.Amount
		}

		// Aggregate by category
		cat := txn.Category
		if cat == "" {
			cat = "UNCATEGORIZED"
		}
		if _, ok := categoryTotals[cat]; !ok {
			categoryTotals[cat] = &domain.CategorySummary{Category: cat}
		}
		categoryTotals[cat].Total += txn.Amount
		categoryTotals[cat].Count++
	}

	// Convert map to slice
	categories := make([]domain.CategorySummary, 0, len(categoryTotals))
	for _, cs := range categoryTotals {
		categories = append(categories, *cs)
	}

	summary := &domain.TransactionSummary{
		Period:           period,
		TotalIn:          totalIn,
		TotalOut:         totalOut,
		TransactionCount: len(txns),
		ByCategory:       categories,
	}

	logs := []TransformationLog{
		{
			Field:         "transactions",
			TransformType: "AGGREGATE",
			OriginalType:  "[]transaction",
			ResultType:    "summary",
		},
	}

	return &TransformResult{
		Data:                   summary,
		TransformationsApplied: logs,
	}, nil
}

// RedactString replaces a sensitive string with a placeholder.
func RedactString(s string) string {
	if s == "" {
		return ""
	}
	return RedactedPlaceholder
}

// MaskAccountNumber shows only last 4 digits.
func MaskAccountNumber(accountNumber string) string {
	if len(accountNumber) <= 4 {
		return "****"
	}
	return fmt.Sprintf("****%s", accountNumber[len(accountNumber)-4:])
}

// MaskSortCode shows only last 2 digits.
func MaskSortCode(sortCode string) string {
	if len(sortCode) <= 2 {
		return "**-**-**"
	}
	return fmt.Sprintf("**-**-%s", sortCode[len(sortCode)-2:])
}
