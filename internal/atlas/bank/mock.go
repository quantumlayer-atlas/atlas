package bank

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"sync"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
	"github.com/quantumlayer/atlas/internal/atlas/util"
)

// MockAdapter is a mock implementation of the banking adapter for testing.
// It returns realistic-looking fake data without making real API calls.
type MockAdapter struct {
	mu          sync.RWMutex
	connected   map[string]bool
	balances    map[string]*domain.Balance
	logger      *slog.Logger
}

// NewMockAdapter creates a new mock banking adapter.
func NewMockAdapter(logger *slog.Logger) *MockAdapter {
	if logger == nil {
		logger = slog.Default()
	}

	m := &MockAdapter{
		connected: make(map[string]bool),
		balances:  make(map[string]*domain.Balance),
		logger:    logger,
	}

	// Pre-populate demo customer
	m.connected["cust_demo_001"] = true
	m.balances["cust_demo_001"] = &domain.Balance{
		AccountID: "acc_mock_12345678",
		Current:   1234.56,
		Available: 1200.00,
		Currency:  "GBP",
		UpdatedAt: util.NowISO(),
	}

	return m
}

// Connect marks a customer as connected (for testing).
func (m *MockAdapter) Connect(customerRef string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.connected[customerRef] = true
	m.balances[customerRef] = &domain.Balance{
		AccountID: fmt.Sprintf("acc_mock_%s", customerRef),
		Current:   float64(1000 + rand.Intn(9000)),
		Available: float64(900 + rand.Intn(8000)),
		Currency:  "GBP",
		UpdatedAt: util.NowISO(),
	}
}

// Disconnect marks a customer as disconnected (for testing).
func (m *MockAdapter) Disconnect(customerRef string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.connected, customerRef)
	delete(m.balances, customerRef)
}

// IsConnected checks if a customer has a valid bank connection.
func (m *MockAdapter) IsConnected(ctx context.Context, customerRef string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.connected[customerRef], nil
}

// GetBalance retrieves the mock balance for a customer.
func (m *MockAdapter) GetBalance(ctx context.Context, customerRef string) (*domain.Balance, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if !m.connected[customerRef] {
		return nil, ErrNotConnected
	}

	balance, ok := m.balances[customerRef]
	if !ok {
		return nil, ErrAccountNotFound
	}

	m.logger.Info("mock: returning balance",
		"customer_ref", customerRef,
		"balance", balance.Current,
	)

	// Return a copy with updated timestamp
	return &domain.Balance{
		AccountID: balance.AccountID,
		Current:   balance.Current,
		Available: balance.Available,
		Currency:  balance.Currency,
		UpdatedAt: util.NowISO(),
	}, nil
}

// GetTransactions retrieves mock transactions for a customer.
func (m *MockAdapter) GetTransactions(ctx context.Context, customerRef string, days int) ([]domain.Transaction, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if !m.connected[customerRef] {
		return nil, ErrNotConnected
	}

	m.logger.Info("mock: generating transactions",
		"customer_ref", customerRef,
		"days", days,
	)

	// Generate mock transactions
	return generateMockTransactions(days), nil
}

// InitiatePayment initiates a mock payment.
func (m *MockAdapter) InitiatePayment(ctx context.Context, customerRef string, payment *domain.PaymentRequest) (*domain.PaymentResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.connected[customerRef] {
		return nil, ErrNotConnected
	}

	m.logger.Info("mock: initiating payment",
		"customer_ref", customerRef,
		"amount", payment.Amount,
		"payee", payment.PayeeName,
	)

	// Deduct from balance
	if balance, ok := m.balances[customerRef]; ok {
		balance.Current -= payment.Amount
		balance.Available -= payment.Amount
	}

	return &domain.PaymentResult{
		PaymentID: fmt.Sprintf("pay_mock_%d", time.Now().UnixNano()),
		Status:    "INITIATED",
		Amount:    payment.Amount,
		Currency:  payment.Currency,
		PayeeName: payment.PayeeName,
		CreatedAt: util.NowISO(),
	}, nil
}

// generateMockTransactions creates realistic-looking mock transactions.
func generateMockTransactions(days int) []domain.Transaction {
	merchants := []struct {
		name     string
		category string
		minAmt   float64
		maxAmt   float64
	}{
		{"COSTA COFFEE LONDON", "EATING_OUT", 3.0, 8.0},
		{"TESCO STORES", "GROCERIES", 20.0, 80.0},
		{"AMAZON UK", "SHOPPING", 10.0, 100.0},
		{"TFL TRAVEL", "TRANSPORT", 5.0, 15.0},
		{"NETFLIX", "ENTERTAINMENT", 10.99, 15.99},
		{"UBER *TRIP", "TRANSPORT", 8.0, 30.0},
		{"PRET A MANGER", "EATING_OUT", 5.0, 12.0},
		{"SAINSBURYS", "GROCERIES", 15.0, 60.0},
	}

	transactions := make([]domain.Transaction, 0)
	now := time.Now()

	// Generate 2-4 transactions per day
	for d := 0; d < days; d++ {
		txnDate := now.AddDate(0, 0, -d)
		numTxns := 2 + rand.Intn(3)

		for i := 0; i < numTxns; i++ {
			merchant := merchants[rand.Intn(len(merchants))]
			amount := -(merchant.minAmt + rand.Float64()*(merchant.maxAmt-merchant.minAmt))
			amount = float64(int(amount*100)) / 100 // Round to 2 decimal places

			txnTime := txnDate.Add(time.Duration(9+rand.Intn(12)) * time.Hour)
			txnTime = txnTime.Add(time.Duration(rand.Intn(60)) * time.Minute)

			transactions = append(transactions, domain.Transaction{
				TransactionID:   fmt.Sprintf("txn_mock_%d_%d", d, i),
				AccountID:       "acc_mock_12345678",
				Timestamp:       txnTime.Format(time.RFC3339),
				Amount:          amount,
				Currency:        "GBP",
				TransactionType: "DEBIT",
				MerchantName:    merchant.name,
				Description:     fmt.Sprintf("POS %s", merchant.name),
				Category:        merchant.category,
				Reference:       fmt.Sprintf("REF%d%d", d, i),
			})
		}

		// Occasionally add income
		if d%7 == 0 && d > 0 {
			transactions = append(transactions, domain.Transaction{
				TransactionID:   fmt.Sprintf("txn_mock_%d_income", d),
				AccountID:       "acc_mock_12345678",
				Timestamp:       txnDate.Add(9 * time.Hour).Format(time.RFC3339),
				Amount:          float64(500 + rand.Intn(2000)),
				Currency:        "GBP",
				TransactionType: "CREDIT",
				Description:     "SALARY PAYMENT",
				Category:        "INCOME",
			})
		}
	}

	return transactions
}
