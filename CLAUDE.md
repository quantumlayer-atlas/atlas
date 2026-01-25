# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build and Development Commands

```bash
# Run the server
make run                    # Starts on port 8080

# Build binary
make build                  # Output: bin/atlas

# Run tests
make test                   # All tests with verbose output
go test -v ./internal/atlas/policy/...   # Single package

# Linting and formatting
make lint                   # Requires golangci-lint
make fmt                    # Format code

# OpenAPI code generation
make openapi-gen            # Regenerate Go code from api/openapi.yaml
make openapi-validate       # Validate OpenAPI spec
make openapi-check          # Check if generated code is current

# CI (validates spec, checks generated code, tests, builds)
make ci

# UI (Next.js frontend in ui/)
cd ui && npm install && npm run dev   # Runs on port 3000
```

## Architecture Overview

ATLAS is a governance control plane for AI agents and voice assistants. It sits between untrusted external agents and sensitive backend systems.

**Critical Design Principle: AI is NOT used for policy decisions.** All allow/deny decisions are deterministic and rule-based. AI is only used for optional advisory briefs shown to human operators.

### Request Flow

1. Agent sends request to `/v1/agent/request` with API key
2. `handlers_agent.go` validates and creates workflow via `Orchestrator`
3. `policy.Engine` evaluates request type → deterministic decision (ALLOW, ALLOW_WITH_OBLIGATIONS, REQUIRE_HUMAN, DENY)
4. For MEDIUM risk: `veil.Transformer` sanitizes response (redacts merchant names, descriptions)
5. For HIGH risk: queued for human approval, optional AI brief generated
6. Audit events logged to append-only store with hash chain

### Key Components

| Package | Purpose |
|---------|---------|
| `internal/atlas/api/` | HTTP handlers, routing, OpenAPI adapter |
| `internal/atlas/policy/` | Deterministic Policy Decision Point (PDP) |
| `internal/atlas/veil/` | Privacy transformations (VEIL-lite) |
| `internal/atlas/workflow/` | Request lifecycle and state management |
| `internal/atlas/audit/` | Append-only audit ledger with hash chain |
| `internal/atlas/aiassist/` | Optional AI advisory briefs (non-authoritative) |
| `internal/atlas/bank/` | Bank adapter interface (mock or TrueLayer) |
| `internal/atlas/truelayer/` | TrueLayer OAuth and Data API client |

### Policy Rules (Deterministic)

Defined in `internal/atlas/policy/rules.go`:

| Input Type | Risk | Outcome |
|------------|------|---------|
| BALANCE_CHECK | LOW | ALLOW |
| TRANSACTIONS | MEDIUM | ALLOW_WITH_OBLIGATIONS (VEIL applied) |
| PAYMENT_INIT | HIGH | REQUIRE_HUMAN |
| Unknown | HIGH | DENY |

### OpenAPI-First Development

- **Spec**: `api/openapi.yaml` is the authoritative API contract
- **Generated code**: `internal/atlas/api/gen/openapi.gen.go` (DO NOT EDIT)
- After modifying `api/openapi.yaml`, run `make openapi-gen`
- `internal/atlas/api/openapi_adapter.go` adapts handlers to generated interface

### Configuration

Environment variables (see `.env.example`):
- `ATLAS_PORT` - Server port (default: 8080)
- `DEMO_AGENT_API_KEY` - API key for agents (default: demo_key_12345)
- `USE_TRUELAYER` - Enable real TrueLayer integration (default: false)
- `AIASSIST_ENABLED` - Enable AI advisory briefs (default: false)
- `AIASSIST_PROVIDER` - ollama, openai, azure_openai, or anthropic
