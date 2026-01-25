package bank

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
	"github.com/quantumlayer/atlas/internal/atlas/truelayer"
)

// TrueLayerAdapter implements the Adapter interface using TrueLayer APIs.
type TrueLayerAdapter struct {
	client *truelayer.Client
	logger *slog.Logger
}

// Ensure TrueLayerAdapter implements Adapter interface.
var _ Adapter = (*TrueLayerAdapter)(nil)

// NewTrueLayerAdapter creates a new TrueLayer banking adapter.
func NewTrueLayerAdapter(client *truelayer.Client, logger *slog.Logger) *TrueLayerAdapter {
	if logger == nil {
		logger = slog.Default()
	}
	return &TrueLayerAdapter{
		client: client,
		logger: logger,
	}
}

// GetBalance retrieves the current balance for a customer via TrueLayer.
func (a *TrueLayerAdapter) GetBalance(ctx context.Context, customerRef string) (*domain.Balance, error) {
	balance, err := a.client.GetBalance(ctx, customerRef)
	if err != nil {
		a.logger.Error("failed to get balance from TrueLayer",
			"customer_ref", customerRef,
			"error", err,
		)
		// Map errors to adapter errors
		if isNotConnectedError(err) {
			return nil, ErrNotConnected
		}
		if isTokenExpiredError(err) {
			return nil, ErrTokenExpired
		}
		return nil, fmt.Errorf("TrueLayer balance request failed: %w", err)
	}

	a.logger.Info("retrieved balance from TrueLayer",
		"customer_ref", customerRef,
		"account_id", balance.AccountID,
	)

	return balance, nil
}

// GetTransactions retrieves transaction history for a customer via TrueLayer.
func (a *TrueLayerAdapter) GetTransactions(ctx context.Context, customerRef string, days int) ([]domain.Transaction, error) {
	transactions, err := a.client.GetTransactions(ctx, customerRef, days)
	if err != nil {
		a.logger.Error("failed to get transactions from TrueLayer",
			"customer_ref", customerRef,
			"days", days,
			"error", err,
		)
		if isNotConnectedError(err) {
			return nil, ErrNotConnected
		}
		if isTokenExpiredError(err) {
			return nil, ErrTokenExpired
		}
		return nil, fmt.Errorf("TrueLayer transactions request failed: %w", err)
	}

	a.logger.Info("retrieved transactions from TrueLayer",
		"customer_ref", customerRef,
		"count", len(transactions),
		"days", days,
	)

	return transactions, nil
}

// InitiatePayment initiates a payment for a customer via TrueLayer.
// Note: TrueLayer Payments API requires separate setup and credentials.
func (a *TrueLayerAdapter) InitiatePayment(ctx context.Context, customerRef string, payment *domain.PaymentRequest) (*domain.PaymentResult, error) {
	result, err := a.client.InitiatePayment(ctx, customerRef, payment)
	if err != nil {
		a.logger.Error("failed to initiate payment via TrueLayer",
			"customer_ref", customerRef,
			"amount", payment.Amount,
			"error", err,
		)
		if isNotConnectedError(err) {
			return nil, ErrNotConnected
		}
		if isTokenExpiredError(err) {
			return nil, ErrTokenExpired
		}
		return nil, ErrPaymentFailed
	}

	return result, nil
}

// IsConnected checks if a customer has a valid TrueLayer connection.
func (a *TrueLayerAdapter) IsConnected(ctx context.Context, customerRef string) (bool, error) {
	connected, err := a.client.IsConnected(ctx, customerRef)
	if err != nil {
		a.logger.Debug("error checking TrueLayer connection",
			"customer_ref", customerRef,
			"error", err,
		)
		return false, nil
	}
	return connected, nil
}

// Helper functions to identify error types

func isNotConnectedError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "customer not connected") ||
		contains(errStr, "no tokens found") ||
		contains(errStr, "not connected")
}

func isTokenExpiredError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "token expired") ||
		contains(errStr, "token refresh failed") ||
		contains(errStr, "unauthorized")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
