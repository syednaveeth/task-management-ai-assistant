# AI Design, Validation, and Development Notes

## 1. AI Provider & Model Configuration

- **Interface**: `ai.Provider` (`CompleteJSON(ctx, systemPrompt, userPrompt)`).
- **Implemented Adapters**:
  - `GeminiProvider` (`gemini-2.5-flash` via REST `generateContent` with `responseMimeType: "application/json"` and `x-goog-api-key` header)
  - `GroqProvider` (`llama-3.3-70b-versatile` via OpenAI-compatible `/chat/completions` with `response_format: {"type":"json_object"}`)
  - `OllamaProvider` (`llama3.2` via local `/api/chat` with `format: "json"`)
- **Graceful Degradation**: If an API key is missing, the network fails, or a request exceeds `AI_TIMEOUT_SECONDS` (default `10s`), `AIService` returns a transparent deterministic fallback payload with `"fallback": true` and a `warning` field—never masquerading as live LLM output.

## 2. Prompt Templates & Response Schemas

Prompt templates are stored separately from Go business logic in `backend/internal/ai/prompts/*.txt` and embedded at compile time:

1. **`suggest.txt`** -> Strict JSON `{ category, priority, complexity, suggested_effort, suggested_due_days, reason }`
2. **`summary.txt`** -> Strict JSON `{ what_needs_to_be_done, why_it_is_required, important_activities[], expected_outcome }`
3. **`search.txt`** -> Strict JSON `{ search, status, priority, assigned_to, overdue, sort_by, sort_order, explanation }`

## 3. Output Validation & Hallucination Prevention

- **Untrusted Output Policy**: Raw model output passes through `ExtractJSONObject` and `json.NewDecoder` with `DisallowUnknownFields()`.
- **Domain Allowlists**:
  - `priority` must match `Low | Medium | High | Critical`.
  - `complexity` must match `Low | Medium | High`.
  - `status` in search filters must match `"" | Open | In Progress | Completed`.
  - `sort_by` must match `created_at | due_date | urgency`.
- **Zero Raw SQL**: Natural language search never generates SQL. The validated `model.TaskFilter` struct is executed via parameterized `TaskRepository.List`, returning only genuine database records.
- **No Auto-Save**: In `TaskFormModal.tsx`, AI suggestions populate local React form draft state only after clicking **Accept Suggestions**; nothing hits PostgreSQL until the user submits the form.

## 4. AI-Assisted Development Notes

- **Representative Prompts Used**:
  1. Design a layered Go + PostgreSQL + React + TypeScript architecture with an isolated AI service layer and `Provider` interface.
  2. Implement parameterized `pgx` filters and safe `ORDER BY` enum switches without raw SQL concatenation.
  3. Build unit tests covering AI provider errors, invalid LLM JSON outputs, and non-auto-saving UI suggestion review.
- **Manual Review & Corrections Applied**:
  - **API Key Hygiene**: Moved Gemini's key from URL query parameters (`?key=...`) to the `x-goog-api-key` HTTP header so keys cannot accidentally surface in URL logs.
  - **NL Search Trap Fix**: Instructed the search prompt not to echo words like `"overdue"` into the text `search` field so `"Which tasks are overdue?"` filters on `overdue=true` rather than searching for the literal word `"overdue"` in task titles.
  - **Sandbox-Safe Provider Testing**: Switched HTTP provider tests to an in-memory `http.RoundTripper` so unit tests verify headers, URLs, JSON decoding, and HTTP 429 redaction reliably without requiring open TCP sockets.
- **With More Time**:
  - Add backend JWT authentication (password hashing + per-user task authorization on top of the `users` table), Redis rate limiting on `/api/ai/*`, and integration tests against an ephemeral PostgreSQL Testcontainer.
