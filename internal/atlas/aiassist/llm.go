package aiassist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// LLMConfig contains configuration for the LLM-based brief generator.
type LLMConfig struct {
	// Provider: "ollama", "openai", "azure_openai", "anthropic"
	Provider string

	// Model name (e.g., "llama3.2", "gpt-4o-mini")
	Model string

	// BaseURL for the API (e.g., "http://localhost:11434" for ollama)
	BaseURL string

	// APIKey for authenticated providers (OpenAI, Anthropic)
	APIKey string

	// Timeout for API calls (default 4s)
	Timeout time.Duration

	// Azure-specific configuration
	AzureEndpoint   string // e.g., https://your-resource.openai.azure.com
	AzureAPIKey     string
	AzureDeployment string // deployment name
	AzureAPIVersion string // e.g., 2024-02-15-preview
}

// LLMGenerator uses an LLM to generate approval briefs.
type LLMGenerator struct {
	config     LLMConfig
	httpClient *http.Client
	logger     *slog.Logger
}

// NewLLMGenerator creates a new LLM-based brief generator.
func NewLLMGenerator(config LLMConfig, logger *slog.Logger) *LLMGenerator {
	if logger == nil {
		logger = slog.Default()
	}
	if config.Timeout == 0 {
		config.Timeout = 5 * time.Second
	}

	return &LLMGenerator{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		logger: logger,
	}
}

// GenerateApprovalBrief generates a brief using the configured LLM.
// CRITICAL: Fails gracefully - returns empty brief on any error.
func (g *LLMGenerator) GenerateApprovalBrief(ctx context.Context, briefCtx *BriefContext) *BriefResult {
	start := time.Now()
	result := &BriefResult{
		Model:    g.config.Model,
		Provider: g.config.Provider,
	}

	// Build the prompt (no raw PII)
	prompt := g.buildPrompt(briefCtx)

	// Call the LLM based on provider
	var brief string
	var err error

	switch g.config.Provider {
	case "ollama":
		brief, err = g.callOllama(ctx, prompt)
	case "openai":
		brief, err = g.callOpenAI(ctx, prompt)
	case "azure_openai":
		brief, err = g.callAzureOpenAI(ctx, prompt)
	case "anthropic":
		brief, err = g.callAnthropic(ctx, prompt)
	default:
		err = fmt.Errorf("unsupported provider: %s", g.config.Provider)
	}

	result.LatencyMs = time.Since(start).Milliseconds()

	if err != nil {
		// Log at debug level to avoid exposing details; warn without prompt/response
		g.logger.Warn("AI brief generation failed (continuing without brief)",
			"error", err.Error(),
			"provider", g.config.Provider,
			"latency_ms", result.LatencyMs,
		)
		result.Error = err.Error()
		result.Generated = false
		return result
	}

	result.Brief = brief
	result.Generated = true

	// Log success without the actual brief content
	g.logger.Debug("AI brief generated",
		"provider", g.config.Provider,
		"model", g.config.Model,
		"latency_ms", result.LatencyMs,
		"brief_length", len(brief),
	)

	return result
}

// buildPrompt constructs the LLM prompt from the brief context.
// CRITICAL: Never include raw PII or tokens.
func (g *LLMGenerator) buildPrompt(ctx *BriefContext) string {
	var sb strings.Builder

	sb.WriteString("You are an AI assistant helping a human bank operator review a pending approval request. ")
	sb.WriteString("Provide a brief, factual summary to help them make an informed decision. ")
	sb.WriteString("Do NOT request or output any personal data. Keep the response under 150 words.\n\n")

	sb.WriteString("REQUEST CONTEXT:\n")
	sb.WriteString(fmt.Sprintf("- Correlation ID: %s\n", ctx.CorrelationID))
	sb.WriteString(fmt.Sprintf("- Requesting Agent: %s\n", ctx.AgentID))
	sb.WriteString(fmt.Sprintf("- Customer Reference (hashed): %s\n", ctx.CustomerRefHash))
	sb.WriteString(fmt.Sprintf("- Action Type: %s\n", ctx.IntentType))
	sb.WriteString(fmt.Sprintf("- Risk Level: %s\n", ctx.RiskLevel))
	sb.WriteString(fmt.Sprintf("- Policy Outcome: %s\n", ctx.PolicyOutcome))

	if len(ctx.Obligations) > 0 {
		sb.WriteString(fmt.Sprintf("- Obligations: %s\n", strings.Join(ctx.Obligations, ", ")))
	}

	if ctx.Amount > 0 {
		sb.WriteString(fmt.Sprintf("- Amount: %.2f %s\n", ctx.Amount, ctx.Currency))
	}

	if ctx.PayeeHint != "" {
		sb.WriteString(fmt.Sprintf("- Payee Hint: %s\n", ctx.PayeeHint))
	}

	if ctx.AuditSummary != "" {
		sb.WriteString(fmt.Sprintf("- Recent Activity: %s\n", ctx.AuditSummary))
	}

	sb.WriteString(fmt.Sprintf("- Request Time: %s\n", ctx.CreatedAt.Format(time.RFC3339)))
	sb.WriteString(fmt.Sprintf("- Expires At: %s\n", ctx.ExpiresAt.Format(time.RFC3339)))

	sb.WriteString("\nProvide a concise decision brief for the human approver:")

	return sb.String()
}

