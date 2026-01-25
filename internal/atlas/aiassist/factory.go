package aiassist

import (
	"log/slog"
	"os"
	"strconv"
	"time"
)

// Config contains environment-based configuration for AI assistance.
type Config struct {
	// Enabled controls whether AI assistance is active
	Enabled bool

	// Provider: "ollama", "openai", "azure_openai", "anthropic"
	Provider string

	// Model name
	Model string

	// BaseURL for the API (used by ollama and openai)
	BaseURL string

	// APIKey for authenticated providers
	APIKey string

	// Timeout for API calls
	Timeout time.Duration

	// Azure-specific configuration
	AzureEndpoint   string // e.g., https://your-resource.openai.azure.com
	AzureAPIKey     string
	AzureDeployment string // deployment name
	AzureAPIVersion string // e.g., 2024-02-15-preview
}

// LoadConfigFromEnv loads AI assist configuration from environment variables.
func LoadConfigFromEnv() Config {
	// Parse timeout - support both AIASSIST_TIMEOUT_MS and AIASSIST_TIMEOUT_SECONDS
	timeout := 4 * time.Second // Default 4s
	if ms := os.Getenv("AIASSIST_TIMEOUT_MS"); ms != "" {
		if msVal, err := strconv.Atoi(ms); err == nil {
			timeout = time.Duration(msVal) * time.Millisecond
		}
	} else if t := os.Getenv("AIASSIST_TIMEOUT_SECONDS"); t != "" {
		if d, err := time.ParseDuration(t + "s"); err == nil {
			timeout = d
		}
	}

	// Clamp timeout to 3-5s range
	if timeout < 3*time.Second {
		timeout = 3 * time.Second
	}
	if timeout > 5*time.Second {
		timeout = 5 * time.Second
	}

	return Config{
		Enabled:  os.Getenv("AIASSIST_ENABLED") == "true",
		Provider: getEnvOrDefault("AIASSIST_PROVIDER", "ollama"),
		Model:    getEnvOrDefault("AIASSIST_MODEL", "llama3.2"),
		BaseURL:  getEnvOrDefault("AIASSIST_BASE_URL", getEnvOrDefault("AIASSIST_OLLAMA_BASE_URL", "http://localhost:11434")),
		APIKey:   getEnvOrDefault("AIASSIST_API_KEY", os.Getenv("AIASSIST_OPENAI_API_KEY")),
		Timeout:  timeout,

		// Azure-specific
		AzureEndpoint:   os.Getenv("AIASSIST_AZURE_ENDPOINT"),
		AzureAPIKey:     os.Getenv("AIASSIST_AZURE_API_KEY"),
		AzureDeployment: os.Getenv("AIASSIST_AZURE_DEPLOYMENT"),
		AzureAPIVersion: getEnvOrDefault("AIASSIST_AZURE_API_VERSION", "2024-02-15-preview"),
	}
}

// NewGenerator creates a BriefGenerator based on configuration.
// Returns NoopGenerator if AI is disabled or configuration is invalid.
func NewGenerator(config Config, logger *slog.Logger) BriefGenerator {
	if !config.Enabled {
		if logger != nil {
			logger.Info("AI assist disabled, using noop generator")
		}
		return NewNoopGenerator()
	}

	if config.Provider == "" || config.Model == "" {
		if logger != nil {
			logger.Warn("AI assist enabled but missing provider/model, using noop generator")
		}
		return NewNoopGenerator()
	}

	// For authenticated providers, API key is required
	if (config.Provider == "openai" || config.Provider == "anthropic") && config.APIKey == "" {
		if logger != nil {
			logger.Warn("AI assist enabled but missing API key for provider, using noop generator",
				"provider", config.Provider,
			)
		}
		return NewNoopGenerator()
	}

	// Azure OpenAI requires endpoint, deployment, and API key
	if config.Provider == "azure_openai" {
		if config.AzureEndpoint == "" || config.AzureDeployment == "" || config.AzureAPIKey == "" {
			if logger != nil {
				logger.Warn("AI assist enabled but missing Azure config (endpoint/deployment/api_key), using noop generator",
					"provider", config.Provider,
				)
			}
			return NewNoopGenerator()
		}
	}

	if logger != nil {
		logger.Info("AI assist enabled",
			"provider", config.Provider,
			"model", config.Model,
			"timeout", config.Timeout,
		)
	}

	return NewLLMGenerator(LLMConfig{
		Provider:        config.Provider,
		Model:           config.Model,
		BaseURL:         config.BaseURL,
		APIKey:          config.APIKey,
		Timeout:         config.Timeout,
		AzureEndpoint:   config.AzureEndpoint,
		AzureAPIKey:     config.AzureAPIKey,
		AzureDeployment: config.AzureDeployment,
		AzureAPIVersion: config.AzureAPIVersion,
	}, logger)
}

// NewGeneratorFromEnv creates a BriefGenerator from environment variables.
func NewGeneratorFromEnv(logger *slog.Logger) BriefGenerator {
	return NewGenerator(LoadConfigFromEnv(), logger)
}

func getEnvOrDefault(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
