package api

import (
	"bytes"
	"net/http"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/audit"
)

// handleGetAuditEvents returns audit events with optional filtering.
func (s *Server) handleGetAuditEvents(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	filter := audit.QueryFilter{
		CorrelationID: query.Get("correlation_id"),
		AgentID:       query.Get("agent_id"),
		CustomerRef:   query.Get("customer_ref"),
	}

	if eventType := query.Get("event_type"); eventType != "" {
		filter.EventType = audit.EventType(eventType)
	}

	if fromStr := query.Get("from"); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			filter.FromTime = &t
		}
	}

	if toStr := query.Get("to"); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			filter.ToTime = &t
		}
	}

	events, err := s.auditStore.Query(filter)
	if err != nil {
		s.logger.Error("failed to query audit events", "error", err)
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to query events")
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"events": events,
		"total":  len(events),
	})
}

// handleExportAudit exports audit events in JSON or CSV format.
func (s *Server) handleExportAudit(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	formatStr := query.Get("format")
	if formatStr == "" {
		formatStr = "json"
	}

	format, err := audit.ParseExportFormat(formatStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_FORMAT", err.Error())
		return
	}

	filter := audit.QueryFilter{
		CorrelationID: query.Get("correlation_id"),
	}

	if fromStr := query.Get("from"); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			filter.FromTime = &t
		}
	}

	if toStr := query.Get("to"); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			filter.ToTime = &t
		}
	}

	exporter := audit.NewExporter(s.auditStore)
	var buf bytes.Buffer

	switch format {
	case audit.FormatJSON:
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", "attachment; filename=audit_export.json")
		if err := exporter.ExportJSON(&buf, filter, "api_export"); err != nil {
			s.logger.Error("failed to export JSON", "error", err)
			respondError(w, http.StatusInternalServerError, "EXPORT_ERROR", "Failed to export events")
			return
		}

	case audit.FormatCSV:
		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", "attachment; filename=audit_export.csv")
		if err := exporter.ExportCSV(&buf, filter); err != nil {
			s.logger.Error("failed to export CSV", "error", err)
			respondError(w, http.StatusInternalServerError, "EXPORT_ERROR", "Failed to export events")
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}
