package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/syed/task-assistant/backend/internal/model"
)

// SuggestRequest represents user-entered task title and description for AI classification.
type SuggestRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// SuggestResponse represents structured AI triage suggestions for user review.
type SuggestResponse struct {
	Category         string `json:"category"`
	Priority         string `json:"priority"`
	Complexity       string `json:"complexity"`
	SuggestedEffort  string `json:"suggested_effort"`
	SuggestedDueDays int    `json:"suggested_due_days"`
	SuggestedDueDate string `json:"suggested_due_date"`
	Reason           string `json:"reason"`
	Provider         string `json:"provider"`
	Fallback         bool   `json:"fallback"`
	Warning          string `json:"warning,omitempty"`
}

// SummaryResponse represents a structured 4-part summary of an existing task.
type SummaryResponse struct {
	TaskID              string   `json:"task_id"`
	WhatNeedsToBeDone   string   `json:"what_needs_to_be_done"`
	WhyItIsRequired     string   `json:"why_it_is_required"`
	ImportantActivities []string `json:"important_activities"`
	ExpectedOutcome     string   `json:"expected_outcome"`
	Provider            string   `json:"provider"`
	Fallback            bool     `json:"fallback"`
	Warning             string   `json:"warning,omitempty"`
}

// NLSearchRequest represents a natural language query against existing tasks.
type NLSearchRequest struct {
	Query string `json:"query"`
}

// NLSearchFilter is the strict intermediate JSON contract produced by the LLM.
type NLSearchFilter struct {
	Search      string `json:"search"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	AssignedTo  string `json:"assigned_to"`
	Overdue     *bool  `json:"overdue"`
	SortBy      string `json:"sort_by"`
	SortOrder   string `json:"sort_order"`
	Explanation string `json:"explanation"`
}

// NLSearchResponse returns interpreted filters and real database tasks matching them.
type NLSearchResponse struct {
	Query              string           `json:"query"`
	InterpretedFilters model.TaskFilter `json:"interpreted_filters"`
	Explanation        string           `json:"explanation"`
	Items              []model.Task     `json:"items"`
	TotalItems         int              `json:"total_items"`
	Provider           string           `json:"provider"`
	Fallback           bool             `json:"fallback"`
	Warning            string           `json:"warning,omitempty"`
}

type rawSuggestPayload struct {
	Category         string `json:"category"`
	Priority         string `json:"priority"`
	Complexity       string `json:"complexity"`
	SuggestedEffort  string `json:"suggested_effort"`
	SuggestedDueDays int    `json:"suggested_due_days"`
	Reason           string `json:"reason"`
}

type rawSummaryPayload struct {
	WhatNeedsToBeDone   string   `json:"what_needs_to_be_done"`
	WhyItIsRequired     string   `json:"why_it_is_required"`
	ImportantActivities []string `json:"important_activities"`
	ExpectedOutcome     string   `json:"expected_outcome"`
}

// ExtractJSONObject strips optional markdown code fences and isolates the JSON object.
func ExtractJSONObject(raw string) ([]byte, error) {
	cleaned := strings.TrimSpace(raw)
	if strings.HasPrefix(cleaned, "```") {
		lines := strings.Split(cleaned, "\n")
		if len(lines) >= 2 {
			lines = lines[1:]
		}
		if len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "```" {
			lines = lines[:len(lines)-1]
		}
		cleaned = strings.TrimSpace(strings.Join(lines, "\n"))
	}

	start := strings.IndexByte(cleaned, '{')
	end := strings.LastIndexByte(cleaned, '}')
	if start == -1 || end == -1 || end < start {
		return nil, fmt.Errorf("%w: no JSON object found", ErrInvalidOutput)
	}
	return []byte(cleaned[start : end+1]), nil
}

func decodeStrict(raw string, dst any) error {
	jsonBytes, err := ExtractJSONObject(raw)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidOutput, err)
	}
	return nil
}

