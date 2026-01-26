# QuantumLayer ATLAS

**Governance for Autonomous Systems**

ATLAS is a governance and control plane for AI agents, voice assistants, and autonomous systems. It sits between untrusted external agents and sensitive backend systems, enforcing deterministic policy gates, privacy transformations, human-in-the-loop approval workflows, and complete audit trails.

---

## Where is the AI in ATLAS?

**IMPORTANT: ATLAS is NOT an "AI decides" system.**

| Component | Role of AI |
|-----------|------------|
| **Policy Decision Point (PDP)** | ❌ No AI. Decisions are deterministic and rule-based. |
| **Risk Classification** | ❌ No AI. Risk levels are determined by action type. |
| **Intent Parsing (optional)** | ⚠️ AI may assist (future). Non-authoritative. |
| **Response Summarization (optional)** | ⚠️ AI may assist (future). Non-authoritative. |
| **Human Approval Briefs (optional)** | ⚠️ AI may assist. **ADVISORY ONLY**. Does not affect decisions. |
| **Final Allow/Deny/Escalate** | ❌ No AI. Always deterministic policy rules. |

**Key Principle:** AI is optional and non-authoritative. Policy decisions are deterministic. AI can only assist in parsing, summarization, and providing advisory briefs. AI never has final authority.

The current implementation has **optional AI assistance** for human approval briefs only. All policy decisions are made by explicit rules that can be tested, audited, and explained.

---

## Quick Start

### Prerequisites

- Go 1.22+
- Make (optional)

### Run the Server

```bash
# Clone the repository (if not already done)
cd /home/satish/quantumlayer-atlas

# Install dependencies
go mod download

# Run the server
go run cmd/server/main.go

# Or use make
make run
```

The server starts on port 8080 by default.

### Verify it's Running

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

---

## Docker Quick Start

Run both backend and UI with Docker Compose:

```bash
# Build and start containers
docker compose up --build -d

# Verify services
curl http://localhost:8080/health  # API
open http://localhost:3000         # UI
```

**Environment Variables:**

Create a `.env` file with your configuration:

```bash
# TrueLayer (required for real Open Banking data)
USE_TRUELAYER=true
TRUELAYER_CLIENT_ID=sandbox-your-client-id
TRUELAYER_CLIENT_SECRET=your-secret
TRUELAYER_ENV=sandbox
TRUELAYER_REDIRECT_URI=https://your-callback-url/v1/truelayer/auth/callback

# Optional: AI Assist
AIASSIST_ENABLED=false
```

**Makefile targets:**

```bash
make docker-build    # Build images
make docker-up       # Start containers
make docker-down     # Stop containers
make docker-logs     # View logs
make docker-restart  # Rebuild and restart
```

