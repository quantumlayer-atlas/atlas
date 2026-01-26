// Package api provides HTTP handlers for the ATLAS API.
package api

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"os"
	"strings"
)

// instanceID is generated once at startup and stable for the process lifetime.
var instanceID string

// initInstanceID generates a stable instance identifier for this process.
// Format: hostname-randomsuffix (e.g., "atlas-api-abc123")
// On Azure Container Apps, includes revision info if available.
func initInstanceID(logger *slog.Logger) string {
	if instanceID != "" {
		return instanceID
	}

	// Get hostname
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	// Generate short random suffix
	suffix := generateShortID(6)

	// Check for Azure Container Apps environment
	containerAppName := os.Getenv("CONTAINER_APP_NAME")
	containerAppRevision := os.Getenv("CONTAINER_APP_REVISION")

	if containerAppName != "" && containerAppRevision != "" {
		// On Azure Container Apps: use revision + hostname suffix
		// Revision is like "atlas-api--abc123", hostname might be the pod name
		parts := strings.Split(containerAppRevision, "--")
		if len(parts) > 1 {
			instanceID = parts[1] + "-" + suffix
		} else {
			instanceID = containerAppRevision + "-" + suffix
		}
	} else {
		// Local/other: hostname + suffix
		// Truncate long hostnames
		if len(hostname) > 20 {
			hostname = hostname[:20]
		}
		instanceID = hostname + "-" + suffix
	}

	logger.Info("instance ID generated",
		"instance_id", instanceID,
		"hostname", hostname,
		"container_app_name", containerAppName,
		"container_app_revision", containerAppRevision,
	)

	return instanceID
}

// GetInstanceID returns the stable instance identifier.
func GetInstanceID() string {
	return instanceID
}

// generateShortID generates a short random hex string.
func generateShortID(length int) string {
	bytes := make([]byte, (length+1)/2)
	if _, err := rand.Read(bytes); err != nil {
		return "000000"
	}
	return hex.EncodeToString(bytes)[:length]
}

// logScalingWarning logs a warning about multi-replica limitations.
// This should be called once at startup.
func logScalingWarning(logger *slog.Logger) {
	hostname, _ := os.Hostname()
	containerAppName := os.Getenv("CONTAINER_APP_NAME")
	containerAppRevision := os.Getenv("CONTAINER_APP_REVISION")

	// Determine environment context
	envContext := "local/unknown"
	if containerAppName != "" {
		envContext = "Azure Container Apps"
	}

	logger.Warn("=================================================")
	logger.Warn("  DEMO MODE SCALING NOTICE")
	logger.Warn("=================================================")
	logger.Warn("Global AI toggle uses in-memory state (atomic.Bool).",
		"instance_id", instanceID,
		"hostname", hostname,
		"environment", envContext,
	)

	if containerAppName != "" {
		logger.Warn("Azure Container Apps detected.",
			"container_app_name", containerAppName,
			"container_app_revision", containerAppRevision,
		)
	}

	logger.Warn("If replicas > 1, the global AI toggle may appear inconsistent across instances.")
	logger.Warn("For demo deployments, set: az containerapp update --max-replicas 1")
	logger.Warn("=================================================")
}