// ParseSuggestResponse strictly parses and validates LLM suggestion output.
func ParseSuggestResponse(raw string) (SuggestResponse, error) {
	var parsed rawSuggestPayload
	if err := decodeStrict(raw, &parsed); err != nil {
		return SuggestResponse{}, err
	}

	parsed.Category = strings.TrimSpace(parsed.Category)
	parsed.Priority = strings.TrimSpace(parsed.Priority)
	parsed.Complexity = strings.TrimSpace(parsed.Complexity)
	parsed.SuggestedEffort = strings.TrimSpace(parsed.SuggestedEffort)
	parsed.Reason = strings.TrimSpace(parsed.Reason)

	if parsed.Category == "" || parsed.Reason == "" || parsed.SuggestedEffort == "" {
		return SuggestResponse{}, fmt.Errorf("%w: missing required suggestion fields", ErrInvalidOutput)
	}
	if !model.IsValidPriority(parsed.Priority) {
		return SuggestResponse{}, fmt.Errorf("%w: invalid priority %q", ErrInvalidOutput, parsed.Priority)
	}
	if !isValidComplexity(parsed.Complexity) {
		return SuggestResponse{}, fmt.Errorf("%w: invalid complexity %q", ErrInvalidOutput, parsed.Complexity)
	}
	if parsed.SuggestedDueDays < 1 || parsed.SuggestedDueDays > 90 {
		return SuggestResponse{}, fmt.Errorf("%w: suggested_due_days %d out of range [1,90]", ErrInvalidOutput, parsed.SuggestedDueDays)
	}

	return SuggestResponse{
		Category:         parsed.Category,
		Priority:         parsed.Priority,
		Complexity:       parsed.Complexity,
		SuggestedEffort:  parsed.SuggestedEffort,
		SuggestedDueDays: parsed.SuggestedDueDays,
		Reason:           parsed.Reason,
	}, nil
}

// ParseSummaryResponse strictly parses and validates LLM task summary output.
func ParseSummaryResponse(raw, taskID string) (SummaryResponse, error) {
	var parsed rawSummaryPayload
	if err := decodeStrict(raw, &parsed); err != nil {
		return SummaryResponse{}, err
	}

	parsed.WhatNeedsToBeDone = strings.TrimSpace(parsed.WhatNeedsToBeDone)
	parsed.WhyItIsRequired = strings.TrimSpace(parsed.WhyItIsRequired)
	parsed.ExpectedOutcome = strings.TrimSpace(parsed.ExpectedOutcome)

	activities := make([]string, 0, len(parsed.ImportantActivities))
	for _, a := range parsed.ImportantActivities {
		if trimmed := strings.TrimSpace(a); trimmed != "" {
			activities = append(activities, trimmed)
		}
	}

	if parsed.WhatNeedsToBeDone == "" || parsed.WhyItIsRequired == "" || parsed.ExpectedOutcome == "" || len(activities) == 0 {
		return SummaryResponse{}, fmt.Errorf("%w: incomplete task summary fields", ErrInvalidOutput)
	}

	return SummaryResponse{
		TaskID:              taskID,
		WhatNeedsToBeDone:   parsed.WhatNeedsToBeDone,
		WhyItIsRequired:     parsed.WhyItIsRequired,
		ImportantActivities: activities,
		ExpectedOutcome:     parsed.ExpectedOutcome,
	}, nil
}

// ParseNLSearchFilter strictly parses an LLM-generated filter spec and validates it against TaskFilter rules.
func ParseNLSearchFilter(raw string) (model.TaskFilter, string, error) {
	var parsed NLSearchFilter
	if err := decodeStrict(raw, &parsed); err != nil {
		return model.TaskFilter{}, "", err
	}

	filter := model.TaskFilter{
		Search:     strings.TrimSpace(parsed.Search),
		Status:     strings.TrimSpace(parsed.Status),
		Priority:   strings.TrimSpace(parsed.Priority),
		AssignedTo: strings.TrimSpace(parsed.AssignedTo),
		Overdue:    parsed.Overdue,
		SortBy:     strings.TrimSpace(parsed.SortBy),
		SortOrder:  strings.TrimSpace(parsed.SortOrder),
		Page:       1,
		PageSize:   50,
	}

	if err := model.NormalizeAndValidateFilter(&filter); err != nil {
		return model.TaskFilter{}, "", fmt.Errorf("%w: %v", ErrInvalidOutput, err)
	}
	if len([]rune(filter.Search)) > 100 {
		filter.Search = string([]rune(filter.Search)[:100])
	}
	if len([]rune(filter.AssignedTo)) > model.MaxAssigneeLength {
		return model.TaskFilter{}, "", fmt.Errorf("%w: assigned_to exceeds max length", ErrInvalidOutput)
	}

	explanation := strings.TrimSpace(parsed.Explanation)
	if explanation == "" {
		explanation = "Applied structured search filters."
	}
	return filter, explanation, nil
}

func isValidComplexity(c string) bool {
	switch c {
	case "Low", "Medium", "High":
		return true
	default:
		return false
	}
}
