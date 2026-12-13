package ai

import (
	"errors"
	"testing"
)

func TestParseSuggestResponse(t *testing.T) {
	rawWithFence := "```json\n{\"category\":\"Performance\",\"priority\":\"High\",\"complexity\":\"Medium\",\"suggested_effort\":\"2-3 days\",\"suggested_due_days\":3,\"reason\":\"Slow dashboard impacts users.\"}\n```"
	parsed, err := ParseSuggestResponse(rawWithFence)
	if err != nil {
		t.Fatalf("expected valid parse, got %v", err)
	}
	if parsed.Priority != "High" || parsed.SuggestedDueDays != 3 {
		t.Fatalf("unexpected parsed fields: %+v", parsed)
	}

	// Reject unknown fields and invalid enum values.
	badCases := []string{
		`{"category":"Bug","priority":"SuperHigh","complexity":"Medium","suggested_effort":"1d","suggested_due_days":1,"reason":"bad priority"}`,
		`{"category":"Bug","priority":"High","complexity":"Medium","suggested_effort":"1d","suggested_due_days":1,"reason":"extra","unknown":"x"}`,
		`{"category":"Bug","priority":"High","complexity":"Extreme","suggested_effort":"1d","suggested_due_days":1,"reason":"bad complexity"}`,
		`{"category":"Bug","priority":"High","complexity":"Low","suggested_effort":"1d","suggested_due_days":0,"reason":"bad days"}`,
	}
	for _, raw := range badCases {
		if _, err := ParseSuggestResponse(raw); !errors.Is(err, ErrInvalidOutput) {
			t.Fatalf("expected ErrInvalidOutput for %s, got %v", raw, err)
		}
	}
}

func TestParseSummaryResponse(t *testing.T) {
	raw := `{"what_needs_to_be_done":"Optimize query","why_it_is_required":"Too slow","important_activities":["Profile SQL","Add index"],"expected_outcome":"Load time under 1s"}`
	parsed, err := ParseSummaryResponse(raw, "11111111-1111-1111-1111-111111111101")
	if err != nil {
		t.Fatalf("expected valid summary parse, got %v", err)
	}
	if len(parsed.ImportantActivities) != 2 {
		t.Fatalf("expected 2 activities, got %d", len(parsed.ImportantActivities))
	}

	if _, err := ParseSummaryResponse(`{"what_needs_to_be_done":"Only one field"}`, "id"); !errors.Is(err, ErrInvalidOutput) {
		t.Fatalf("expected ErrInvalidOutput for incomplete summary, got %v", err)
	}
}

func TestParseNLSearchFilter_RejectsUnsafeOrInvalidValues(t *testing.T) {
	valid := `{"search":"","status":"In Progress","priority":"High","assigned_to":"John","overdue":true,"sort_by":"urgency","sort_order":"asc","explanation":"Urgent tasks for John"}`
	filter, exp, err := ParseNLSearchFilter(valid)
	if err != nil {
		t.Fatalf("expected valid filter, got %v", err)
	}
	if filter.Status != "In Progress" || filter.SortBy != "urgency" || exp == "" {
		t.Fatalf("unexpected filter: %+v", filter)
	}

	unsafe := `{"search":"","status":"InvalidStatus","priority":"","assigned_to":"","overdue":null,"sort_by":"created_at","sort_order":"desc","explanation":"bad"}`
	if _, _, err := ParseNLSearchFilter(unsafe); !errors.Is(err, ErrInvalidOutput) {
		t.Fatalf("expected ErrInvalidOutput on invalid status, got %v", err)
	}
}
