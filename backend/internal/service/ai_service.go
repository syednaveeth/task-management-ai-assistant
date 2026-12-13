package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/syed/task-assistant/backend/internal/ai"
	"github.com/syed/task-assistant/backend/internal/ai/prompts"
	"github.com/syed/task-assistant/backend/internal/model"
	"github.com/syed/task-assistant/backend/internal/repository"
)

const maxNLQueryLength = 500

// AIService is the dedicated AI orchestration layer, isolated from core task CRUD.
type AIService struct {
	provider  ai.Provider
	fallbacks []ai.Provider
	repo      repository.TaskRepository
	logger    *slog.Logger
	timeout   time.Duration
	now       func() time.Time
}

// NewAIService constructs an AIService with provider abstraction, timeout, and repository access.
func NewAIService(provider ai.Provider, repo repository.TaskRepository, logger *slog.Logger, timeout time.Duration) *AIService {
	return NewAIServiceWithFallbacks(provider, nil, repo, logger, timeout)
}

// NewAIServiceWithFallbacks constructs an AIService with a primary provider and ordered backup providers.
func NewAIServiceWithFallbacks(provider ai.Provider, fallbacks []ai.Provider, repo repository.TaskRepository, logger *slog.Logger, timeout time.Duration) *AIService {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	cleanFallbacks := make([]ai.Provider, 0, len(fallbacks))
	for _, fb := range fallbacks {
		if fb != nil {
			cleanFallbacks = append(cleanFallbacks, fb)
		}
	}
	return &AIService{
		provider:  provider,
		fallbacks: cleanFallbacks,
		repo:      repo,
		logger:    logger,
		timeout:   timeout,
		now:       time.Now,
	}
}

// NewAIServiceWithClock constructs an AIService with an injectable clock for deterministic tests.
func NewAIServiceWithClock(provider ai.Provider, repo repository.TaskRepository, logger *slog.Logger, timeout time.Duration, now func() time.Time) *AIService {
	svc := NewAIService(provider, repo, logger, timeout)
	svc.now = now
	return svc
}

// SuggestTask generates non-persisted category, priority, complexity, and effort suggestions.
func (s *AIService) SuggestTask(ctx context.Context, req ai.SuggestRequest) (ai.SuggestResponse, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)

	details := make(map[string]string)
	if req.Title == "" {
		details["title"] = "title is required to generate AI suggestions"
	} else if len([]rune(req.Title)) > model.MaxTitleLength {
		details["title"] = fmt.Sprintf("title must not exceed %d characters", model.MaxTitleLength)
	}
	if len([]rune(req.Description)) > model.MaxDescriptionLength {
		details["description"] = fmt.Sprintf("description must not exceed %d characters", model.MaxDescriptionLength)
	}
	if len(details) > 0 {
		return ai.SuggestResponse{}, &model.ValidationError{
			Message: "Invalid AI suggest request",
			Details: details,
		}
	}

	sysPrompt, userPrompt := prompts.SuggestPrompts(req.Title, req.Description)
	parsed, usedProvider, ok, failReason := executeWithProviders(ctx, s, "suggest", sysPrompt, userPrompt, ai.ParseSuggestResponse)
	if !ok {
		return ai.FallbackSuggest(req.Title, req.Description, usedProvider, failReason, s.now()), nil
	}

	parsed.Provider = usedProvider
	parsed.Fallback = false
	parsed.SuggestedDueDate = s.now().UTC().AddDate(0, 0, parsed.SuggestedDueDays).Format("2006-01-02")
	return parsed, nil
}

