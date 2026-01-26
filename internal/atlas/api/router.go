// Package api provides HTTP handlers for the ATLAS API.
package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync/atomic"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/quantumlayer/atlas/internal/atlas/aiassist"
	"github.com/quantumlayer/atlas/internal/atlas/api/gen"
	"github.com/quantumlayer/atlas/internal/atlas/audit"
	"github.com/quantumlayer/atlas/internal/atlas/bank"
	"github.com/quantumlayer/atlas/internal/atlas/policy"
	"github.com/quantumlayer/atlas/internal/atlas/truelayer"
	"github.com/quantumlayer/atlas/internal/atlas/veil"
	"github.com/quantumlayer/atlas/internal/atlas/workflow"
)

// Server holds all dependencies for the API handlers.
type Server struct {
	policyEngine    *policy.Engine
	veilTransformer *veil.Transformer
	orchestrator    *workflow.Orchestrator
	auditStore      audit.Store
	bankAdapter     bank.Adapter
	briefGenerator  aiassist.BriefGenerator
	trueLayerOAuth  *truelayer.OAuthHandler
	trueLayerClient *truelayer.Client
	tokenStore      *truelayer.InMemoryTokenStore
	logger          *slog.Logger
	agentAPIKey     string // Demo API key
	useTrueLayer    bool   // Use TrueLayer adapter vs mock
	bankEnvironment string // Bank environment (sandbox, live)
	frontendURL     string // Frontend URL for redirects after OAuth

	// AI Assist runtime toggle (ADVISORY ONLY - never affects policy decisions)
	aiAssistEnabled atomic.Bool     // Runtime toggle for AI assist
	aiAssistConfig  aiassist.Config // Configuration snapshot for AI provider info
}

// ServerConfig contains configuration for the server.
type ServerConfig struct {
	AgentAPIKey           string
	TrueLayerClientID     string
	TrueLayerClientSecret string
	TrueLayerRedirectURI  string
	TrueLayerEnvironment  string
	TrueLayerScopes       string
	TrueLayerAuthURL      string
	TrueLayerAPIURL       string
	UseTrueLayer          bool   // Use TrueLayer adapter instead of mock
	FrontendURL           string // Frontend URL for redirects after OAuth
	AIAssistEnabled       bool   // Initial AI assist enabled state
}

