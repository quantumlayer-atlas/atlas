package truelayer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClient_GetBalance(t *testing.T) {
	// Create mock TrueLayer API server
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify Authorization header
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		switch {
		case strings.HasSuffix(r.URL.Path, "/accounts"):
			// Return mock accounts
			resp := AccountsResponse{
				Results: []Account{
					{
						AccountID:   "acc_123",
						AccountType: "TRANSACTION",
						DisplayName: "Current Account",
						Currency:    "GBP",
					},
				},
				Status: "Succeeded",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)

		case strings.Contains(r.URL.Path, "/balance"):
			// Return mock balance
			resp := BalanceResponse{
				Results: []BalanceResult{
					{
						Currency:        "GBP",
						Current:         1234.56,
						Available:       1200.00,
						UpdateTimestamp: "2025-02-15T10:30:00Z",
					},
				},
				Status: "Succeeded",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer apiServer.Close()

	// Setup OAuth handler with mock servers
	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	// Pre-populate valid tokens
	_ = tokenStore.Save("cust_balance_test", &Tokens{
		AccessToken:  "test_access_token",
		RefreshToken: "test_refresh_token",
		ExpiresAt:    time.Now().Add(1 * time.Hour),
	})

	config := Config{
		ClientID: "test-client-id",
		APIURL:   apiServer.URL,
	}

	oauth := NewOAuthHandler(config, stateStore, tokenStore, nil)
	client := NewClient(oauth, nil)

	// Test GetBalance
	ctx := context.Background()
	balance, err := client.GetBalance(ctx, "cust_balance_test")
	if err != nil {
		t.Fatalf("GetBalance failed: %v", err)
	}

	if balance.AccountID != "acc_123" {
		t.Errorf("unexpected account ID: %s", balance.AccountID)
	}
	if balance.Current != 1234.56 {
		t.Errorf("unexpected current balance: %f", balance.Current)
	}
	if balance.Available != 1200.00 {
		t.Errorf("unexpected available balance: %f", balance.Available)
	}
	if balance.Currency != "GBP" {
		t.Errorf("unexpected currency: %s", balance.Currency)
	}
}

func TestClient_GetTransactions(t *testing.T) {
	// Create mock TrueLayer API server
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		switch {
		case strings.HasSuffix(r.URL.Path, "/accounts"):
			resp := AccountsResponse{
				Results: []Account{
					{
						AccountID:   "acc_txn_123",
						AccountType: "TRANSACTION",
						DisplayName: "Current Account",
						Currency:    "GBP",
					},
				},
				Status: "Succeeded",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)

		case strings.Contains(r.URL.Path, "/transactions"):
			// Verify date range parameters
			from := r.URL.Query().Get("from")
			to := r.URL.Query().Get("to")
			if from == "" || to == "" {
				t.Error("missing date range parameters")
			}

			resp := TransactionsResponse{
				Results: []TransactionResult{
					{
						TransactionID:       "txn_001",
						Timestamp:           "2025-02-14T12:30:00Z",
						Description:         "COSTA COFFEE",
						TransactionType:     "DEBIT",
						TransactionCategory: "EATING_OUT",
						Amount:              -4.50,
						Currency:            "GBP",
						MerchantName:        "Costa Coffee",
					},
					{
						TransactionID:       "txn_002",
						Timestamp:           "2025-02-15T09:00:00Z",
						Description:         "SALARY",
						TransactionType:     "CREDIT",
						TransactionCategory: "INCOME",
						Amount:              2500.00,
						Currency:            "GBP",
					},
				},
				Status: "Succeeded",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer apiServer.Close()

	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	_ = tokenStore.Save("cust_txn_test", &Tokens{
		AccessToken: "test_access_token",
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	})

	config := Config{
		ClientID: "test-client-id",
		APIURL:   apiServer.URL,
	}

	oauth := NewOAuthHandler(config, stateStore, tokenStore, nil)
	client := NewClient(oauth, nil)

	ctx := context.Background()
	transactions, err := client.GetTransactions(ctx, "cust_txn_test", 7)
	if err != nil {
		t.Fatalf("GetTransactions failed: %v", err)
	}

	if len(transactions) != 2 {
		t.Fatalf("expected 2 transactions, got %d", len(transactions))
	}

	if transactions[0].TransactionID != "txn_001" {
		t.Errorf("unexpected transaction ID: %s", transactions[0].TransactionID)
	}
	if transactions[0].Amount != -4.50 {
		t.Errorf("unexpected amount: %f", transactions[0].Amount)
	}
	if transactions[0].MerchantName != "Costa Coffee" {
		t.Errorf("unexpected merchant: %s", transactions[0].MerchantName)
	}
}

func TestClient_GetBalance_NotConnected(t *testing.T) {
	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	config := Config{
		ClientID: "test-client-id",
	}

	oauth := NewOAuthHandler(config, stateStore, tokenStore, nil)
	client := NewClient(oauth, nil)

	ctx := context.Background()
	_, err := client.GetBalance(ctx, "not_connected_customer")
	if err == nil {
		t.Error("expected error for non-connected customer")
	}
}

func TestClient_GetAccounts(t *testing.T) {
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		resp := AccountsResponse{
			Results: []Account{
				{
					AccountID:   "acc_1",
					AccountType: "TRANSACTION",
					DisplayName: "Current Account",
					Currency:    "GBP",
					Provider: Provider{
						DisplayName: "Mock Bank",
						ProviderID:  "mock-bank",
					},
				},
				{
					AccountID:   "acc_2",
					AccountType: "SAVINGS",
					DisplayName: "Savings Account",
					Currency:    "GBP",
					Provider: Provider{
						DisplayName: "Mock Bank",
						ProviderID:  "mock-bank",
					},
				},
			},
			Status: "Succeeded",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer apiServer.Close()

	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	_ = tokenStore.Save("cust_accounts_test", &Tokens{
		AccessToken: "test_token",
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	})

	config := Config{
		ClientID: "test-client-id",
		APIURL:   apiServer.URL,
	}

	oauth := NewOAuthHandler(config, stateStore, tokenStore, nil)
	client := NewClient(oauth, nil)

	ctx := context.Background()
	accounts, err := client.GetAccounts(ctx, "cust_accounts_test")
	if err != nil {
		t.Fatalf("GetAccounts failed: %v", err)
	}

	if len(accounts) != 2 {
		t.Fatalf("expected 2 accounts, got %d", len(accounts))
	}

	if accounts[0].AccountID != "acc_1" {
		t.Errorf("unexpected account ID: %s", accounts[0].AccountID)
	}
	if accounts[0].Provider.DisplayName != "Mock Bank" {
		t.Errorf("unexpected provider: %s", accounts[0].Provider.DisplayName)
	}
}

func TestClient_IsConnected(t *testing.T) {
	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	_ = tokenStore.Save("connected_customer", &Tokens{
		AccessToken: "test_token",
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	})

	config := Config{
		ClientID: "test-client-id",
	}

	oauth := NewOAuthHandler(config, stateStore, tokenStore, nil)
	client := NewClient(oauth, nil)

	ctx := context.Background()

	// Test connected customer
	connected, err := client.IsConnected(ctx, "connected_customer")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !connected {
		t.Error("expected customer to be connected")
	}

	// Test not connected customer
	connected, err = client.IsConnected(ctx, "not_connected_customer")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if connected {
		t.Error("expected customer to not be connected")
	}
}

func TestClient_UnauthorizedResponse(t *testing.T) {
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error": "invalid_token"}`))
	}))
	defer apiServer.Close()

	stateStore := NewInMemoryStateStore()
	tokenStore := NewInMemoryTokenStore()

	_ = tokenStore.Save("cust_unauth", &Tokens{
		AccessToken: "invalid_token",
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	})

	config := Config{
		ClientID: "test-client-id",
		APIURL:   apiServer.URL,
	}

	oauth := NewOAuthHandler(config, stateStore, tokenStore, nil)
	client := NewClient(oauth, nil)

	ctx := context.Background()
	_, err := client.GetAccounts(ctx, "cust_unauth")
	if err == nil {
		t.Error("expected error for unauthorized response")
	}
	if !strings.Contains(err.Error(), "unauthorized") {
		t.Errorf("expected unauthorized error, got: %v", err)
	}
}