// SummarizeTask fetches an existing task from PostgreSQL and produces a structured 4-part summary.
func (s *AIService) SummarizeTask(ctx context.Context, taskID string) (ai.SummaryResponse, error) {
	if !model.IsValidUUID(taskID) {
		return ai.SummaryResponse{}, fmt.Errorf("%w: invalid task id format", model.ErrBadRequest)
	}

	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		return ai.SummaryResponse{}, err
	}

	sysPrompt, userPrompt := prompts.SummaryPrompts(task)
	parsed, usedProvider, ok, failReason := executeWithProviders(ctx, s, "summary", sysPrompt, userPrompt, func(raw string) (ai.SummaryResponse, error) {
		return ai.ParseSummaryResponse(raw, task.ID)
	})
	if !ok {
		return ai.FallbackSummary(task, usedProvider, failReason), nil
	}

	parsed.Provider = usedProvider
	parsed.Fallback = false
	return parsed, nil
}

// SearchTasks translates natural language into a validated TaskFilter and queries real DB rows.
func (s *AIService) SearchTasks(ctx context.Context, query string) (ai.NLSearchResponse, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return ai.NLSearchResponse{}, &model.ValidationError{
			Message: "Invalid AI search request",
			Details: map[string]string{"query": "query is required"},
		}
	}
	if len([]rune(query)) > maxNLQueryLength {
		return ai.NLSearchResponse{}, &model.ValidationError{
			Message: "Invalid AI search request",
			Details: map[string]string{"query": fmt.Sprintf("query must not exceed %d characters", maxNLQueryLength)},
		}
	}
	if isMutationCommandQuery(query) {
		return ai.NLSearchResponse{}, &model.ValidationError{
			Message: "AI Search is read-only and can only find or filter tasks. Use + New Task or the task table controls to create, edit, or delete tasks.",
			Details: map[string]string{"query": "action commands (such as create, change, update, assign, or delete) are not allowed in AI search"},
		}
	}

	type parsedNLFilter struct {
		filter      model.TaskFilter
		explanation string
	}

	var (
		filter       model.TaskFilter
		explanation  string
		usedFallback bool
		warning      string
	)

	sysPrompt, userPrompt := prompts.SearchPrompts(query)
	parsed, usedProvider, ok, failReason := executeWithProviders(ctx, s, "nl_search", sysPrompt, userPrompt, func(raw string) (parsedNLFilter, error) {
		f, exp, err := ai.ParseNLSearchFilter(raw)
		if err != nil {
			return parsedNLFilter{}, err
		}
		return parsedNLFilter{filter: f, explanation: exp}, nil
	})
	if !ok {
		filter, explanation = ai.FallbackSearchFilter(query)
		usedFallback = true
		warning = fmt.Sprintf("Fallback mode active (%s).", failReason)
	} else {
		filter = parsed.filter
		explanation = parsed.explanation
	}

	// Always ground results in real PostgreSQL records using parameterized repository queries.
	result, err := s.repo.List(ctx, filter)
	if err != nil {
		return ai.NLSearchResponse{}, err
	}

	return ai.NLSearchResponse{
		Query:              query,
		InterpretedFilters: filter,
		Explanation:        explanation,
		Items:              result.Items,
		TotalItems:         result.TotalItems,
		Provider:           usedProvider,
		Fallback:           usedFallback,
		Warning:            warning,
	}, nil
}

// executeWithProviders tries the primary provider and then each configured backup provider until one succeeds and passes schema validation.
func executeWithProviders[T any](
	ctx context.Context,
	s *AIService,
	operation string,
	systemPrompt string,
	userPrompt string,
	parse func(raw string) (T, error),
) (T, string, bool, string) {
	var zero T
	candidates := s.providerCandidates()
	if len(candidates) == 0 {
		return zero, s.providerName(), false, ai.ErrNotConfigured.Error()
	}

	lastProvider := candidates[0].Name()
	lastReason := ai.ErrNotConfigured.Error()

	for idx, p := range candidates {
		lastProvider = p.Name()
		raw, err := s.callProvider(ctx, p, operation, systemPrompt, userPrompt)
		if err != nil {
			lastReason = err.Error()
			if idx < len(candidates)-1 && s.logger != nil {
				s.logger.Warn("switching to backup AI provider",
					"operation", operation,
					"failed_provider", p.Name(),
					"next_provider", candidates[idx+1].Name(),
					"reason", lastReason,
				)
			}
			continue
		}

		parsed, parseErr := parse(raw)
		if parseErr != nil {
			s.logFallback(operation, p.Name(), "invalid_schema", parseErr)
			lastReason = "LLM returned invalid format"
			if idx < len(candidates)-1 && s.logger != nil {
				s.logger.Warn("switching to backup AI provider after invalid output",
					"operation", operation,
					"failed_provider", p.Name(),
					"next_provider", candidates[idx+1].Name(),
				)
			}
			continue
		}

		return parsed, p.Name(), true, ""
	}

	return zero, lastProvider, false, lastReason
}

