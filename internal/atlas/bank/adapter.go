// Package bank provides the banking adapter interface and implementations.
//
// The adapter abstracts the underlying banking API (TrueLayer, core banking, etc.)
// and provides a consistent interface for ATLAS to execute banking operations.
package bank

import (
	"context"
	"errors"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
)

// Common errors
var (
	ErrNotConnected    = errors.New("customer not connected to bank")
	ErrTokenExpired    = errors.New("access token expired")
	ErrPaymentFailed   = errors.New("payment initiation failed")
	ErrAccountNotFound = errors.New("account not found")
)

// Adapter is the interface for banking operations.
// Implementations may connect to TrueLayer, mock banks, or core banking systems.
type Adapter interface {
	// GetBalance retrieves the current balance for a customer.
	GetBalance(ctx context.Context, customerRef string) (*domain.Balance, error)

	// GetTransactions retrieves transaction history for a customer.
	GetTransactions(ctx context.Context, customerRef string, days int) ([]domain.Transaction, error)

	// InitiatePayment initiates a payment for a customer.
	InitiatePayment(ctx context.Context, customerRef string, payment *domain.PaymentRequest) (*domain.PaymentResult, error)

	// IsConnected checks if a customer has a valid bank connection.
	IsConnected(ctx context.Context, customerRef string) (bool, error)
}

// AdapterConfig contains configuration for the banking adapter.
type AdapterConfig struct {
	// MockMode enables mock responses (no real API calls)
	MockMode bool

	// TrueLayerClientID for TrueLayer integration
	TrueLayerClientID string

	// TrueLayerClientSecret for TrueLayer integration
	TrueLayerClientSecret string

	// TrueLayerEnvironment (sandbox or live)
	TrueLayerEnvironment string
}
