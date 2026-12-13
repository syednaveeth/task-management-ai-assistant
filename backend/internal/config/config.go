package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config holds application runtime settings loaded from environment variables.
type Config struct {
	ServerPort        string
	CORSAllowedOrigin string
	DatabaseURL       string
	MigrationsDir     string
	AI                AIConfig
}

// AIConfig holds LLM provider selection, credentials, models, and request timeouts.
type AIConfig struct {
	Provider          string
	FallbackProviders []string
	Timeout           time.Duration
	GeminiAPIKey      string
	GeminiModel       string
	GroqAPIKey        string
	GroqModel         string
	OllamaBaseURL     string
	OllamaModel       string
}

// Load reads optional .env files and environment variables into a validated Config.
func Load() (Config, error) {
	loadDotEnvIfPresent(".env")
	loadDotEnvIfPresent(filepath.Join("..", ".env"))

	timeoutSec, err := parsePositiveInt(getEnv("AI_TIMEOUT_SECONDS", "10"), "AI_TIMEOUT_SECONDS")
	if err != nil {
		return Config{}, err
	}

	migrationsDir := getEnv("MIGRATIONS_DIR", findDefaultMigrationsDir())

	cfg := Config{
		ServerPort:        getEnv("SERVER_PORT", "8080"),
		CORSAllowedOrigin: getEnv("CORS_ALLOWED_ORIGIN", "http://localhost:5173"),
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/task_assistant?sslmode=disable"),
		MigrationsDir:     migrationsDir,
		AI: AIConfig{
			Provider:      strings.ToLower(strings.TrimSpace(getEnv("AI_PROVIDER", "gemini"))),
			Timeout:       time.Duration(timeoutSec) * time.Second,
			GeminiAPIKey:  strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
			GeminiModel:   getEnv("GEMINI_MODEL", "gemini-2.5-flash"),
			GroqAPIKey:    strings.TrimSpace(os.Getenv("GROQ_API_KEY")),
			GroqModel:     getEnv("GROQ_MODEL", "llama-3.3-70b-versatile"),
			OllamaBaseURL: strings.TrimRight(getEnv("OLLAMA_BASE_URL", "http://localhost:11434"), "/"),
			OllamaModel:   getEnv("OLLAMA_MODEL", "llama3.2"),
		},
	}

	cfg.AI.FallbackProviders = resolveFallbackProviders(cfg.AI, os.Getenv("AI_FALLBACK_PROVIDERS"), strings.TrimSpace(os.Getenv("OLLAMA_BASE_URL")) != "")

	if _, err := strconv.Atoi(cfg.ServerPort); err != nil {
		return Config{}, fmt.Errorf("invalid SERVER_PORT %q: must be numeric", cfg.ServerPort)
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL must not be empty")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}

// resolveFallbackProviders returns configured backup AI providers in priority order.
// When AI_FALLBACK_PROVIDERS is unset, any secondary provider with credentials/URL set is enabled automatically.
func resolveFallbackProviders(aiCfg AIConfig, rawFallbacks string, ollamaExplicit bool) []string {
	trimmed := strings.TrimSpace(rawFallbacks)
	if trimmed != "" {
		if strings.EqualFold(trimmed, "none") {
			return nil
		}
		parts := strings.Split(trimmed, ",")
		out := make([]string, 0, len(parts))
		seen := map[string]bool{aiCfg.Provider: true}
		for _, part := range parts {
			name := strings.ToLower(strings.TrimSpace(part))
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
		return out
	}

	var defaults []string
	if aiCfg.Provider != "groq" && aiCfg.GroqAPIKey != "" {
		defaults = append(defaults, "groq")
	}
	if aiCfg.Provider != "gemini" && aiCfg.GeminiAPIKey != "" {
		defaults = append(defaults, "gemini")
	}
	if aiCfg.Provider != "ollama" && ollamaExplicit {
		defaults = append(defaults, "ollama")
	}
	return defaults
}

func parsePositiveInt(raw, name string) (int, error) {
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("invalid %s %q: must be a positive integer", name, raw)
	}
	return val, nil
}

func findDefaultMigrationsDir() string {
	candidates := []string{"migrations", filepath.Join("..", "migrations")}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return filepath.Join("..", "migrations")
}

// loadDotEnvIfPresent populates unset env vars from a local .env file for development convenience.
func loadDotEnvIfPresent(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}
