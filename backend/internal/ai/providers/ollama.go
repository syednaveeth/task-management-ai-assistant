package providers

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// OllamaProvider calls a local Ollama server's /api/chat endpoint.
type OllamaProvider struct {
	baseURL string
	model   string
	client  *http.Client
}

// NewOllamaProvider creates an Ollama REST provider.
func NewOllamaProvider(baseURL, model string, client *http.Client) *OllamaProvider {
	return &OllamaProvider{
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		client:  client,
	}
}

func (o *OllamaProvider) Name() string {
	return "ollama:" + o.model
}

type ollamaChatRequest struct {
	Model    string              `json:"model"`
	Messages []openAIChatMessage `json:"messages"`
	Stream   bool                `json:"stream"`
	Format   string              `json:"format"`
	Options  ollamaOptions       `json:"options"`
}

type ollamaOptions struct {
	Temperature float64 `json:"temperature"`
}

type ollamaChatResponse struct {
	Message openAIChatMessage `json:"message"`
}

func (o *OllamaProvider) CompleteJSON(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	url := fmt.Sprintf("%s/api/chat", o.baseURL)

	req := ollamaChatRequest{
		Model: o.model,
		Messages: []openAIChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Stream:  false,
		Format:  "json",
		Options: ollamaOptions{Temperature: 0.2},
	}

	var resp ollamaChatResponse
	if err := postJSON(ctx, o.client, "ollama", url, nil, req, &resp); err != nil {
		return "", err
	}

	if strings.TrimSpace(resp.Message.Content) == "" {
		return "", fmt.Errorf("ollama returned empty message content")
	}

	return resp.Message.Content, nil
}
