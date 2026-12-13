package prompts

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/syed/task-assistant/backend/internal/model"
)

//go:embed suggest.txt
var suggestSystemPrompt string

//go:embed summary.txt
var summarySystemPrompt string

//go:embed search.txt
var searchSystemPrompt string

// SuggestPrompts returns the system and user prompts for task classification and priority suggestion.
func SuggestPrompts(title, description string) (string, string) {
	userPrompt := fmt.Sprintf("Task Title: %s\nTask Description: %s",
		strings.TrimSpace(title),
		strings.TrimSpace(description),
	)
	return strings.TrimSpace(suggestSystemPrompt), userPrompt
}

// SummaryPrompts returns the system and user prompts for summarizing an existing database task.
func SummaryPrompts(task model.Task) (string, string) {
	due := "None"
	if task.DueDate != nil && *task.DueDate != "" {
		due = *task.DueDate
	}
	assignee := task.AssignedTo
	if assignee == "" {
		assignee = "Unassigned"
	}

	userPrompt := fmt.Sprintf(
		"Task ID: %s\nTitle: %s\nDescription: %s\nAssigned To: %s\nPriority: %s\nStatus: %s\nDue Date: %s",
		task.ID,
		task.Title,
		task.Description,
		assignee,
		task.Priority,
		task.Status,
		due,
	)
	return strings.TrimSpace(summarySystemPrompt), userPrompt
}

// SearchPrompts returns the system and user prompts for converting natural language into a validated filter.
func SearchPrompts(query string) (string, string) {
	userPrompt := fmt.Sprintf("Natural language query: %s", strings.TrimSpace(query))
	return strings.TrimSpace(searchSystemPrompt), userPrompt
}