func (s *AIService) providerCandidates() []ai.Provider {
	total := len(s.fallbacks)
	if s.provider != nil {
		total++
	}
	if total == 0 {
		return nil
	}
	candidates := make([]ai.Provider, 0, total)
	if s.provider != nil {
		candidates = append(candidates, s.provider)
	}
	candidates = append(candidates, s.fallbacks...)
	return candidates
}

func (s *AIService) callProvider(ctx context.Context, provider ai.Provider, operation, systemPrompt, userPrompt string) (string, error) {
	if provider == nil {
		return "", ai.ErrNotConfigured
	}

	callCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	start := time.Now()
	raw, err := provider.CompleteJSON(callCtx, systemPrompt, userPrompt)
	durationMs := time.Since(start).Milliseconds()

	if s.logger != nil {
		if err != nil {
			s.logger.Warn("ai provider request failed",
				"operation", operation,
				"provider", provider.Name(),
				"prompt_chars", len(userPrompt),
				"duration_ms", durationMs,
				"error", err.Error(),
			)
		} else {
			s.logger.Info("ai provider request succeeded",
				"operation", operation,
				"provider", provider.Name(),
				"prompt_chars", len(userPrompt),
				"response_chars", len(raw),
				"duration_ms", durationMs,
			)
		}
	}
	return raw, err
}

func (s *AIService) logFallback(operation, providerName, reason string, err error) {
	if s.logger != nil {
		s.logger.Warn("ai fallback triggered",
			"operation", operation,
			"provider", providerName,
			"reason", reason,
			"error", err.Error(),
		)
	}
}

func (s *AIService) providerName() string {
	if s.provider == nil {
		return "none"
	}
	return s.provider.Name()
}

// isMutationCommandQuery rejects imperative write/mutation commands in the read-only AI search endpoint.
func isMutationCommandQuery(query string) bool {
	normalized := strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(query))), " ")
	if normalized == "" {
		return false
	}

	politePrefixes := []string{
		"please ", "can you ", "could you ", "would you ",
		"kindly ", "help me ", "i want to ", "i need to ",
	}
	for {
		trimmed := normalized
		for _, prefix := range politePrefixes {
			if strings.HasPrefix(normalized, prefix) {
				normalized = strings.TrimSpace(strings.TrimPrefix(normalized, prefix))
				break
			}
		}
		if normalized == trimmed {
			break
		}
	}

	mutationVerbs := []string{
		"create ", "add ", "change ", "update ", "edit ", "modify ",
		"delete ", "remove ", "assign ", "reassign ", "mark ", "set ",
		"move ", "complete ", "close ", "rename ", "insert ", "save ",
	}
	for _, verb := range mutationVerbs {
		if strings.HasPrefix(normalized, verb) {
			return true
		}
	}

	// Catch mid-sentence status/task mutation commands such as "mano task change to in progress".
	actionHints := []string{"change ", "update ", "set ", "mark ", "move ", "switch "}
	targetTransitions := []string{" to in progress", " to completed", " to open", " as completed", " as in progress", " as open"}
	for _, action := range actionHints {
		if strings.Contains(normalized, action) {
			for _, target := range targetTransitions {
				if strings.Contains(normalized, target) {
					return true
				}
			}
		}
	}

	return false
}
