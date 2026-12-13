package ai

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/syed/task-assistant/backend/internal/config"
)

func TestNewProvider_FactoryAndSwap(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	client := &http.Client{Timeout: 5 * time.Second}

	// Missing Gemini API key gracefully returns UnconfiguredProvider.
	p, err := NewProvider(config.AIConfig{Provider: "gemini", GeminiModel: "gemini-2.5-flash"}, client, logger)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if IsConfigured(p) {
		t.Fatal("expected IsConfigured=false when key is empty")
	}
	if _, callErr := p.CompleteJSON(context.Background(), "sys", "usr"); !errors.Is(callErr, ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", callErr)
	}

	// Swapping to Groq or Ollama works via config alone.
	groqProvider, err := NewProvider(config.AIConfig{Provider: "groq", GroqAPIKey: "gsk_test", GroqModel: "llama-3.3-70b-versatile"}, client, logger)
	if err != nil || !IsConfigured(groqProvider) || groqProvider.Name() != "groq:llama-3.3-70b-versatile" {
		t.Fatalf("unexpected groq provider: %v, err=%v", groqProvider, err)
	}

	ollamaProvider, err := NewProvider(config.AIConfig{Provider: "ollama", OllamaBaseURL: "http://localhost:11434", OllamaModel: "llama3.2"}, client, logger)
	if err != nil || !IsConfigured(ollamaProvider) || ollamaProvider.Name() != "ollama:llama3.2" {
		t.Fatalf("unexpected ollama provider: %v, err=%v", ollamaProvider, err)
	}

	// Unsupported provider fails cleanly.
	if _, err := NewProvider(config.AIConfig{Provider: "unknown"}, client, logger); err == nil {
		t.Fatal("expected error for unsupported provider")
	}
}

func TestNewProviderChain_FallbackOrder(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	client := &http.Client{Timeout: 5 * time.Second}

	primary, fallbacks, err := NewProviderChain(config.AIConfig{
		Provider:          "gemini",
		GeminiAPIKey:      "gem_key",
		GeminiModel:       "gemini-2.5-flash",
		GroqAPIKey:        "gsk_key",
		GroqModel:         "llama-3.3-70b-versatile",
		OllamaBaseURL:     "http://localhost:11434",
		OllamaModel:       "llama3.2",
		FallbackProviders: []string{"groq", "ollama"},
	}, client, logger)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if primary.Name() != "gemini:gemini-2.5-flash" {
		t.Fatalf("unexpected primary: %s", primary.Name())
	}
	if len(fallbacks) != 2 || fallbacks[0].Name() != "groq:llama-3.3-70b-versatile" || fallbacks[1].Name() != "ollama:llama3.2" {
		t.Fatalf("unexpected fallback order: %+v", fallbacks)
	}

	// Unconfigured fallback (missing GROQ_API_KEY) is skipped without failing startup.
	_, filteredFallbacks, err := NewProviderChain(config.AIConfig{
		Provider:          "gemini",
		GeminiAPIKey:      "gem_key",
		GeminiModel:       "gemini-2.5-flash",
		OllamaBaseURL:     "http://localhost:11434",
		OllamaModel:       "llama3.2",
		FallbackProviders: []string{"groq", "ollama"},
	}, client, logger)
	if err != nil {
		t.Fatalf("unexpected error skipping unconfigured fallback: %v", err)
	}
	if len(filteredFallbacks) != 1 || filteredFallbacks[0].Name() != "ollama:llama3.2" {
		t.Fatalf("expected only ollama fallback, got %+v", filteredFallbacks)
	}
}
