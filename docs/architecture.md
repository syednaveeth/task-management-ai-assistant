# Architecture & Design Overview

## 1. System Architecture Diagram

```mermaid
flowchart LR
    UI["React + TypeScript + Tailwind UI"] -->|"REST JSON (/api/*)"| MW["Middleware (Recover, CORS, Log)"]
    MW --> TH["TaskHandler"]
    MW --> UH["UserHandler"]
    MW --> AH["AIHandler"]

    TH --> TS["TaskService (Core CRUD & Validation)"]
    UH --> US["UserService (Assignable Users)"]
    AH --> AIS["AIService (Separate AI Service Layer)"]

    TS --> REPO["TaskRepository (pgxpool + Parameterized SQL)"]
    US --> UREPO["UserRepository (pgxpool + Parameterized SQL)"]
    AIS --> REPO
    AIS --> PROV["ai.Provider Interface"]

    PROV --> GEM["GeminiProvider"]
    PROV --> GROQ["GroqProvider"]
    PROV --> OLL["OllamaProvider"]

    REPO --> PG[("PostgreSQL (tasks, users)")]
    UREPO --> PG

    MCPClient["MCP Client / Agent"] -->|"JSON-RPC 2.0 (stdio)"| MCP["MCP Server (cmd/mcp)"]
    MCP --> REPO
```

## 2. Layered Backend Responsibilities

- **Handlers (`internal/handler/`)**: `TaskHandler`, `UserHandler` (`/api/users`), and `AIHandler` parse bounded HTTP JSON payloads (`DisallowUnknownFields`), map domain errors (`ValidationError`, `ErrNotFound`, `ErrConflict`, `ErrBadRequest`) to uniform JSON error envelopes, and return proper HTTP status codes (`200`, `201`, `204`, `400`, `404`, `409`, `422`, `500`).
- **Core Task & User Services (`internal/service/`)**: `TaskService` owns task validation, past due-date checks on creation, duplicate active task prevention, and dashboard orchestration; `UserService` manages assignable team members (`users` table). Both contain zero AI imports.
- **Separate AI Service Layer (`internal/service/ai_service.go`)**: Owns AI triage suggestions, task summaries, and natural language search orchestration, enforcing context timeouts, fallback handling, and safe logging.
- **Repositories (`internal/repository/`)**: `TaskRepository` (with `LEFT JOIN users` and `assigned_user_id` FK) and `UserRepository` use `pgxpool` and strictly parameterized SQL (`$1, $2...`). Sorting maps validated enums through a fixed `switch` statement to static `ORDER BY` clauses.
- **AI Infrastructure (`internal/ai/`)**: Isolates LLM provider HTTP calls, embedded `.txt` prompt templates (`//go:embed`), strict JSON output parsing, and deterministic fallbacks.

## 3. Swapping or Adding a Second LLM Provider

Because `AIService` depends strictly on `ai.Provider`:

```go
type Provider interface {
    Name() string
    CompleteJSON(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}
```

1. **Runtime swap (zero code change)**: Set `AI_PROVIDER=groq` (or `ollama` or `gemini`) in `.env` and supply its key/URL.
2. **Adding a new provider (e.g., Anthropic or OpenAI)**:
   - Implement `Name()` and `CompleteJSON(ctx, systemPrompt, userPrompt)` in `backend/internal/ai/providers/<name>.go`.
   - Register the new `case "<name>":` in `ai.NewProvider` inside `backend/internal/ai/provider.go`.
   - Zero edits to `AIService`, `TaskService`, handlers, or prompts are required.

## 4. MCP Integration (`backend/cmd/mcp` & `backend/internal/mcp`)

- **What the MCP Server Does**: Runs over stdio JSON-RPC 2.0 and exposes two read-only tools backed by `TaskRepository`:
  - `searchTasks` (filters by `search`, `status`, `priority`, `assigned_to`, `overdue`, `page_size`)
  - `getTaskDetails` (fetches a single task by validated UUID)
- **What the MCP Client Does**: Connects via stdio, sends `initialize`, discovers tools via `tools/list`, and invokes tools via `tools/call`.
- **Tool Discovery & Invocation**: `tools/list` returns each tool's name, description, and JSON `inputSchema`; the client/LLM inspects user intent and invokes the matching tool when structured task lookup is needed.
- **Access Control**: Both tools are strictly read-only (`TaskRepository.List` and `GetByID`), enforce UUID and enum filter validation (`model.NormalizeAndValidateFilter`), and execute only parameterized queries. In a multi-user deployment, user identity claims from the session would be passed into repository queries to scope accessible rows.
