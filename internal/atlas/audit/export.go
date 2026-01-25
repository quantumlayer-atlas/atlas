package audit

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/quantumlayer/atlas/internal/atlas/util"
)

// ExportFormat specifies the export format.
type ExportFormat string

const (
	FormatJSON ExportFormat = "json"
	FormatCSV  ExportFormat = "csv"
)

// ExportMetadata contains information about the export.
type ExportMetadata struct {
	GeneratedAt   string      `json:"generated_at"`
	GeneratedBy   string      `json:"generated_by,omitempty"`
	Filter        QueryFilter `json:"filter,omitempty"`
	TotalEvents   int         `json:"total_events"`
	FormatVersion string      `json:"format_version"`
}

// JSONExport is the structure for JSON exports.
type JSONExport struct {
	Metadata ExportMetadata `json:"export_metadata"`
	Events   []*Event       `json:"events"`
}

// Exporter handles audit log exports.
type Exporter struct {
	store Store
}

// NewExporter creates a new audit exporter.
func NewExporter(store Store) *Exporter {
	return &Exporter{store: store}
}

// ExportJSON writes events as JSON to the given writer.
func (e *Exporter) ExportJSON(w io.Writer, filter QueryFilter, generatedBy string) error {
	events, err := e.store.Query(filter)
	if err != nil {
		return fmt.Errorf("failed to query events: %w", err)
	}

	// Sanitize customer_ref for export (hash them)
	sanitizedEvents := make([]*Event, len(events))
	for i, ev := range events {
		sanitized := *ev
		if sanitized.CustomerRef != "" {
			sanitized.CustomerRef = hashForExport(sanitized.CustomerRef)
		}
		sanitizedEvents[i] = &sanitized
	}

	export := JSONExport{
		Metadata: ExportMetadata{
			GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
			GeneratedBy:   generatedBy,
			Filter:        filter,
			TotalEvents:   len(events),
			FormatVersion: "1.0",
		},
		Events: sanitizedEvents,
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(export)
}

// ExportCSV writes events as CSV to the given writer.
func (e *Exporter) ExportCSV(w io.Writer, filter QueryFilter) error {
	events, err := e.store.Query(filter)
	if err != nil {
		return fmt.Errorf("failed to query events: %w", err)
	}

	csvWriter := util.NewCSVWriter(w)

	// Write header
	if err := csvWriter.WriteHeader(
		"event_id",
		"correlation_id",
		"timestamp",
		"event_type",
		"agent_id",
		"customer_ref_hash",
		"human_id",
		"payload",
		"hash",
	); err != nil {
		return err
	}

	// Write rows
	for _, ev := range events {
		payloadJSON, _ := json.Marshal(ev.Payload)
		customerRefHash := ""
		if ev.CustomerRef != "" {
			customerRefHash = hashForExport(ev.CustomerRef)
		}

		if err := csvWriter.WriteRow(
			ev.EventID,
			ev.CorrelationID,
			ev.Timestamp,
			string(ev.Type),
			ev.AgentID,
			customerRefHash,
			ev.HumanID,
			string(payloadJSON),
			ev.Hash,
		); err != nil {
			return err
		}
	}

	csvWriter.Flush()
	return csvWriter.Error()
}

// hashForExport creates a short hash of a value for export.
// This allows correlation without exposing actual values.
func hashForExport(value string) string {
	if value == "" {
		return ""
	}
	// Use a simple hash prefix for readability
	hash := fmt.Sprintf("%x", value)
	if len(hash) > 16 {
		hash = hash[:16]
	}
	return "hash_" + strings.ToLower(hash)
}

// ParseExportFormat parses an export format string.
func ParseExportFormat(s string) (ExportFormat, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "json":
		return FormatJSON, nil
	case "csv":
		return FormatCSV, nil
	default:
		return "", fmt.Errorf("unsupported format: %s (use json or csv)", s)
	}
}
