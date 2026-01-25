package truelayer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/domain"
)

// Client provides access to TrueLayer Data APIs.
type Client struct {
	oauth      *OAuthHandler
	httpClient *http.Client
	logger     *slog.Logger
}

// NewClient creates a new TrueLayer API client.
func NewClient(oauth *OAuthHandler, logger *slog.Logger) *Client {
	if logger == nil {
		logger = slog.Default()
	}
	return &Client{
		oauth:      oauth,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     logger,
	}
}

// TrueLayer API response structures

// AccountsResponse is the TrueLayer accounts endpoint response.
type AccountsResponse struct {
	Results []Account `json:"results"`
	Status  string    `json:"status"`
}

// Account represents a TrueLayer account.
type Account struct {
	AccountID   string   `json:"account_id"`
	AccountType string   `json:"account_type"`
	DisplayName string   `json:"display_name"`
	Currency    string   `json:"currency"`
	Provider    Provider `json:"provider"`
}

// Provider represents the bank provider info.
type Provider struct {
	DisplayName string `json:"display_name"`
	ProviderID  string `json:"provider_id"`
	LogoURI     string `json:"logo_uri"`
}

// BalanceResponse is the TrueLayer balance endpoint response.
type BalanceResponse struct {
	Results []BalanceResult `json:"results"`
	Status  string          `json:"status"`
}

// BalanceResult represents a balance from TrueLayer.
type BalanceResult struct {
	Currency        string  `json:"currency"`
	Available       float64 `json:"available"`
	Current         float64 `json:"current"`
	Overdraft       float64 `json:"overdraft,omitempty"`
	UpdateTimestamp string  `json:"update_timestamp"`
}

// TransactionsResponse is the TrueLayer transactions endpoint response.
type TransactionsResponse struct {
	Results []TransactionResult `json:"results"`
	Status  string              `json:"status"`
}

// TransactionResult represents a transaction from TrueLayer.
type TransactionResult struct {
	TransactionID             string          `json:"transaction_id"`
	Timestamp                 string          `json:"timestamp"`
	Description               string          `json:"description"`
	TransactionType           string          `json:"transaction_type"`
	TransactionCategory       string          `json:"transaction_category"`
	TransactionClassification []string        `json:"transaction_classification,omitempty"`
	Amount                    float64         `json:"amount"`
	Currency                  string          `json:"currency"`
	MerchantName              string          `json:"merchant_name,omitempty"`
	RunningBalance            *RunningBalance `json:"running_balance,omitempty"`
}

// RunningBalance represents the account balance after a transaction.
type RunningBalance struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// GetAccounts retrieves all accounts for a customer.
func (c *Client) GetAccounts(ctx context.Context, customerRef string) ([]Account, error) {
	accessToken, err := c.oauth.GetValidToken(ctx, customerRef)
	if err != nil {
		return nil, fmt.Errorf("failed to get valid token: %w", err)
	}

	apiURL := c.oauth.GetAPIBaseURL() + "/data/v1/accounts"

	resp, err := c.doRequest(ctx, accessToken, http.MethodGet, apiURL)
	if err != nil {
		return nil, err
	}

	var accountsResp AccountsResponse
	if err := json.Unmarshal(resp, &accountsResp); err != nil {
		return nil, fmt.Errorf("failed to parse accounts response: %w", err)
	}

	c.logger.Info("fetched accounts from TrueLayer",
		"customer_ref", customerRef,
		"account_count", len(accountsResp.Results),
	)

	return accountsResp.Results, nil
}

// GetBalance retrieves account balance from TrueLayer.
func (c *Client) GetBalance(ctx context.Context, customerRef string) (*domain.Balance, error) {
	// First, get the accounts
	accounts, err := c.GetAccounts(ctx, customerRef)
	if err != nil {
		return nil, fmt.Errorf("failed to get accounts: %w", err)
	}

	if len(accounts) == 0 {
		return nil, fmt.Errorf("no accounts found for customer")
	}

	// Use the first account (in production, might want to let user select)
	account := accounts[0]

	accessToken, err := c.oauth.GetValidToken(ctx, customerRef)
	if err != nil {
		return nil, fmt.Errorf("failed to get valid token: %w", err)
	}

	apiURL := fmt.Sprintf("%s/data/v1/accounts/%s/balance", c.oauth.GetAPIBaseURL(), account.AccountID)

	resp, err := c.doRequest(ctx, accessToken, http.MethodGet, apiURL)
	if err != nil {
		return nil, err
	}

	var balanceResp BalanceResponse
	if err := json.Unmarshal(resp, &balanceResp); err != nil {
		return nil, fmt.Errorf("failed to parse balance response: %w", err)
	}

	if len(balanceResp.Results) == 0 {
		return nil, fmt.Errorf("no balance data returned")
	}

	bal := balanceResp.Results[0]

	c.logger.Info("fetched balance from TrueLayer",
		"customer_ref", customerRef,
		"account_id", account.AccountID,
	)

	return &domain.Balance{
		AccountID: account.AccountID,
		Current:   bal.Current,
		Available: bal.Available,
		Currency:  bal.Currency,
		UpdatedAt: bal.UpdateTimestamp,
	}, nil
}

