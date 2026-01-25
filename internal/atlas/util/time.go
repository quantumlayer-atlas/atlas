package util

import "time"

// NowISO returns the current time in ISO 8601 format with milliseconds.
func NowISO() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
}

// ParseISO parses an ISO 8601 timestamp.
func ParseISO(s string) (time.Time, error) {
	return time.Parse("2006-01-02T15:04:05.000Z", s)
}

// DateOnly extracts just the date portion from a timestamp.
func DateOnly(t time.Time) string {
	return t.Format("2006-01-02")
}

// DateOnlyFromISO extracts just the date portion from an ISO string.
func DateOnlyFromISO(s string) string {
	t, err := ParseISO(s)
	if err != nil {
		// Try alternate format
		t, err = time.Parse(time.RFC3339, s)
		if err != nil {
			return s[:10] // Fallback: take first 10 chars
		}
	}
	return DateOnly(t)
}
