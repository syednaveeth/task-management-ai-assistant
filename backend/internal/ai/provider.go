package ai

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/syed/task-assistant/backend/internal/ai/providers"
	"github.com/syed/task-assistant/backend/internal/config"
)

var (
	// ErrNotConfigured indicates that the configured provider lacks required credentials.
	ErrNotConfigured = errors.New("ai provider is not configured")
	// ErrInvalidOutput indicates that the LLM response failed strict JSON/schema validation.
	ErrInvalidOutput = errors.New("ai output failed schema validation")
)

// Provider abstracts LLM completions so providers can be swapped without modifying business logic.
type Provider interface {
	Name() string
	CompleteJSON(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}

// UnconfiguredProvider keeps the application operational with fallbacks when an API key is not set.
type UnconfiguredProvider struct {
	providerName string
	reason       string
}

func (u *UnconfiguredProvider) Name() string {
	return u.providerName + " (unconfigured)"
}

func (u *UnconfiguredProvider) CompleteJSON(_ context.Context, _, _ string) (string, error) {
	return "", fmt.Errorf("%w: %s", ErrNotConfigured, u.reason)
}

// NewProvider builds the configured LLM provider adapter.
func NewProvider(cfg config.AIConfig, httpClient *http.Client, logger *slog.Logger) (Provider, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: cfg.Timeout}
	}
	return buildProvider(cfg.Provider, cfg, httpClient, logger)
}

// NewProviderChain builds the primary LLM provider and any configured fallback providers in priority order.
func NewProviderChain(cfg config.AIConfig, httpClient *http.Client, logger *slog.Logger) (Provider, []Provider, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: cfg.Timeout}
	}

	primary, err := buildProvider(cfg.Provider, cfg, httpClient, logger)
	if err != nil {
		return nil, nil, err
	}

	fallbacks := make([]Provider, 0, len(cfg.FallbackProviders))
	seen := map[string]bool{strings.ToLower(strings.TrimSpace(cfg.Provider)): true}
	for _, rawName := range cfg.FallbackProviders {
		name := strings.ToLower(strings.TrimSpace(rawName))
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true

		fb, err := buildProvider(name, cfg, httpClient, nil)
		if err != nil {
			return nil, nil, err
		}
		if IsConfigured(fb) {
			fallbacks = append(fallbacks, fb)
		} else if logger != nil {
			logger.Warn("skipping unconfigured AI fallback provider", "provider", name)
		}
	}

	return primary, fallbacks, nil
}

func buildProvider(name string, cfg config.AIConfig, httpClient *http.Client, logger *slog.Logger) (Provider, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "gemini":
		if strings.TrimSpace(cfg.GeminiAPIKey) == "" {
			if logger != nil {
				logger.Warn("GEMINI_API_KEY is empty; AI endpoints will return fallback responses", "provider", "gemini")
			}
			return &UnconfiguredProvider{providerName: "gemini", reason: "GEMINI_API_KEY is not set"}, nil
		}
		return providers.NewGeminiProvider(cfg.GeminiAPIKey, cfg.GeminiModel, httpClient), nil

	case "groq":
		if strings.TrimSpace(cfg.GroqAPIKey) == "" {
			if logger != nil {
				logger.Warn("GROQ_API_KEY is empty; AI endpoints will return fallback responses", "provider", "groq")
			}
			return &UnconfiguredProvider{providerName: "groq", reason: "GROQ_API_KEY is not set"}, nil
		}
		return providers.NewGroqProvider(cfg.GroqAPIKey, cfg.GroqModel, httpClient), nil

	case "ollama":
		return providers.NewOllamaProvider(cfg.OllamaBaseURL, cfg.OllamaModel, httpClient), nil

	default:
		return nil, fmt.Errorf("unsupported AI_PROVIDER %q (supported: gemini, groq, ollama)", name)
	}
}

// IsConfigured reports whether the given provider has credentials/configuration to attempt live calls.
func IsConfigured(p Provider) bool {
	if p == nil {
		return false
	}
	_, unconfigured := p.(*UnconfiguredProvider)
	return !unconfigured
}