// NewServer creates a new API server with all dependencies.
func NewServer(cfg ServerConfig, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}

	// Initialize stores
	workflowStore := workflow.NewInMemoryStore()
	auditStore := audit.NewInMemoryStore(true, logger)
	// Use signed state store for OAuth - stateless and works across container restarts
	stateStore := truelayer.NewSignedStateStore()
	tokenStore := truelayer.NewInMemoryTokenStore()

	// Initialize components
	policyEngine := policy.NewDefaultEngine(logger)
	veilTransformer := veil.NewTransformer(logger)
	orchestrator := workflow.NewOrchestrator(workflowStore, logger)

	// Initialize TrueLayer OAuth
	tlConfig := truelayer.Config{
		ClientID:     cfg.TrueLayerClientID,
		ClientSecret: cfg.TrueLayerClientSecret,
		RedirectURI:  cfg.TrueLayerRedirectURI,
		Environment:  cfg.TrueLayerEnvironment,
		Scopes:       cfg.TrueLayerScopes,
		AuthURL:      cfg.TrueLayerAuthURL,
		APIURL:       cfg.TrueLayerAPIURL,
	}
	trueLayerOAuth := truelayer.NewOAuthHandler(tlConfig, stateStore, tokenStore, logger)

	// Initialize TrueLayer client
	trueLayerClient := truelayer.NewClient(trueLayerOAuth, logger)

	// Choose bank adapter based on configuration
	var bankAdapter bank.Adapter
	if cfg.UseTrueLayer && cfg.TrueLayerClientID != "" {
		logger.Info("using TrueLayer bank adapter")
		bankAdapter = bank.NewTrueLayerAdapter(trueLayerClient, logger)
	} else {
		logger.Info("using mock bank adapter")
		bankAdapter = bank.NewMockAdapter(logger)
	}

	// Initialize AI assist brief generator (ADVISORY ONLY - does not affect PDP)
	// Load config from environment for provider/model info
	aiConfig := aiassist.LoadConfigFromEnv()
	briefGenerator := aiassist.NewGenerator(aiConfig, logger)

	// Create server with AI assist runtime toggle
	s := &Server{
		policyEngine:    policyEngine,
		veilTransformer: veilTransformer,
		orchestrator:    orchestrator,
		auditStore:      auditStore,
		bankAdapter:     bankAdapter,
		briefGenerator:  briefGenerator,
		trueLayerOAuth:  trueLayerOAuth,
		trueLayerClient: trueLayerClient,
		tokenStore:      tokenStore,
		logger:          logger,
		agentAPIKey:     cfg.AgentAPIKey,
		useTrueLayer:    cfg.UseTrueLayer,
		bankEnvironment: cfg.TrueLayerEnvironment,
		frontendURL:     cfg.FrontendURL,
		aiAssistConfig:  aiConfig,
	}

	// Initialize runtime toggle from config (can be overridden at runtime)
	// Use explicit config if provided, otherwise use environment config
	initialEnabled := cfg.AIAssistEnabled || aiConfig.Enabled
	s.aiAssistEnabled.Store(initialEnabled)

	if initialEnabled {
		logger.Info("AI assist initially ENABLED",
			"provider", aiConfig.Provider,
			"model", aiConfig.Model,
		)
	} else {
		logger.Info("AI assist initially DISABLED (can be enabled at runtime via /v1/admin/ai/mode)")
	}

	// Initialize instance ID and log scaling warning
	initInstanceID(logger)
	logScalingWarning(logger)

	return s
}

// BankProviderInfo returns information about the active bank provider.
func (s *Server) BankProviderInfo() (provider string, environment string) {
	if s.useTrueLayer {
		return "truelayer", s.bankEnvironment
	}
	return "mock", "simulated"
}

// IsAIAssistEnabled returns true if AI assist is currently enabled at runtime.
// CRITICAL: This is the authoritative check for AI assist - use this, not briefGenerator.IsEnabled()
func (s *Server) IsAIAssistEnabled() bool {
	return s.aiAssistEnabled.Load()
}

// SetAIAssistEnabled enables or disables AI assist at runtime.
// Returns the previous state. CRITICAL: This does NOT affect policy decisions.
func (s *Server) SetAIAssistEnabled(enabled bool) bool {
	return s.aiAssistEnabled.Swap(enabled)
}

// AIAssistInfo returns information about the AI assist configuration.
func (s *Server) AIAssistInfo() (provider, model, modeLabel string) {
	if !s.IsAIAssistEnabled() {
		return "", "", "Disabled"
	}
	provider = s.aiAssistConfig.Provider
	model = s.aiAssistConfig.Model
	if provider == "" {
		provider = "noop"
	}
	if model == "" {
		model = "none"
	}
	// Create human-readable label
	switch provider {
	case "ollama":
		modeLabel = "Sovereign LLM (" + model + ")"
	case "openai":
		modeLabel = "OpenAI (" + model + ")"
	case "azure_openai":
		modeLabel = "Azure OpenAI (" + model + ")"
	case "anthropic":
		modeLabel = "Anthropic (" + model + ")"
	default:
		modeLabel = provider + " (" + model + ")"
	}
	return provider, model, modeLabel
}

