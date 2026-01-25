package bank

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/truelayer"
)

func setupMockTrueLayerServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		switch {
		case strings.HasSuffix(r.URL.Path, "/accounts"):
			resp := truelayer.AccountsResponse{
				Results: []truelayer.Account{
					{
						AccountID:   "acc_adapter_123",
						AccountType: "TRANSACTION",
						DisplayName: "Test Account",
						Currency:    "GBP",
					},
				},
				Status: "Succeeded",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)

		case strings.Contains(r.URL.Path, "/balance"):
			resp := truelayer.BalanceResponse{
				Results: []truelayer.BalanceResult{
					{
						Currency:        "GBP",
						Current:         5000.00,
						Available:       4800.00,
						UpdateTimestamp: "2025-02-15T12:00:00Z",
					},
				},
				Status: "Succeeded",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)

		case strings.Contains(r.URL.Path, "/transactions"):
			resp := truelayer.TransactionsResponse{
				Results: []truelayer.TransactionResult{
					{
						TransactionID:       "txn_adapter_001",
						Timestamp:           "2025-02-15T10:00:00Z",
						Description:         "TESCO STORES",
						TransactionType:     "DEBIT",
						TransactionCategory: "GROCERIES",
						Amount:              -45.67,
						Currency:            "GBP",
						MerchantName:        "Tesco",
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
}

func TestTrueLayerAdapter_GetBalance(t *testing.T) {
	server := setupMockTrueLayerServer(t)
	defer server.Close()

	stateStore := truelayer.NewInMemoryStateStore()
	tokenStore := truelayer.NewInMemoryTokenStore()

	_ = tokenStore.Save("cust_adapter_test", &truelayer.Tokens{
		AccessToken: "test_token",
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	})

	config := truelayer.Config{
		ClientID: "test-client-id",
		APIURL:   server.URL,
	}

	oauth := truelayer.NewOAuthHandler(config, stateStore, tokenStore, nil)
	client := truelayer.NewClient(oauth, nil)
	adapter := NewTrueLayerAdapter(client, nil)

	ctx := context.Background()
	balance, err := adapter.GetBalance(ctx, "cust_adapter_test")
	if err != nil {
		t.Fatalf("GetBalance failed: %v", err)
	}

	if balance.AccountID != "acc_adapter_123" {
		t.Errorf("unexpected account ID: %s", balance.AccountID)
	}
	if balance.Current != 5000.00 {
		t.Errorf("unexpected balance: %f", balance.Current)
	}
	if balance.Currency != "GBP" {
		t.Errorf("unexpected currency: %s", balance.Currency)
	}
}

func TestTrueLayerAdapter_GetTransactions(t *testing.T) {
	server := setupMockTrueLayerServer(t)
	defer server.Close()

	stateStore := truelayer.NewInMemoryStateStore()
	tokenStore := truelayer.NewInMemoryTokenStore()

	_ = tokenStore.Save("cust_txn_adapter", &truelayer.Tokens{
		AccessToken: "test_token",
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	})

	config := truelayer.Config{
		ClientID: "test-client-id",
		APIURL:   server.URL,
	}

	oauth := truelayer.NewOAuthHandler(config, stateStore, tokenStore, nil)
	client := truelayer.NewClient(oauth, nil)
	adapter := NewTrueLayerAdapter(client, nil)

	ctx := context.Background()
	transactions, err := adapter.GetTransactions(ctx, "cust_txn_adapter", 7)
	if err != nil {
		t.Fatalf("GetTransactions failed: %v", err)
	}

	if len(transactions) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(transactions))
	}

	if transactions[0].TransactionID != "txn_adapter_001" {
		t.Errorf("unexpected transaction ID: %s", transactions[0].TransactionID)
	}
	if transactions[0].Amount != -45.67 {
		t.Errorf("unexpected amount: %f", transactions[0].Amount)
	}
}

func TestTrueLayerAdapter_IsConnected(t *testing.T) {
	server := setupMockTrueLayerServer(t)
	defer server.Close()

	stateStore := truelayer.NewInMemoryStateStore()
	tokenStore := truelayer.NewInMemoryTokenStore()

	_ = tokenStore.Save("connected_adapter_cust", &truelayer.Tokens{
		AccessToken: "test_token",
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	})

	config := truelayer.Config{
		ClientID: "test-client-id",
		APIURL:   server.URL,
	}

	oauth := truelayer.NewOAuthHandler(config, stateStore, tokenStore, nil)
	client := truelayer.NewClient(oauth, nil)
	adapter := NewTrueLayerAdapter(client, nil)

	ctx := context.Background()

	// Test connected customer
	connected, err := adapter.IsConnected(ctx, "connected_adapter_cust")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !connected {
		t.Error("expected customer to be connected")
	}

	// Test not connected customer
	connected, err = adapter.IsConnected(ctx, "not_connected_cust")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if connected {
		t.Error("expected customer to not be connected")
	}
}

func TestTrueLayerAdapter_GetBalance_NotConnected(t *testing.T) {
	server := setupMockTrueLayerServer(t)
	defer server.Close()

	stateStore := truelayer.NewInMemoryStateStore()
	tokenStore := truelayer.NewInMemoryTokenStore()
	// Don't save any tokens

	config := truelayer.Config{
		ClientID: "test-client-id",
		APIURL:   server.URL,
	}

	oauth := truelayer.NewOAuthHandler(config, stateStore, tokenStore, nil)
	client := truelayer.NewClient(oauth, nil)
	adapter := NewTrueLayerAdapter(client, nil)

	ctx := context.Background()
	_, err := adapter.GetBalance(ctx, "not_connected_customer")
	if err == nil {
		t.Error("expected error for not connected customer")
	}
	if err != ErrNotConnected {
		t.Errorf("expected ErrNotConnected, got: %v", err)
	}
}

func TestTrueLayerAdapter_ImplementsInterface(t *testing.T) {
	// Compile-time check that TrueLayerAdapter implements Adapter
	var _ Adapter = (*TrueLayerAdapter)(nil)
}