// Ollama API structures
type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ollamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

// callOllama calls the Ollama API.
func (g *LLMGenerator) callOllama(ctx context.Context, prompt string) (string, error) {
	url := g.config.BaseURL + "/api/generate"

	reqBody := ollamaRequest{
		Model:  g.config.Model,
		Prompt: prompt,
		Stream: false,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var ollamaResp ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return strings.TrimSpace(ollamaResp.Response), nil
}

// OpenAI API structures
type openAIRequest struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// callOpenAI calls the OpenAI API.
func (g *LLMGenerator) callOpenAI(ctx context.Context, prompt string) (string, error) {
	url := g.config.BaseURL
	if url == "" {
		url = "https://api.openai.com"
	}
	url += "/v1/chat/completions"

	reqBody := openAIRequest{
		Model: g.config.Model,
		Messages: []openAIMessage{
			{Role: "system", Content: "You are a helpful assistant providing brief decision summaries for bank operators. Keep responses factual and under 150 words."},
			{Role: "user", Content: prompt},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.config.APIKey)

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	var openAIResp openAIResponse
	if err := json.NewDecoder(resp.Body).Decode(&openAIResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if openAIResp.Error != nil {
		return "", fmt.Errorf("OpenAI error: %s", openAIResp.Error.Message)
	}

	if len(openAIResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return strings.TrimSpace(openAIResp.Choices[0].Message.Content), nil
}

// callAzureOpenAI calls the Azure OpenAI API.
// Uses the same request/response format as OpenAI but with Azure-specific URL and auth.
func (g *LLMGenerator) callAzureOpenAI(ctx context.Context, prompt string) (string, error) {
	// Azure OpenAI URL format:
	// {endpoint}/openai/deployments/{deployment}/chat/completions?api-version={api-version}
	url := fmt.Sprintf("%s/openai/deployments/%s/chat/completions?api-version=%s",
		strings.TrimSuffix(g.config.AzureEndpoint, "/"),
		g.config.AzureDeployment,
		g.config.AzureAPIVersion,
	)

	reqBody := openAIRequest{
		Model: g.config.Model, // Note: Azure uses deployment name, but we include model for logging
		Messages: []openAIMessage{
			{Role: "system", Content: "You are a helpful assistant providing brief decision summaries for bank operators. Keep responses factual and under 150 words."},
			{Role: "user", Content: prompt},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", g.config.AzureAPIKey) // Azure uses api-key header, not Bearer token

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Azure OpenAI returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var openAIResp openAIResponse
	if err := json.NewDecoder(resp.Body).Decode(&openAIResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if openAIResp.Error != nil {
		return "", fmt.Errorf("Azure OpenAI error: %s", openAIResp.Error.Message)
	}

	if len(openAIResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return strings.TrimSpace(openAIResp.Choices[0].Message.Content), nil
}

// Anthropic API structures
type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	Messages  []anthropicMessage `json:"messages"`
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// callAnthropic calls the Anthropic API.
func (g *LLMGenerator) callAnthropic(ctx context.Context, prompt string) (string, error) {
	url := g.config.BaseURL
	if url == "" {
		url = "https://api.anthropic.com"
	}
	url += "/v1/messages"

	reqBody := anthropicRequest{
		Model:     g.config.Model,
		MaxTokens: 256,
		Messages: []anthropicMessage{
			{Role: "user", Content: prompt},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", g.config.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	var anthropicResp anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&anthropicResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if anthropicResp.Error != nil {
		return "", fmt.Errorf("Anthropic error: %s", anthropicResp.Error.Message)
	}

	if len(anthropicResp.Content) == 0 {
		return "", fmt.Errorf("no content in response")
	}

	return strings.TrimSpace(anthropicResp.Content[0].Text), nil
}

// IsEnabled returns true (LLM is configured).
func (g *LLMGenerator) IsEnabled() bool {
	return true
}

// Provider returns the configured provider name.
func (g *LLMGenerator) Provider() string {
	return g.config.Provider
}

// Ensure LLMGenerator implements BriefGenerator.
var _ BriefGenerator = (*LLMGenerator)(nil)
