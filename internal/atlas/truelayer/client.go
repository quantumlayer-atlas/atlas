package truelayer

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
)

// Client provides access to TrueLayer APIs.
// STUB: In production, this would make real HTTP calls.
type Client struct {
	config     Config
	tokenStore TokenStore
	logger     *slog.Logger
}

// NewClient creates a new TrueLayer API client.
func NewClient(config Config, tokenStore TokenStore, logger *slog.Logger) *Client {
	if logger == nil {
		logger = slog.Default()
	}
	return &Client{
		config:     config,
		tokenStore: tokenStore,
		logger:     logger,
	}
}

// GetBalance retrieves account balance from TrueLayer.
// STUB: Returns mock data. In production, calls TrueLayer API.
func (c *Client) GetBalance(ctx context.Context, customerRef string) (*domain.Balance, error) {
	tokens, err := c.tokenStore.Get(customerRef)
	if err != nil {
		return nil, fmt.Errorf("customer not connected: %w", err)
	}

	if tokens.IsExpired() {
		// STUB: In production, would refresh token
		return nil, fmt.Errorf("token expired")
	}

	c.logger.Info("TrueLayer GetBalance (STUB)",
		"customer_ref", customerRef,
	)

	// STUB: Return mock balance
	// In production, would call: GET /data/v1/accounts/{account_id}/balance
	return &domain.Balance{
		AccountID: "tl_acc_12345",
		Current:   1234.56,
		Available: 1200.00,
		Currency:  "GBP",
		UpdatedAt: "2025-02-15T10:30:00Z",
	}, nil
}

// GetTransactions retrieves transactions from TrueLayer.
// STUB: Returns empty slice. In production, calls TrueLayer API.
func (c *Client) GetTransactions(ctx context.Context, customerRef string, days int) ([]domain.Transaction, error) {
	tokens, err := c.tokenStore.Get(customerRef)
	if err != nil {
		return nil, fmt.Errorf("customer not connected: %w", err)
	}

	if tokens.IsExpired() {
		return nil, fmt.Errorf("token expired")
	}

	c.logger.Info("TrueLayer GetTransactions (STUB)",
		"customer_ref", customerRef,
		"days", days,
	)

	// STUB: Return empty slice
	// In production, would call: GET /data/v1/accounts/{account_id}/transactions
	return []domain.Transaction{}, nil
}

// InitiatePayment initiates a payment via TrueLayer.
// STUB: Returns mock result. In production, calls TrueLayer Payments API.
func (c *Client) InitiatePayment(ctx context.Context, customerRef string, payment *domain.PaymentRequest) (*domain.PaymentResult, error) {
	tokens, err := c.tokenStore.Get(customerRef)
	if err != nil {
		return nil, fmt.Errorf("customer not connected: %w", err)
	}

	if tokens.IsExpired() {
		return nil, fmt.Errorf("token expired")
	}

	c.logger.Info("TrueLayer InitiatePayment (STUB)",
		"customer_ref", customerRef,
		"amount", payment.Amount,
		"payee", payment.PayeeName,
	)

	// STUB: Return mock result
	// In production, would call: POST /single-immediate-payments
	return &domain.PaymentResult{
		PaymentID: "tl_pay_stub_12345",
		Status:    "INITIATED",
		Amount:    payment.Amount,
		Currency:  payment.Currency,
		PayeeName: payment.PayeeName,
		CreatedAt: "2025-02-15T10:30:00Z",
	}, nil
}

// RefreshToken refreshes an expired access token.
// STUB: In production, would call TrueLayer token endpoint.
func (c *Client) RefreshToken(ctx context.Context, customerRef string) error {
	c.logger.Info("TrueLayer RefreshToken (STUB)",
		"customer_ref", customerRef,
	)

	// STUB: Not implemented
	return fmt.Errorf("token refresh not implemented (STUB)")
}
