package util

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// CSVWriter wraps csv.Writer with convenience methods.
type CSVWriter struct {
	w *csv.Writer
}

// NewCSVWriter creates a new CSV writer.
func NewCSVWriter(w io.Writer) *CSVWriter {
	return &CSVWriter{w: csv.NewWriter(w)}
}

// WriteHeader writes the CSV header row.
func (c *CSVWriter) WriteHeader(headers ...string) error {
	return c.w.Write(headers)
}

// WriteRow writes a row of values, converting them to strings.
func (c *CSVWriter) WriteRow(values ...any) error {
	row := make([]string, len(values))
	for i, v := range values {
		row[i] = fmt.Sprintf("%v", v)
	}
	return c.w.Write(row)
}

// Flush flushes any buffered data.
func (c *CSVWriter) Flush() {
	c.w.Flush()
}

// Error returns any error that occurred during writing.
func (c *CSVWriter) Error() error {
	return c.w.Error()
}

// EscapeCSV escapes a string for CSV output (handles quotes and newlines).
func EscapeCSV(s string) string {
	if strings.ContainsAny(s, "\",\n\r") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}
