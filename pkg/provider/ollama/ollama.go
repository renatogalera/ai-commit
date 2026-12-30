package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/renatogalera/ai-commit/pkg/ai"
)

// maxResponseBytes bounds how much of a server response is read into memory.
const maxResponseBytes = 10 << 20

// OllamaClient talks to the Ollama REST API directly. The official Go module
// ships the whole server, including advisories with no fixed version, and only
// one endpoint is needed here.
type OllamaClient struct {
	ai.BaseAIClient
	endpoint string
	client   *http.Client
	model    string
}

type generateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type generateResponse struct {
	Response string `json:"response"`
	Error    string `json:"error"`
}

func NewOllamaClient(provider, baseURL, model string) (*OllamaClient, error) {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("invalid Ollama baseURL: %q", baseURL)
	}
	if strings.TrimSpace(model) == "" {
		return nil, fmt.Errorf("ollama model is required")
	}
	return &OllamaClient{
		BaseAIClient: ai.BaseAIClient{Provider: provider},
		endpoint:     u.JoinPath("api", "generate").String(),
		client:       http.DefaultClient,
		model:        model,
	}, nil
}

func (oc *OllamaClient) GetCommitMessage(ctx context.Context, prompt string) (string, error) {
	body, err := json.Marshal(generateRequest{Model: oc.model, Prompt: prompt})
	if err != nil {
		return "", fmt.Errorf("ollama request encoding failed: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, oc.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("ollama request creation failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := oc.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ollama generate failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return "", fmt.Errorf("ollama response read failed: %w", err)
	}

	var out generateResponse
	decodeErr := json.Unmarshal(data, &out)
	if resp.StatusCode >= http.StatusBadRequest {
		if out.Error != "" {
			return "", fmt.Errorf("ollama generate failed: %s: %s", resp.Status, out.Error)
		}
		return "", fmt.Errorf("ollama generate failed: %s", resp.Status)
	}
	if decodeErr != nil {
		return "", fmt.Errorf("ollama response decoding failed: %w", decodeErr)
	}
	if out.Error != "" {
		return "", fmt.Errorf("ollama generate failed: %s", out.Error)
	}

	message := strings.TrimSpace(out.Response)
	if message == "" {
		return "", errors.New("empty response from Ollama")
	}
	return message, nil
}

func (oc *OllamaClient) SanitizeResponse(message, commitType string) string {
	return oc.BaseAIClient.SanitizeResponse(message, commitType)
}

func (oc *OllamaClient) MaybeSummarizeDiff(diff string, maxLength int) (string, bool) {
	return oc.BaseAIClient.MaybeSummarizeDiff(diff, maxLength)
}

var _ ai.AIClient = (*OllamaClient)(nil)