**Note:** For TrueLayer OAuth to work, the redirect URI must be HTTPS. For local development, use [ngrok](https://ngrok.com) or deploy to a cloud provider. See [Azure Container Apps deployment](docs/azure-container-apps.md).

---

## Example API Calls

### 1. Balance Check (LOW Risk → Immediate Allow)

```bash
curl -X POST http://localhost:8080/v1/agent/request \
  -H "Content-Type: application/json" \
  -H "X-API-Key: demo_key_12345" \
  -d '{
    "agent_id": "Siri_iOS",
    "customer_ref": "cust_demo_001",
    "input": {
      "type": "BALANCE_CHECK",
      "params": {}
    }
  }'
```

**Expected Response:**
```json
{
  "correlation_id": "corr_...",
  "status": "COMPLETED",
  "decision": {
    "risk": "LOW",
    "policy_outcome": "ALLOW"
  },
  "result": {
    "type": "BALANCE",
    "data": {
      "current": 1234.56,
      "available": 1200.00,
      "currency": "GBP"
    }
  }
}
```

### 2. Transaction History (MEDIUM Risk → Allow with VEIL)

```bash
curl -X POST http://localhost:8080/v1/agent/request \
  -H "Content-Type: application/json" \
  -H "X-API-Key: demo_key_12345" \
  -d '{
    "agent_id": "Alexa",
    "customer_ref": "cust_demo_001",
    "input": {
      "type": "TRANSACTIONS",
      "params": {
        "days": 30
      }
    }
  }'
```

**Expected Response:**
```json
{
  "correlation_id": "corr_...",
  "status": "COMPLETED",
  "decision": {
    "risk": "MEDIUM",
    "policy_outcome": "ALLOW_WITH_OBLIGATIONS",
    "obligations": ["SANITIZE_TRANSACTIONS", "MINIMIZE_FIELDS"]
  },
  "result": {
    "type": "TRANSACTIONS_SUMMARY",
    "data": {
      "period": "last_30_days",
      "total_in": 2500.00,
      "total_out": -1823.45,
      "transaction_count": 45,
      "by_category": [...]
    }
  }
}
```

Note: VEIL-lite has sanitized the response. Merchant names, descriptions, and references are NOT included.

### 3. Payment Initiation (HIGH Risk → Requires Human Approval)

```bash
curl -X POST http://localhost:8080/v1/agent/request \
  -H "Content-Type: application/json" \
  -H "X-API-Key: demo_key_12345" \
  -d '{
    "agent_id": "Siri_iOS",
    "customer_ref": "cust_demo_001",
    "input": {
      "type": "PAYMENT_INIT",
      "params": {
        "amount_gbp": 50.00,
        "currency": "GBP",
        "to_account_hint": "demo-beneficiary-1"
      }
    }
  }'
```

**Expected Response:**
```json
{
  "correlation_id": "corr_abc123...",
  "status": "PENDING_HUMAN_APPROVAL",
  "decision": {
    "risk": "HIGH",
    "policy_outcome": "REQUIRE_HUMAN"
  },
  "next": {
    "human_approval_url": "/v1/human/requests/corr_abc123..."
  }
}
```

### 4. View Pending Approvals

```bash
curl http://localhost:8080/v1/human/requests
```

### 5. Approve the Payment

```bash
curl -X POST http://localhost:8080/v1/human/requests/{correlation_id}/decision \
  -H "Content-Type: application/json" \
  -d '{
    "decision": "APPROVE",
    "human_id": "rm_demo_01",
    "reason": "Customer confirmed via phone"
  }'
```

### 6. Query Audit Events

```bash
# All events for a correlation ID
curl "http://localhost:8080/v1/audit/events?correlation_id=corr_abc123"

# Export as JSON
curl "http://localhost:8080/v1/audit/export?format=json" -o audit.json

# Export as CSV
curl "http://localhost:8080/v1/audit/export?format=csv" -o audit.csv
```

### 7. TrueLayer Bank Connection

ATLAS integrates with TrueLayer for Open Banking data access. The integration supports:
- OAuth 2.0 with PKCE for secure authorization
- Token management with automatic refresh
- Real-time balance and transaction retrieval

```bash
# Start OAuth flow (redirects to TrueLayer Connect)
# Opens TrueLayer's UI where customer can select their bank
curl "http://localhost:8080/v1/truelayer/auth/start?customer_ref=cust_demo_001"

# After callback, check connection status
curl "http://localhost:8080/v1/truelayer/status?customer_ref=cust_demo_001"
```

**Expected Status Response (Connected):**
```json
{
  "customer_ref": "cust_demo_001",
  "status": "CONNECTED",
  "connected_at": "2025-02-15T10:30:00Z",
  "expires_at": "2025-02-15T11:30:00Z",
  "scopes": ["accounts", "balance", "transactions"],
  "provider": "truelayer"
}
```

**Note:** By default, ATLAS uses a mock bank adapter for demo purposes. To use real TrueLayer data:
1. Register for TrueLayer Sandbox at https://console.truelayer.com
2. Configure credentials in `.env`
3. Set `USE_TRUELAYER=true`

### 8. TrueLayer Sandbox Demo (Real Open Banking Data)

ATLAS can be configured to use **real TrueLayer Sandbox data** instead of mock data. This provides an authentic Open Banking experience for demos.

#### Prerequisites

1. **TrueLayer Sandbox Account** - Register at https://console.truelayer.com
2. **Sandbox Credentials** - Create an application in the sandbox environment

#### Environment Setup

Create a `.env` file with your TrueLayer credentials:

```bash
# .env
USE_TRUELAYER=true                        # REQUIRED: Enables real TrueLayer mode
TRUELAYER_CLIENT_ID=sandbox-yourapp-xxxxx  # Your TrueLayer client ID
TRUELAYER_CLIENT_SECRET=your-secret-here   # Your TrueLayer client secret
TRUELAYER_ENV=sandbox                      # Use 'sandbox' for demos
TRUELAYER_REDIRECT_URI=http://localhost:8080/v1/truelayer/auth/callback
```

#### Start ATLAS with TrueLayer

```bash
# Backend will validate credentials and fail-fast if missing
make run

# You should see in logs:
# Bank Provider: TrueLayer Sandbox
# Mode: REAL Open Banking Data
```

#### Demo Flow

1. **Start Backend & UI**
   ```bash
   # Terminal 1
   make run

   # Terminal 2
   cd ui && npm run dev
   ```

2. **Open Demo Console** - Navigate to http://localhost:3000/demo

3. **Connect Bank Account**
   - Click "Connect Bank" button
   - TrueLayer redirects to sandbox bank selection
   - Use sandbox credentials: **john** / **doe**
   - Complete authorization

4. **Run Agent Actions**
   - After connecting, action buttons become active
   - Results show "Source: TrueLayer Sandbox (Open Banking)"
   - All data comes from TrueLayer's simulated bank accounts

5. **View Audit Trail**
   - Navigate to /demo/audit
   - All events include `bank_provider: truelayer` and `bank_environment: sandbox`

#### Connection Requirements

When `USE_TRUELAYER=true`:
- **Actions are blocked** until a bank connection is established
- The UI shows a prominent "Bank Connection Required" banner
- Action buttons are disabled until connected
- API returns HTTP 409 if connection is missing:

```json
{
  "error": {
    "code": "BANK_NOT_CONNECTED",
    "message": "No bank account connected via TrueLayer. Please connect your bank first."
  }
}
```

#### Validation

ATLAS validates your setup at startup:
- If `USE_TRUELAYER=true` but credentials are missing, **server will not start**
- Clear error message indicates which variables are missing

#### Mock Mode (Default)

When `USE_TRUELAYER=false` (default):
- Uses simulated mock data
- No bank connection required
- Results show "Source: Mock Data (Simulated)"
- Great for development and quick testing

---

### 9. AI-Assisted Approval Briefs (Optional)

When human approval is required, ATLAS can optionally generate an AI brief to help the operator understand the context. **This is ADVISORY ONLY - it does not affect policy decisions.**

#### Sovereign vs Commercial LLM Modes

ATLAS supports both **sovereign** (on-premises) and **commercial** (cloud) LLM providers:

| Mode | Provider | Data Location | Use Case |
|------|----------|---------------|----------|
| **Sovereign** | Ollama | On-premises | Data never leaves your infrastructure |
| **Commercial** | OpenAI | Cloud | Easy setup, no infrastructure needed |
| **Commercial** | Azure OpenAI | Azure | Enterprise compliance, VNet integration |
| **Commercial** | Anthropic | Cloud | Alternative commercial option |

#### Enable AI Briefs

```bash
# Sovereign: Local Ollama (recommended for data-sensitive deployments)
AIASSIST_ENABLED=true \
AIASSIST_PROVIDER=ollama \
AIASSIST_MODEL=llama3.2 \
make run

# Commercial: OpenAI
AIASSIST_ENABLED=true \
AIASSIST_PROVIDER=openai \
AIASSIST_MODEL=gpt-4o-mini \
AIASSIST_OPENAI_API_KEY=sk-... \
make run

# Commercial: Azure OpenAI (enterprise)
AIASSIST_ENABLED=true \
AIASSIST_PROVIDER=azure_openai \
AIASSIST_MODEL=gpt-4o \
AIASSIST_AZURE_ENDPOINT=https://your-resource.openai.azure.com \
AIASSIST_AZURE_API_KEY=your-key \
AIASSIST_AZURE_DEPLOYMENT=your-deployment \
make run
```

#### API Response with AI Brief

When a payment requires approval, the human operator endpoint includes `ai_brief` and `ai_brief_meta`:

```bash
curl http://localhost:8080/v1/human/requests/{correlation_id}
```

**Response:**
```json
{
  "correlation_id": "corr_abc123...",
  "agent_id": "Siri_iOS",
  "action": "PAYMENT_INIT",
  "risk_level": "HIGH",
  "ai_brief": "Payment request for £50.00 from voice assistant Siri_iOS. Requires human approval per HIGH risk policy.",
  "ai_brief_meta": {
    "provider": "azure_openai",
    "model": "gpt-4o",
    "latency_ms": 842
  }
}
```

#### Runtime Toggle (Demo Feature)

AI Assist can be toggled ON/OFF at runtime without restarting the server. This is useful for demos to show behavior with and without AI assistance.

**Via Makefile:**
```bash
# Enable AI Assist
make ai-on

# Disable AI Assist
make ai-off

# Check current status
make ai-status
```

**Via API:**
```bash
# Get current status
curl http://localhost:8080/v1/admin/ai/mode

# Enable
curl -X POST http://localhost:8080/v1/admin/ai/mode \
  -H "Content-Type: application/json" \
  -d '{"enabled": true}'

# Disable
curl -X POST http://localhost:8080/v1/admin/ai/mode \
  -H "Content-Type: application/json" \
  -d '{"enabled": false}'
```

**Via UI:**
- The dashboard shows an "AI Assist" toggle in the status cards
- Toggle ON/OFF instantly with visual feedback
- Badge shows "On-Prem" (sovereign) or "Cloud" (commercial) based on provider

When AI Assist is OFF:
- Pending approval requests show "AI brief not generated — AI Assist is OFF"
- The `ai_brief_meta.disabled_reason` field is set to `"AI_DISABLED"`
- Policy decisions are unaffected (AI is always ADVISORY ONLY)

#### Per-Request AI Override

Individual requests can override the global AI Assist setting using the `X-ATLAS-AI` header. This is useful for testing or when specific requests need different behavior.

**Header values:**
- `on` or `true` or `1`: Force enable AI for this request
- `off` or `false` or `0`: Force disable AI for this request
- Absent: Inherit global setting

**Example:**
```bash
# Force AI ON for this request (even if globally OFF)
curl -X POST http://localhost:8080/v1/agent/request \
  -H "Content-Type: application/json" \
  -H "X-API-Key: demo_key_12345" \
  -H "X-ATLAS-AI: on" \
  -d '{
    "agent_id": "Siri_iOS",
    "customer_ref": "cust_demo_001",
    "input": {"type": "PAYMENT_INIT", "params": {"amount_gbp": 50.00}}
  }'

# Force AI OFF for this request (even if globally ON)
curl -X POST http://localhost:8080/v1/agent/request \
  -H "X-ATLAS-AI: off" \
  ...
```

**Via UI:**
- The dashboard shows an "AI for next action" dropdown
- Options: Inherit (global setting) | Force ON | Force OFF
- The response shows "AI: ON" or "AI: OFF" for HIGH risk actions

**CRITICAL:** Per-request override affects ONLY AI brief generation. It NEVER affects policy decisions — policy decisions are always deterministic.

#### Key Points

- **ADVISORY ONLY** - AI briefs never affect policy decisions; humans decide
- **Fail-open** - If AI is disabled or fails, approval flow continues normally
- **Runtime toggle** - Enable/disable at runtime via API or UI
- **Privacy-safe** - Only hashed/redacted context sent to AI (no raw PII)
- **Strict timeout** - Default 4 seconds, max 5 seconds; never blocks workflow
- **Audit trail** - All AI brief generation and mode changes are logged

---

## Web UI

ATLAS includes a polished Next.js web interface for demo purposes.

### Quick Start (UI)

```bash
# Terminal 1: Start the backend
cd /home/satish/quantumlayer-atlas
make run

# Terminal 2: Start the UI
cd /home/satish/quantumlayer-atlas/ui
npm install
npm run dev
```

The UI runs at **http://localhost:3000** and connects to the backend at port 8080.

### UI Pages

| Page | URL | Description |
|------|-----|-------------|
| **Dashboard** | `/` | System status, agent actions, demo checklist |
| **Approvals** | `/approvals` | Review and approve HIGH risk actions (HITL) |
| **Audit** | `/audit` | View event timeline with hash chain |
| **Connect** | `/connect` | TrueLayer sandbox bank connection |

### UI Configuration

Copy the example env file:

```bash
cd ui
cp .env.local.example .env.local
```

| Variable | Default | Description |
|----------|---------|-------------|
| `NEXT_PUBLIC_API_BASE_URL` | http://localhost:8080 | Backend API URL |
| `NEXT_PUBLIC_DEMO_API_KEY` | demo_key_12345 | API key for agent requests |

### Demo Flow

1. **Start Backend & UI** - Follow quick start above
2. **Connect Bank** - Go to `/connect`, click "Connect Bank Account"
3. **Use sandbox credentials** - username: `john`, password: `doe`
4. **Run Agent Actions** - On Dashboard, click Balance/Transactions/Payment
5. **Review Approvals** - Payment creates pending approval at `/approvals`
6. **Toggle AI Assist** - Use the toggle switch in dashboard status cards
7. **View Audit Trail** - Check event timeline at `/audit`

**AI Assist Demo Steps:**
1. Ensure `AIASSIST_ENABLED=true` in your `.env` (with a configured provider)
2. Start backend with `make run` and UI with `make ui`
3. Toggle AI Assist ON in the dashboard
4. Initiate a payment (HIGH risk action)
5. Navigate to `/demo/approvals` and view the AI-generated brief
6. Toggle AI Assist OFF and initiate another payment
7. View the approval - notice "AI brief not generated" message
8. Check audit trail - see `AI_MODE_CHANGED` events

### Running Both with Make

```bash
# Add to Makefile if needed:
make run       # Backend only
make ui        # UI only (npm run dev in ui/)
make run-all   # Both (requires tmux or separate terminals)
```

---

## Project Structure

```
/home/satish/quantumlayer-atlas/
├── api/
│   ├── openapi.yaml             # OpenAPI 3.0 spec (authoritative)
│   └── oapi-codegen.yaml        # Code generation config
├── ui/                          # Next.js Web UI
│   ├── app/                     # App Router pages
│   │   ├── page.tsx             # Dashboard
│   │   ├── approvals/           # HITL approval interface
│   │   ├── audit/               # Audit trail viewer
│   │   └── connect/             # TrueLayer connection
│   ├── components/              # React components
│   ├── lib/                     # API client, types, utils
│   └── package.json
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── internal/
│   └── atlas/
│       ├── api/                 # HTTP handlers
│       │   ├── router.go
│       │   ├── handlers_agent.go
│       │   ├── handlers_human.go
│       │   ├── handlers_audit.go
│       │   ├── handlers_truelayer_auth.go
│       │   ├── openapi_adapter.go  # Adapts handlers to OpenAPI interface
│       │   ├── swagger.go          # Optional Swagger UI
│       │   └── gen/                # Generated code (DO NOT EDIT)
│       │       └── openapi.gen.go
│       ├── domain/              # Core types
│       │   ├── types.go
│       │   └── validate.go
│       ├── policy/              # Deterministic PDP
│       │   ├── engine.go
│       │   ├── rules.go
│       │   └── engine_test.go
│       ├── veil/                # Privacy transformations
│       │   ├── veil.go
│       │   └── veil_test.go
│       ├── workflow/            # Request lifecycle
│       │   ├── orchestrator.go
│       │   └── state.go
│       ├── audit/               # Append-only ledger
│       │   ├── store.go
│       │   ├── export.go
│       │   └── store_test.go
│       ├── aiassist/            # AI advisory briefs (optional)
│       │   ├── brief.go         # BriefGenerator interface
│       │   ├── noop.go          # No-op implementation
│       │   ├── llm.go           # LLM implementation (ollama/openai/anthropic)
│       │   └── factory.go       # Config and factory
│       ├── bank/                # Banking adapter
│       │   ├── adapter.go       # Adapter interface
│       │   ├── mock.go          # Mock adapter for demos
│       │   └── truelayer.go     # TrueLayer adapter
│       ├── truelayer/           # TrueLayer Open Banking integration
│       │   ├── oauth.go         # OAuth 2.0 + PKCE flow
│       │   ├── store.go         # State and token storage
│       │   └── client.go        # TrueLayer Data API client
│       └── util/                # Utilities
│           ├── ids.go
│           ├── time.go
│           └── csv.go
├── docs/                        # Documentation
│   ├── 00-overview.md
│   ├── 01-pack-1-grand-vision.md
│   └── ...
├── go.mod
├── Makefile
├── .env.example
└── README.md
```

---

## Policy Rules (Deterministic)

| Input Type | Risk Level | Outcome | Obligations |
|------------|------------|---------|-------------|
| `BALANCE_CHECK` | LOW | ALLOW | None |
| `TRANSACTIONS` | MEDIUM | ALLOW_WITH_OBLIGATIONS | SANITIZE_TRANSACTIONS, MINIMIZE_FIELDS |
| `PAYMENT_INIT` | HIGH | REQUIRE_HUMAN | None |
| Unknown | HIGH | DENY | None |

These rules are defined in `internal/atlas/policy/rules.go` and are **completely deterministic**.

---

## OpenAPI Specification

The API is defined using an **OpenAPI 3.0 specification** which serves as the authoritative contract for the API.

### OpenAPI Files

- **Spec**: `api/openapi.yaml` - The authoritative API specification
- **Config**: `api/oapi-codegen.yaml` - Code generation configuration
- **Generated**: `internal/atlas/api/gen/openapi.gen.go` - Generated Go types and interfaces

### Regenerate Code

After modifying `api/openapi.yaml`, regenerate the Go code:

```bash
# Generate Go types and server interface
make openapi-gen

# Validate the OpenAPI spec
make openapi-validate

# Check if generated code is up-to-date (useful in CI)
make openapi-check
```

### Swagger UI (Development Only)

To enable Swagger UI for interactive API exploration:

```bash
# Set environment variable and run server
ATLAS_SWAGGER_ENABLED=true make run

# Then open http://localhost:8080/swagger in your browser
```

**Note**: Swagger UI is disabled by default and should NOT be enabled in production.

### CI Integration

The `make ci` target validates the OpenAPI spec, checks if generated code is up-to-date, runs tests, and builds the binary:

```bash
make ci
```

---

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run specific package tests
go test -v ./internal/atlas/policy/...
go test -v ./internal/atlas/veil/...
go test -v ./internal/atlas/audit/...
go test -v ./internal/atlas/truelayer/...
go test -v ./internal/atlas/bank/...
```

---

## Configuration

Copy `.env.example` to `.env` and configure:

```bash
cp .env.example .env
```

| Variable | Default | Description |
|----------|---------|-------------|
| `ATLAS_PORT` | 8080 | Server port |
| `ATLAS_ENV` | development | Environment |
| `DEMO_AGENT_API_KEY` | demo_key_12345 | API key for agents |
| `ATLAS_SWAGGER_ENABLED` | false | Enable Swagger UI at /swagger (dev only) |
| `TRUELAYER_CLIENT_ID` | - | TrueLayer client ID (from console.truelayer.com) |
| `TRUELAYER_CLIENT_SECRET` | - | TrueLayer client secret |
| `TRUELAYER_REDIRECT_URI` | http://localhost:8080/v1/truelayer/auth/callback | OAuth callback URL |
| `TRUELAYER_ENV` | sandbox | `sandbox` or `production` |
| `TRUELAYER_SCOPES` | accounts balance transactions | OAuth scopes to request |
| `USE_TRUELAYER` | false | Use TrueLayer for bank data (vs mock adapter) |
| `AIASSIST_ENABLED` | false | Enable AI-generated approval briefs (ADVISORY ONLY) |
| `AIASSIST_PROVIDER` | ollama | AI provider: `ollama`, `openai`, `azure_openai`, or `anthropic` |
| `AIASSIST_MODEL` | llama3.2 | Model name |
| `AIASSIST_TIMEOUT_MS` | 4000 | Timeout for AI API calls (3000-5000ms) |
| `AIASSIST_OLLAMA_BASE_URL` | http://localhost:11434 | Ollama API base URL |
| `AIASSIST_OPENAI_API_KEY` | - | OpenAI API key |
| `AIASSIST_AZURE_ENDPOINT` | - | Azure OpenAI endpoint URL |
| `AIASSIST_AZURE_API_KEY` | - | Azure OpenAI API key |
| `AIASSIST_AZURE_DEPLOYMENT` | - | Azure OpenAI deployment name |
| `AIASSIST_AZURE_API_VERSION` | 2024-02-15-preview | Azure OpenAI API version |

---

## Azure Deployment

Deploy ATLAS to Azure Container Apps for production use with stable HTTPS endpoints:

```bash
# Quick deploy (after configuring variables)
./deploy-azure.sh
```

**Key benefits:**
- Stable HTTPS URLs for TrueLayer OAuth callbacks
- Auto-scaling based on traffic
- Managed infrastructure

**See:** [Azure Container Apps Deployment Guide](docs/azure-container-apps.md)

**Note:** Tokens are stored in-memory for this PoC. If the API container restarts, users will need to reconnect their bank accounts. For production, implement persistent token storage.

### Demo Mode: Single Replica Constraint

**IMPORTANT:** ATLAS demo mode uses in-memory state for the global AI toggle (`atomic.Bool`). This state is **NOT shared across replicas**.

If you deploy with multiple replicas, the AI toggle may appear inconsistent between requests (each replica has its own toggle state).

**For demos, pin to a single replica:**

```bash
# Azure Container Apps - set max replicas to 1
az containerapp update \
  --name atlas-api \
  --resource-group atlas-demo-rg \
  --max-replicas 1 \
  --min-replicas 1
```

At startup, ATLAS logs a warning about this limitation:

```
WARN  ================================================
WARN  DEMO MODE SCALING NOTICE
WARN  ================================================
WARN  Global AI toggle uses in-memory state (atomic.Bool).
WARN  If replicas > 1, the global AI toggle may appear inconsistent across instances.
WARN  For demo deployments, set: az containerapp update --max-replicas 1
WARN  ================================================
```

**Instance ID for Debugging:**

Each server instance has a unique `instance_id` returned in API responses:

```bash
# Check which instance you're hitting
curl http://your-api.azurecontainerapps.io/health
# {"status":"ok","instance_id":"atlas-api-abc123"}

# AI mode also includes instance_id
curl http://your-api.azurecontainerapps.io/v1/admin/ai/mode
# {"enabled":true,"provider":"azure_openai","model":"gpt-4.1","mode_label":"Azure OpenAI (gpt-4.1)","instance_id":"atlas-api-abc123"}
```

If the `instance_id` changes between requests, you're hitting different replicas.

**For production:** Implement persistent state storage (e.g., Redis, Azure Cache for Redis) to share toggle state across replicas.

---

## Documentation

Full documentation is available in the `docs/` folder:

- [Overview](docs/00-overview.md) - Document index
- [Pack 1: Grand Vision](docs/01-pack-1-grand-vision.md) - Why ATLAS exists
- [Pack 2: Reference Architecture](docs/02-pack-2-reference-architecture.md) - Technical architecture
- [Pack 3: Banking PoC](docs/03-pack-3-banking-poc-truelayer.md) - Demo specification
- [API Spec](docs/05-api-spec.md) - Complete API documentation
- [Policy Engine](docs/07-policy-engine.md) - Policy rules documentation
- [VEIL-lite](docs/08-veil-lite.md) - Privacy transformations
- [Azure Container Apps](docs/azure-container-apps.md) - Cloud deployment guide

---

## Development

```bash
# Format code
make fmt

# Run linter (requires golangci-lint)
make lint

# Build binary
make build

# Clean build artifacts
make clean
```

---

## License

Proprietary - QuantumLayer

---

## Key Reminders

1. **Agent input is UNTRUSTED** - Always validate
2. **Policy decisions are DETERMINISTIC** - No AI in the decision path
3. **Privacy-before-intelligence** - VEIL transforms data before external access
4. **Human-in-the-loop** - HIGH risk actions require human approval
5. **Audit everything** - Append-only ledger with hash chain