// NewRouter creates the HTTP router with all routes.
// This uses the manual route definitions with existing handlers.
// For OpenAPI-validated routing, use NewOpenAPIRouter instead.
func (s *Server) NewRouter() *chi.Mux {
	r := chi.NewRouter()

	// CORS middleware - allow frontend on different port/host
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"}, // Allow all origins for development
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-API-Key", "X-Operator-Token", "X-ATLAS-AI"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false, // Must be false when using wildcard origin
		MaxAge:           300,
	}))

	// Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	// Health endpoints
	r.Get("/health", s.handleHealth)
	r.Get("/ready", s.handleReady)

	// Optional Swagger UI (only when ATLAS_SWAGGER_ENABLED=true)
	s.AddSwaggerRoutes(r)

	// API v1
	r.Route("/v1", func(r chi.Router) {
		// Agent endpoints (require API key)
		r.Route("/agent", func(r chi.Router) {
			r.Use(s.agentAuthMiddleware)
			r.Post("/request", s.handleAgentRequest)
		})

		// Human operator endpoints
		// Note: URL param is {correlation_id} to match OpenAPI spec
		r.Route("/human", func(r chi.Router) {
			r.Get("/requests", s.handleListPendingRequests)
			r.Get("/requests/{correlation_id}", s.handleGetPendingRequest)
			r.Post("/requests/{correlation_id}/decision", s.handleHumanDecision)
		})

		// Audit endpoints
		r.Route("/audit", func(r chi.Router) {
			r.Get("/events", s.handleGetAuditEvents)
			r.Get("/export", s.handleExportAudit)
		})

		// TrueLayer auth endpoints
		r.Route("/truelayer", func(r chi.Router) {
			r.Get("/auth/start", s.handleTrueLayerAuthStart)
			r.Get("/auth/callback", s.handleTrueLayerCallback)
			r.Get("/status", s.handleTrueLayerStatus)
		})

		// Admin endpoints (demo only - no auth for simplicity)
		r.Route("/admin", func(r chi.Router) {
			r.Get("/ai/mode", s.handleGetAIMode)
			r.Post("/ai/mode", s.handleSetAIMode)
		})
	})

	return r
}

// NewOpenAPIRouter creates an HTTP router using the generated OpenAPI handlers.
// This provides compile-time verification that handlers match the OpenAPI spec.
// The adapter wraps existing handlers to implement the generated ServerInterface.
func (s *Server) NewOpenAPIRouter() *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	// Create the OpenAPI adapter
	adapter := NewOpenAPIAdapter(s)

	// Use the generated handler with our custom options
	// Note: The generated handler doesn't apply security middleware automatically,
	// so we apply API key auth to the agent endpoint separately below.
	gen.HandlerWithOptions(adapter, gen.ChiServerOptions{
		BaseRouter: r,
	})

	// Override the agent endpoint to add API key authentication middleware
	// This is necessary because oapi-codegen doesn't automatically apply
	// security middleware from the OpenAPI spec.
	r.Route("/v1/agent", func(r chi.Router) {
		r.Use(s.agentAuthMiddleware)
		r.Post("/request", func(w http.ResponseWriter, req *http.Request) {
			// Note: The handler parses X-ATLAS-AI header directly via parseAIOverride()
			// so we pass empty params here (generated code would parse header into params)
			adapter.SubmitAgentRequest(w, req, gen.SubmitAgentRequestParams{})
		})
	})

	return r
}

// handleHealth returns basic health status.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status":      "ok",
		"instance_id": GetInstanceID(),
	})
}

// handleReady returns readiness status including dependencies.
func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]any{
		"status": "ready",
		"checks": map[string]string{
			"policy_engine": "ok",
			"workflow":      "ok",
			"audit":         "ok",
		},
	})
}

// agentAuthMiddleware validates the API key for agent requests.
func (s *Server) agentAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			apiKey = r.Header.Get("Authorization")
		}

		if apiKey != s.agentAPIKey && apiKey != "Bearer "+s.agentAPIKey {
			s.logger.Warn("unauthorized request",
				"path", r.URL.Path,
				"remote", r.RemoteAddr,
			)
			respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or missing API key")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Helper functions

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, code, message string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
