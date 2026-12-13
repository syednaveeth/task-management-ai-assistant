package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/syed/task-assistant/backend/internal/ai"
	"github.com/syed/task-assistant/backend/internal/model"
)

type stubProvider struct {
	name string
	fn   func(ctx context.Context, sys, usr string) (string, error)
}

func (s *stubProvider) Name() string { return s.name }
func (s *stubProvider) CompleteJSON(ctx context.Context, sys, usr string) (string, error) {
	return s.fn(ctx, sys, usr)
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestAIService_SuggestTask_SuccessAndFallback(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryTaskRepo(fixedClock)

	okProvider := &stubProvider{
		name: "stub:ok",
		fn: func(_ context.Context, _, _ string) (string, error) {
			return `{"category":"Performance","priority":"High","complexity":"Medium","suggested_effort":"2-3 days","suggested_due_days":3,"reason":"Affects customer dashboard load time."}`, nil
		},
	}
	svc := NewAIServiceWithClock(okProvider, repo, discardLogger(), 2*time.Second, fixedClock)

	resp, err := svc.SuggestTask(ctx, ai.SuggestRequest{
		Title:       "Improve API response time",
		Description: "Dashboard takes >10 seconds on large datasets",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Fallback || resp.Priority != "High" || resp.SuggestedDueDate != "2026-12-15" {
		t.Fatalf("unexpected AI suggest response: %+v", resp)
	}

	// Empty title validation must reject before calling AI.
	if _, err := svc.SuggestTask(ctx, ai.SuggestRequest{Title: "   "}); err == nil {
		t.Fatal("expected validation error for empty title")
	}

	// Provider failure should degrade gracefully to fallback.
	failingProvider := &stubProvider{
		name: "stub:fail",
		fn:   func(_ context.Context, _, _ string) (string, error) { return "", errors.New("timeout") },
	}
	fallbackSvc := NewAIServiceWithClock(failingProvider, repo, discardLogger(), 2*time.Second, fixedClock)
	fbResp, err := fallbackSvc.SuggestTask(ctx, ai.SuggestRequest{
		Title:       "Fix JWT security issue",
		Description: "Token refresh vulnerability",
	})
	if err != nil {
		t.Fatalf("expected fallback instead of error, got %v", err)
	}
	if !fbResp.Fallback || fbResp.Priority != model.PriorityCritical {
		t.Fatalf("expected critical fallback response, got %+v", fbResp)
	}
}

func TestAIService_SummarizeTask(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryTaskRepo(fixedClock)
	task, _ := repo.Create(ctx, model.CreateTaskInput{
		Title:       "Add rate limiting",
		Description: "Protect public endpoints from burst traffic",
		AssignedTo:  "Priya",
		Priority:    model.PriorityHigh,
		Status:      model.StatusOpen,
	})

	// Missing task returns ErrNotFound.
	svc := NewAIServiceWithClock(&stubProvider{name: "stub"}, repo, discardLogger(), 2*time.Second, fixedClock)
	if _, err := svc.SummarizeTask(ctx, "99999999-9999-9999-9999-999999999999"); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	// Malformed LLM output triggers grounded fallback summary.
	badOutputProvider := &stubProvider{
		name: "stub:bad",
		fn:   func(_ context.Context, _, _ string) (string, error) { return "not json", nil },
	}
	badSvc := NewAIServiceWithClock(badOutputProvider, repo, discardLogger(), 2*time.Second, fixedClock)
	sum, err := badSvc.SummarizeTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("expected fallback summary, got %v", err)
	}
	if !sum.Fallback || len(sum.ImportantActivities) == 0 {
		t.Fatalf("expected valid fallback summary, got %+v", sum)
	}
}

func TestAIService_SearchTasks_GroundedAndSafe(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryTaskRepo(fixedClock)
	_, _ = repo.Create(ctx, model.CreateTaskInput{
		Title:      "Fix query bottleneck",
		AssignedTo: "John",
		Priority:   model.PriorityHigh,
		Status:     model.StatusInProgress,
	})
	_, _ = repo.Create(ctx, model.CreateTaskInput{
		Title:      "Update footer",
		AssignedTo: "Alex",
		Priority:   model.PriorityLow,
		Status:     model.StatusOpen,
	})

	// Valid LLM filter JSON returns matching DB task only.
	okProvider := &stubProvider{
		name: "stub:search",
		fn: func(_ context.Context, _, _ string) (string, error) {
			return `{"search":"","status":"In Progress","priority":"","assigned_to":"John","overdue":null,"sort_by":"created_at","sort_order":"desc","explanation":"Tasks assigned to John that are In Progress."}`, nil
		},
	}
	svc := NewAIServiceWithClock(okProvider, repo, discardLogger(), 2*time.Second, fixedClock)
	res, err := svc.SearchTasks(ctx, "Show tasks assigned to John that are still in progress")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Fallback || res.TotalItems != 1 || res.Items[0].AssignedTo != "John" {
		t.Fatalf("unexpected NL search results: %+v", res)
	}

	// Prompt injection / invalid sort_by from LLM must be rejected and safely fall back.
	maliciousProvider := &stubProvider{
		name: "stub:malicious",
		fn: func(_ context.Context, _, _ string) (string, error) {
			return `{"search":"","status":"Open","priority":"High","assigned_to":"","overdue":null,"sort_by":"id; DROP TABLE tasks;--","sort_order":"asc","explanation":"bad"}`, nil
		},
	}
	safeSvc := NewAIServiceWithClock(maliciousProvider, repo, discardLogger(), 2*time.Second, fixedClock)
	fbRes, err := safeSvc.SearchTasks(ctx, "Show high priority tasks")
	if err != nil {
		t.Fatalf("expected safe fallback, got %v", err)
	}
	if !fbRes.Fallback || fbRes.InterpretedFilters.Priority != model.PriorityHigh {
		t.Fatalf("expected safe fallback filter, got %+v", fbRes)
	}

	// Mutation/action commands must be rejected with a validation error before calling the LLM.
	called := false
	trackingProvider := &stubProvider{
		name: "stub:tracking",
		fn: func(_ context.Context, _, _ string) (string, error) {
			called = true
			return `{}`, nil
		},
	}
	guardSvc := NewAIServiceWithClock(trackingProvider, repo, discardLogger(), 2*time.Second, fixedClock)
	for _, cmd := range []string{
		"change the mano task to in progress",
		"Please create a task for API integration",
		"mano task change to completed",
		"delete all open tasks",
		"assign this task to john",
	} {
		_, err := guardSvc.SearchTasks(ctx, cmd)
		var valErr *model.ValidationError
		if !errors.As(err, &valErr) {
			t.Fatalf("expected ValidationError for mutation command %q, got %v", cmd, err)
		}
		if called {
			t.Fatalf("LLM provider should not be called for blocked mutation command %q", cmd)
		}
	}

	// Legitimate read-only queries containing words like "assigned" or "creating" must still succeed.
	validRes, err := svc.SearchTasks(ctx, "Show tasks assigned to John about creating reports")
	if err != nil {
		t.Fatalf("expected valid read-only query to succeed, got %v", err)
	}
	if validRes.TotalItems != 1 {
		t.Fatalf("expected 1 result for valid read-only query, got %d", validRes.TotalItems)
	}
}

func TestAIService_MultiProviderFallbackChain(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryTaskRepo(fixedClock)
	task, _ := repo.Create(ctx, model.CreateTaskInput{
		Title:      "Optimize search query",
		Priority:   model.PriorityHigh,
		Status:     model.StatusOpen,
		AssignedTo: "Syed",
	})

	failingGemini := &stubProvider{
		name: "gemini:gemini-2.5-flash",
		fn:   func(_ context.Context, _, _ string) (string, error) { return "", errors.New("gemini HTTP 429") },
	}
	badJSONGemini := &stubProvider{
		name: "gemini:gemini-2.5-flash",
		fn:   func(_ context.Context, _, _ string) (string, error) { return `{"priority":"Invalid"}`, nil },
	}
	groqBackup := &stubProvider{
		name: "groq:llama-3.3-70b-versatile",
		fn: func(_ context.Context, _, _ string) (string, error) {
			return `{"category":"Performance","priority":"High","complexity":"Medium","suggested_effort":"2-3 days","suggested_due_days":3,"reason":"Backup AI classified performance impact."}`, nil
		},
	}

	// 1. Primary network failure falls back to Groq for SuggestTask.
	svc := NewAIServiceWithFallbacks(failingGemini, []ai.Provider{groqBackup}, repo, discardLogger(), 2*time.Second)
	svc.now = fixedClock
	res, err := svc.SuggestTask(ctx, ai.SuggestRequest{Title: "Slow query", Description: "Takes 10 seconds"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Fallback || res.Provider != "groq:llama-3.3-70b-versatile" || res.Priority != model.PriorityHigh {
		t.Fatalf("expected Groq backup response, got %+v", res)
	}

	// 2. Primary invalid JSON schema falls back to Groq -> Ollama chain for SummarizeTask.
	failingGroq := &stubProvider{
		name: "groq:llama-3.3-70b-versatile",
		fn:   func(_ context.Context, _, _ string) (string, error) { return "", errors.New("groq timeout") },
	}
	ollamaBackup := &stubProvider{
		name: "ollama:llama3.2",
		fn: func(_ context.Context, _, _ string) (string, error) {
			return `{"what_needs_to_be_done":"Optimize query","why_it_is_required":"Speed up search","important_activities":["Add index"],"expected_outcome":"Faster search"}`, nil
		},
	}
	chainSvc := NewAIServiceWithFallbacks(badJSONGemini, []ai.Provider{failingGroq, ollamaBackup}, repo, discardLogger(), 2*time.Second)
	sum, err := chainSvc.SummarizeTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sum.Fallback || sum.Provider != "ollama:llama3.2" {
		t.Fatalf("expected Ollama third-tier response, got %+v", sum)
	}

	// 3. When all configured AI providers fail, offline fallback.go runs cleanly.
	allFailSvc := NewAIServiceWithFallbacks(failingGemini, []ai.Provider{failingGroq}, repo, discardLogger(), 2*time.Second)
	searchRes, err := allFailSvc.SearchTasks(ctx, "Show high priority tasks")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !searchRes.Fallback || searchRes.InterpretedFilters.Priority != model.PriorityHigh {
		t.Fatalf("expected offline fallback filter when all providers fail, got %+v", searchRes)
	}
}
