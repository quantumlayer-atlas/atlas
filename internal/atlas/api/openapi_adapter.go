// Package api provides HTTP handlers for the ATLAS API.
//
// This file contains the OpenAPI adapter that implements the generated
// ServerInterface by delegating to the existing Server handlers.
// This ensures compile-time verification that handlers conform to the spec.
//
// DO NOT modify the generated code in gen/openapi.gen.go.
// Instead, update api/openapi.yaml and regenerate.
package api

import (
	"net/http"

	"github.com/quantumlayer/atlas/internal/atlas/api/gen"
)

// Ensure Server implements gen.ServerInterface at compile time.
// This provides a compile-time guarantee that our handlers match the OpenAPI spec.
var _ gen.ServerInterface = (*OpenAPIAdapter)(nil)

// OpenAPIAdapter wraps the Server to implement the generated ServerInterface.
// It adapts the existing handler methods to match the generated interface signatures.
type OpenAPIAdapter struct {
	server *Server
}

// NewOpenAPIAdapter creates a new adapter wrapping the server.
func NewOpenAPIAdapter(server *Server) *OpenAPIAdapter {
	return &OpenAPIAdapter{server: server}
}

// =============================================================================
// Health Endpoints
// =============================================================================

// GetHealth implements gen.ServerInterface.
func (a *OpenAPIAdapter) GetHealth(w http.ResponseWriter, r *http.Request) {
	a.server.handleHealth(w, r)
}

// GetReady implements gen.ServerInterface.
func (a *OpenAPIAdapter) GetReady(w http.ResponseWriter, r *http.Request) {
	a.server.handleReady(w, r)
}

// =============================================================================
// Agent Endpoints
// =============================================================================

// SubmitAgentRequest implements gen.ServerInterface.
// The params contain the optional X-ATLAS-AI header override.
// The handler reads the header directly, so we just forward the request.
func (a *OpenAPIAdapter) SubmitAgentRequest(w http.ResponseWriter, r *http.Request, params gen.SubmitAgentRequestParams) {
	// Note: The handler reads X-ATLAS-AI header directly via parseAIOverride()
	// The params are parsed by oapi-codegen but we use our own parsing for flexibility.
	a.server.handleAgentRequest(w, r)
}

// =============================================================================
// Human Approval Endpoints
// =============================================================================

// ListPendingRequests implements gen.ServerInterface.
func (a *OpenAPIAdapter) ListPendingRequests(w http.ResponseWriter, r *http.Request) {
	a.server.handleListPendingRequests(w, r)
}

// GetPendingRequest implements gen.ServerInterface.
func (a *OpenAPIAdapter) GetPendingRequest(w http.ResponseWriter, r *http.Request, correlationId gen.CorrelationId) {
	// The existing handler extracts correlation_id from chi URL param.
	// Since we're using the same chi router, the URL param is already set.
	a.server.handleGetPendingRequest(w, r)
}

// SubmitHumanDecision implements gen.ServerInterface.
func (a *OpenAPIAdapter) SubmitHumanDecision(w http.ResponseWriter, r *http.Request, correlationId gen.CorrelationId) {
	// The existing handler extracts correlation_id from chi URL param.
	a.server.handleHumanDecision(w, r)
}

// =============================================================================
// Audit Endpoints
// =============================================================================

// GetAuditEvents implements gen.ServerInterface.
func (a *OpenAPIAdapter) GetAuditEvents(w http.ResponseWriter, r *http.Request, params gen.GetAuditEventsParams) {
	// The existing handler reads params from query string directly.
	// The generated params are already validated, but we use existing handler.
	a.server.handleGetAuditEvents(w, r)
}

// ExportAuditLog implements gen.ServerInterface.
func (a *OpenAPIAdapter) ExportAuditLog(w http.ResponseWriter, r *http.Request, params gen.ExportAuditLogParams) {
	// The existing handler reads params from query string directly.
	a.server.handleExportAudit(w, r)
}

// =============================================================================
// TrueLayer Endpoints
// =============================================================================

// StartTrueLayerAuth implements gen.ServerInterface.
func (a *OpenAPIAdapter) StartTrueLayerAuth(w http.ResponseWriter, r *http.Request, params gen.StartTrueLayerAuthParams) {
	// The existing handler reads customer_ref from query string.
	a.server.handleTrueLayerAuthStart(w, r)
}

// HandleTrueLayerCallback implements gen.ServerInterface.
func (a *OpenAPIAdapter) HandleTrueLayerCallback(w http.ResponseWriter, r *http.Request, params gen.HandleTrueLayerCallbackParams) {
	// The existing handler reads all params from query string.
	a.server.handleTrueLayerCallback(w, r)
}

// GetTrueLayerStatus implements gen.ServerInterface.
func (a *OpenAPIAdapter) GetTrueLayerStatus(w http.ResponseWriter, r *http.Request, params gen.GetTrueLayerStatusParams) {
	// The existing handler reads customer_ref from query string.
	a.server.handleTrueLayerStatus(w, r)
}

// =============================================================================
// Admin Endpoints
// =============================================================================

// GetAIMode implements gen.ServerInterface.
func (a *OpenAPIAdapter) GetAIMode(w http.ResponseWriter, r *http.Request) {
	a.server.handleGetAIMode(w, r)
}

// SetAIMode implements gen.ServerInterface.
func (a *OpenAPIAdapter) SetAIMode(w http.ResponseWriter, r *http.Request) {
	a.server.handleSetAIMode(w, r)
}
