package ai

import (
	"fmt"
	"strings"
	"time"

	"github.com/syed/task-assistant/backend/internal/model"
)

// FallbackSuggest produces a deterministic rule-based classification when the LLM provider is unavailable.
func FallbackSuggest(title, description, providerName, reason string, now time.Time) SuggestResponse {
	text := strings.ToLower(title + " " + description)

	category := "General"
	priority := model.PriorityMedium
	complexity := "Medium"
	effort := "2-3 days"
	dueDays := 3
	rationale := "Standard priority and effort estimate based on task details."

	switch {
	case containsAny(text, "security", "vulnerability", "auth", "jwt", "token", "xss", "sql injection", "outage", "down", "crash"):
		category = "Security"
		priority = model.PriorityCritical
		complexity = "High"
		effort = "1-2 days"
		dueDays = 1
		rationale = "Security or service-availability keywords indicate high operational risk requiring urgent triage."
	case containsAny(text, "slow", "latency", "performance", "timeout", "10 seconds", "optimize", "memory"):
		category = "Performance"
		priority = model.PriorityHigh
		complexity = "Medium"
		effort = "2-3 days"
		dueDays = 3
		rationale = "Performance degradation directly affects user experience and should be prioritized."
	case containsAny(text, "bug", "error", "fix", "broken", "fail"):
		category = "Bug"
		priority = model.PriorityHigh
		complexity = "Medium"
		effort = "1-2 days"
		dueDays = 2
		rationale = "Defect indicators suggest restoring expected behavior promptly."
	case containsAny(text, "doc", "readme", "typo", "copy", "css", "spacing"):
		category = "Documentation"
		priority = model.PriorityLow
		complexity = "Low"
		effort = "0.5-1 day"
		dueDays = 5
		rationale = "Low-risk documentation or styling update with minimal operational impact."
	}

	return SuggestResponse{
		Category:         category,
		Priority:         priority,
		Complexity:       complexity,
		SuggestedEffort:  effort,
		SuggestedDueDays: dueDays,
		SuggestedDueDate: now.UTC().AddDate(0, 0, dueDays).Format("2006-01-02"),
		Reason:           rationale,
		Provider:         providerName,
		Fallback:         true,
		Warning:          fmt.Sprintf("Fallback mode active (%s).", reason),
	}
}

// FallbackSummary constructs a factual summary strictly from existing task fields when the LLM is unavailable.
func FallbackSummary(task model.Task, providerName, reason string) SummaryResponse {
	desc := strings.TrimSpace(task.Description)
	if desc == "" {
		desc = "No additional description provided."
	}
	assignee := task.AssignedTo
	if assignee == "" {
		assignee = "an unassigned owner"
	}
	dueNote := "with no fixed deadline"
	if task.DueDate != nil && *task.DueDate != "" {
		dueNote = "by " + *task.DueDate
	}

	return SummaryResponse{
		TaskID:            task.ID,
		WhatNeedsToBeDone: fmt.Sprintf("%s — %s", task.Title, desc),
		WhyItIsRequired:   fmt.Sprintf("Tracked as %s priority (currently %s), assigned to %s %s.", task.Priority, task.Status, assignee, dueNote),
		ImportantActivities: []string{
			fmt.Sprintf("Review requirements for %q", task.Title),
			fmt.Sprintf("Coordinate execution and status updates with %s", assignee),
			"Verify completion criteria and update task status to Completed",
		},
		ExpectedOutcome: fmt.Sprintf("Task %q reaches Completed status %s.", task.Title, dueNote),
		Provider:        providerName,
		Fallback:        true,
		Warning:         fmt.Sprintf("Fallback mode active (%s).", reason),
	}
}

// FallbackSearchFilter maps common natural-language intent words to a safe validated TaskFilter.
func FallbackSearchFilter(query string) (model.TaskFilter, string) {
	lower := strings.ToLower(strings.TrimSpace(query))
	filter := model.TaskFilter{
		Page:     1,
		PageSize: 50,
	}
	notes := make([]string, 0, 4)

	switch {
	case strings.Contains(lower, "critical"):
		filter.Priority = model.PriorityCritical
		notes = append(notes, "priority=Critical")
	case strings.Contains(lower, "high"):
		filter.Priority = model.PriorityHigh
		notes = append(notes, "priority=High")
	case strings.Contains(lower, "medium"):
		filter.Priority = model.PriorityMedium
		notes = append(notes, "priority=Medium")
	case strings.Contains(lower, "low"):
		filter.Priority = model.PriorityLow
		notes = append(notes, "priority=Low")
	}

	switch {
	case strings.Contains(lower, "in progress") || strings.Contains(lower, "in-progress"):
		filter.Status = model.StatusInProgress
		notes = append(notes, "status=In Progress")
	case strings.Contains(lower, "completed") || strings.Contains(lower, "done"):
		filter.Status = model.StatusCompleted
		notes = append(notes, "status=Completed")
	case strings.Contains(lower, "open"):
		filter.Status = model.StatusOpen
		notes = append(notes, "status=Open")
	}

	if strings.Contains(lower, "overdue") || strings.Contains(lower, "late") || strings.Contains(lower, "past due") {
		overdue := true
		filter.Overdue = &overdue
		notes = append(notes, "overdue=true")
	}

	if containsAny(lower, "first", "urgent", "priority order", "address") {
		filter.SortBy = model.SortByUrgency
		filter.SortOrder = model.SortOrderAsc
		notes = append(notes, "sorted by urgency")
	}

	if len(notes) == 0 && lower != "" {
		filter.Search = strings.TrimSpace(query)
		if len([]rune(filter.Search)) > 100 {
			filter.Search = string([]rune(filter.Search)[:100])
		}
		notes = append(notes, fmt.Sprintf("keyword=%q", filter.Search))
	}

	_ = model.NormalizeAndValidateFilter(&filter)
	explanation := "Fallback filter applied: " + strings.Join(notes, ", ")
	return filter, explanation
}

func containsAny(haystack string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(haystack, needle) {
			return true
		}
	}
	return false
}