// GetTransactions retrieves transactions from TrueLayer.
func (c *Client) GetTransactions(ctx context.Context, customerRef string, days int) ([]domain.Transaction, error) {
	// First, get the accounts
	accounts, err := c.GetAccounts(ctx, customerRef)
	if err != nil {
		return nil, fmt.Errorf("failed to get accounts: %w", err)
	}

	if len(accounts) == 0 {
		return nil, fmt.Errorf("no accounts found for customer")
	}

	// Use the first account
	account := accounts[0]

	accessToken, err := c.oauth.GetValidToken(ctx, customerRef)
	if err != nil {
		return nil, fmt.Errorf("failed to get valid token: %w", err)
	}

	// Calculate date range
	to := time.Now()
	from := to.AddDate(0, 0, -days)

	apiURL := fmt.Sprintf("%s/data/v1/accounts/%s/transactions?from=%s&to=%s",
		c.oauth.GetAPIBaseURL(),
		account.AccountID,
		from.Format("2006-01-02"),
		to.Format("2006-01-02"),
	)

	resp, err := c.doRequest(ctx, accessToken, http.MethodGet, apiURL)
	if err != nil {
		return nil, err
	}

	var txnResp TransactionsResponse
	if err := json.Unmarshal(resp, &txnResp); err != nil {
		return nil, fmt.Errorf("failed to parse transactions response: %w", err)
	}

	// Convert to domain transactions
	transactions := make([]domain.Transaction, len(txnResp.Results))
	for i, txn := range txnResp.Results {
		category := txn.TransactionCategory
		if len(txn.TransactionClassification) > 0 {
			category = txn.TransactionClassification[0]
		}

		transactions[i] = domain.Transaction{
			TransactionID:   txn.TransactionID,
			AccountID:       account.AccountID,
			Timestamp:       txn.Timestamp,
			Amount:          txn.Amount,
			Currency:        txn.Currency,
			TransactionType: txn.TransactionType,
			MerchantName:    txn.MerchantName,
			Description:     txn.Description,
			Category:        category,
		}
	}

	c.logger.Info("fetched transactions from TrueLayer",
		"customer_ref", customerRef,
		"account_id", account.AccountID,
		"transaction_count", len(transactions),
		"days", days,
	)

	return transactions, nil
}

// InitiatePayment initiates a payment via TrueLayer Payments API.
// Note: This requires additional setup with TrueLayer Payments and is more complex.
// For the PoC, we'll return a stub that indicates payment initiation is not yet implemented.
func (c *Client) InitiatePayment(ctx context.Context, customerRef string, payment *domain.PaymentRequest) (*domain.PaymentResult, error) {
	// TrueLayer Payments API requires separate credentials and setup
	// For the sandbox PoC, we indicate this is not available
	c.logger.Warn("payment initiation via TrueLayer not yet implemented",
		"customer_ref", customerRef,
		"amount", payment.Amount,
	)

	return nil, fmt.Errorf("payment initiation via TrueLayer requires additional setup and is not available in this PoC")
}

// doRequest performs an authenticated HTTP request to TrueLayer.
func (c *Client) doRequest(ctx context.Context, accessToken, method, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Handle specific status codes
	switch resp.StatusCode {
	case http.StatusOK:
		return body, nil
	case http.StatusUnauthorized:
		return nil, fmt.Errorf("unauthorized - token may be invalid or expired")
	case http.StatusForbidden:
		return nil, fmt.Errorf("forbidden - insufficient permissions")
	case http.StatusNotFound:
		return nil, fmt.Errorf("resource not found")
	default:
		c.logger.Error("TrueLayer API error",
			"status", resp.StatusCode,
			"url", url,
			"body", string(body),
		)
		return nil, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}
}

// IsConnected checks if a customer has a valid TrueLayer connection.
func (c *Client) IsConnected(ctx context.Context, customerRef string) (bool, error) {
	_, err := c.oauth.GetValidToken(ctx, customerRef)
	if err != nil {
		return false, nil
	}
	return true, nil
}
