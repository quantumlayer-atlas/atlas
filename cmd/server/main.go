// ATLAS - Governance for Autonomous Systems
//
// This is the main entry point for the ATLAS server.
//
// IMPORTANT PRINCIPLES:
// 1. Agent input is UNTRUSTED - all input is validated
// 2. Policy decisions are DETERMINISTIC - no AI makes allow/deny decisions
// 3. AI is OPTIONAL and NON-AUTHORITATIVE - may assist in parsing only
// 4. Privacy-before-intelligence - VEIL transforms data before external access
// 5. Human-in-the-loop - HIGH risk actions require human approval
//
// See docs/00-overview.md for full documentation.
package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/api"
)

const (
	defaultPort = "8080"
)

func main() {
	// Setup structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	// Load configuration from environment
	cfg := loadConfig()

	// Log startup banner
	logger.Info("=================================================")
	logger.Info("  ATLAS - Governance for Autonomous Systems")
	logger.Info("  QuantumLayer")
	logger.Info("=================================================")
	logger.Info("starting server",
		"port", cfg.Port,
		"env", cfg.Environment,
		"use_truelayer", cfg.UseTrueLayer,
	)

	// Create server
	server := api.NewServer(api.ServerConfig{
		AgentAPIKey:           cfg.AgentAPIKey,
		TrueLayerClientID:     cfg.TrueLayerClientID,
		TrueLayerClientSecret: cfg.TrueLayerClientSecret,
		TrueLayerRedirectURI:  cfg.TrueLayerRedirectURI,
		TrueLayerEnvironment:  cfg.TrueLayerEnvironment,
		TrueLayerScopes:       cfg.TrueLayerScopes,
		TrueLayerAuthURL:      cfg.TrueLayerAuthURL,
		TrueLayerAPIURL:       cfg.TrueLayerAPIURL,
		UseTrueLayer:          cfg.UseTrueLayer,
		FrontendURL:           cfg.FrontendURL,
	}, logger)

	// Create router
	router := server.NewRouter()

	// Log available endpoints
	logger.Info("API endpoints available:")
	logger.Info("  POST /v1/agent/request           - Submit agent action request")
	logger.Info("  GET  /v1/human/requests          - List pending approvals")
	logger.Info("  GET  /v1/human/requests/{id}     - Get pending request details")
	logger.Info("  POST /v1/human/requests/{id}/decision - Submit approval/denial")
	logger.Info("  GET  /v1/audit/events            - Query audit events")
	logger.Info("  GET  /v1/audit/export            - Export audit log (json/csv)")
	logger.Info("  GET  /v1/truelayer/auth/start    - Start TrueLayer OAuth")
	logger.Info("  GET  /v1/truelayer/auth/callback - OAuth callback")
	logger.Info("  GET  /v1/truelayer/status        - Check connection status")
	logger.Info("")
	logger.Info("health endpoints:")
	logger.Info("  GET  /health                     - Basic health check")
	logger.Info("  GET  /ready                      - Readiness check")
	logger.Info("")

	// Log important notice about AI
	logger.Info("=================================================")
	logger.Info("  NOTE: Policy decisions are DETERMINISTIC")
	logger.Info("  AI is NOT used for allow/deny decisions")
	logger.Info("  See docs/01-pack-1-grand-vision.md")
	logger.Info("=================================================")

	// Start HTTP server
	addr := fmt.Sprintf(":%s", cfg.Port)
	httpServer := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logger.Info("server listening", "addr", addr)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}

// Config holds server configuration.
type Config struct {
	Port                  string
	Environment           string
	AgentAPIKey           string
	TrueLayerClientID     string
	TrueLayerClientSecret string
	TrueLayerRedirectURI  string
	TrueLayerEnvironment  string
	TrueLayerScopes       string
	TrueLayerAuthURL      string
	TrueLayerAPIURL       string
	UseTrueLayer          bool
	FrontendURL           string
}

// loadConfig loads configuration from environment variables.
// FAIL-FAST: If USE_TRUELAYER=true but credentials are missing, exits immediately.
func loadConfig() Config {
	logger := slog.Default()

	// Read USE_TRUELAYER flag (authoritative switch for bank provider)
	useTrueLayerEnv := getEnv("USE_TRUELAYER", "false")
	useTrueLayer := useTrueLayerEnv == "true"

	tlClientID := getEnv("TRUELAYER_CLIENT_ID", "")
	tlClientSecret := getEnv("TRUELAYER_CLIENT_SECRET", "")
	tlEnvironment := getEnv("TRUELAYER_ENV", "sandbox")

	// FAIL-FAST: If USE_TRUELAYER=true, credentials MUST be present
	if useTrueLayer {
		missing := []string{}
		if tlClientID == "" {
			missing = append(missing, "TRUELAYER_CLIENT_ID")
		}
		if tlClientSecret == "" {
			missing = append(missing, "TRUELAYER_CLIENT_SECRET")
		}
		if len(missing) > 0 {
			logger.Error("FATAL: USE_TRUELAYER=true but required credentials are missing",
				"missing_vars", missing,
			)
			logger.Error("Set the following environment variables or set USE_TRUELAYER=false")
			os.Exit(1)
		}
		logger.Info("=================================================")
		logger.Info("  Bank Provider: TrueLayer " + capitalizeFirst(tlEnvironment))
		logger.Info("  Mode: REAL Open Banking Data")
		logger.Info("  Client ID: " + tlClientID[:20] + "...")
		logger.Info("=================================================")
	} else {
		logger.Info("=================================================")
		logger.Info("  Bank Provider: Mock Adapter")
		logger.Info("  Mode: Simulated Data (no TrueLayer)")
		logger.Info("=================================================")
	}

	return Config{
		Port:                  getEnv("ATLAS_PORT", defaultPort),
		Environment:           getEnv("ATLAS_ENV", "development"),
		AgentAPIKey:           getEnv("DEMO_AGENT_API_KEY", "demo_key_12345"),
		TrueLayerClientID:     tlClientID,
		TrueLayerClientSecret: tlClientSecret,
		TrueLayerRedirectURI:  getEnv("TRUELAYER_REDIRECT_URI", "http://localhost:8080/v1/truelayer/auth/callback"),
		TrueLayerEnvironment:  tlEnvironment,
		TrueLayerScopes:       getEnv("TRUELAYER_SCOPES", "accounts balance transactions"),
		TrueLayerAuthURL:      getEnv("TRUELAYER_AUTH_URL", ""),
		TrueLayerAPIURL:       getEnv("TRUELAYER_API_URL", ""),
		UseTrueLayer:          useTrueLayer,
		FrontendURL:           getEnv("FRONTEND_URL", ""),
	}
}

// capitalizeFirst capitalizes the first letter of a string.
func capitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	if s[0] >= 'a' && s[0] <= 'z' {
		return string(s[0]-32) + s[1:]
	}
	return s
}

// getEnv returns an environment variable or a default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
