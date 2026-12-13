# Task Management System with AI Assistant

A clean, full-stack Task Management System built with **Go**, **PostgreSQL**, **React + TypeScript + Tailwind CSS**, and a decoupled **AI Service Layer** supporting **Gemini**, **Groq**, and **Ollama** behind a single `Provider` interface, plus an optional **MCP stdio server**.

---

## Key Features

- **Core Task & User Management**: Create, view, edit, assign (backed by a normalized PostgreSQL `users` table with unique email support and `assigned_user_id` foreign key), update status inline (with confirmation dialog), delete (with confirmation dialog), debounced search, filter (`status`, `priority`, `assigned_to`, `overdue`), sort (`created_at`, `due_date`, `urgency`), and paginate tasks, plus searchable assignee selection and inline user creation (`GET/POST /api/users`).
- **Live Dashboard & Polished UI**: Real-time totals (Total, Open, In Progress, Completed, Overdue, and Tasks by Priority) computed directly in PostgreSQL, sticky desktop summary cards, and a custom `react-day-picker` due-date calendar.
- **Human-in-the-Loop AI Workflows**:
  1. **AI Classification & Priority Suggestion** (`POST /api/ai/suggest`): Suggests category, priority, complexity, effort/due date, and reasoning. Users explicitly **Accept** or **Reject** suggestions in the draft form—nothing is auto-saved.
  2. **AI Task Summary** (`POST /api/tasks/:id/ai-summary`): Generates a 4-part summary (*What needs to be done*, *Why it is required*, *Important activities*, *Expected outcome*) grounded strictly in the stored task.
  3. **Natural Language Search** (`POST /api/ai/search`): Translates plain English questions (e.g. *"Which tasks are overdue?"*) into a validated `TaskFilter` struct—**zero raw SQL generation**—blocks write/mutation commands (`422`), and returns real PostgreSQL records.
- **Resilience & Multi-Provider Fallback**: Request timeouts, strict JSON parsing, configurable multi-provider AI fallback chain (e.g. **Gemini → Groq → Ollama** via `AI_FALLBACK_PROVIDERS`), deterministic offline fallback payloads (`fallback: true`) when all LLMs are unavailable or unconfigured, and safe structured logging that never exposes API keys.
- **Optional MCP Server** (`backend/cmd/mcp`): Stdio JSON-RPC 2.0 server exposing `searchTasks` and `getTaskDetails`.

---

## Prerequisites

- **Go** `1.24+`
- **Node.js** `20+` & **npm**
- **PostgreSQL** `14+` (local Postgres, Docker, or hosted Postgres)
- An API key for **Gemini** (Google AI Studio free tier) or **Groq**, or a local **Ollama** instance *(optional for local testing; without a key, the app transparently runs in fallback mode with `fallback: true`)*.

---

## Setup & Execution

### 1. Configure Environment

```bash
cp .env.example .env
# or: cp backend/.env.example backend/.env
```

Update `DATABASE_URL` and your chosen AI provider settings in `.env`:

```env
AI_PROVIDER=gemini
AI_FALLBACK_PROVIDERS=groq
GEMINI_API_KEY=your_api_key_here
GEMINI_MODEL=gemini-2.5-flash

# Optional live backup provider (also auto-enabled when GROQ_API_KEY is set)
GROQ_API_KEY=your_groq_key_here
GROQ_MODEL=openai/gpt-oss-20b
```

*(To swap the primary provider to Groq or Ollama, change `AI_PROVIDER=groq` or `AI_PROVIDER=ollama` and set its corresponding key/URL—no Go code changes needed.)*

### 2. Create Database & Run SQL Migrations

Ensure PostgreSQL is running and create the database:

```bash
createdb task_assistant
```

Apply schema, sample seed data, and the `users` table (`migrations/001_create_tasks.sql`, `migrations/002_seed_tasks.sql`, `migrations/003_create_users.sql`, and `migrations/004_users_email_unique.sql`) using the included Go migration runner:

```bash
make migrate
# or: cd backend && go run ./cmd/migrate
```

### 3. Run the Backend Server

```bash
make run-backend
# or: cd backend && go run ./cmd/server
```

The API listens on `http://localhost:8080`. Health check: `GET http://localhost:8080/api/health`.

### 4. Run the Frontend App

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies `/api/*` requests to `http://localhost:8080`.

### 5. Run the Optional MCP Server

```bash
make run-mcp
# or: cd backend && go run ./cmd/mcp
```

---

## Running Tests

```bash
# Backend Go unit + handler + AI + MCP tests
make test-backend

# Frontend Vitest + React Testing Library tests
make test-frontend

# Run both
make test
```

---

## Documentation

- [docs/openapi.yaml](docs/openapi.yaml) — OpenAPI 3.0 specification for all endpoints.
- [docs/architecture.md](docs/architecture.md) — System architecture diagram, layered flow, swapping LLM providers, and MCP overview.
- [docs/ai-design.md](docs/ai-design.md) — Prompt templates, JSON schemas, validation, fallback behavior, and AI-assisted development notes.

---

## Security Practices & Known Limitations

- **Implemented Security Controls**:
  - Parameterized PostgreSQL queries (`pgxpool`) everywhere; zero string-concatenated or LLM-generated SQL.
  - Strict JSON body decoding (`DisallowUnknownFields`, 1 MiB request cap) and field-level validation (`422` / `400`).
  - Secrets read exclusively from environment variables; API keys passed via headers (`x-goog-api-key`, `Authorization: Bearer ...`) and omitted from logs/errors.
  - Untrusted LLM output is strictly parsed against exact schemas and domain allowlists before use.
- **Known Limitations (Scope Trade-offs)**:
  - **Authentication / RBAC**: Task assignees are stored in the PostgreSQL `users` table and linked via `tasks.assigned_user_id`, while the UI includes a frontend-validated workspace login screen. In production, add backend JWT/session auth middleware and scope task queries/mutations (`WHERE owner_id = $1` or role checks) in both REST handlers and MCP tools.
  - **Rate Limiting**: An in-memory or Redis per-IP/user rate limiter should be added in front of `/api/ai/*` endpoints in production to protect LLM quota.
