# Pack 2: Reference Architecture

## QuantumLayer ATLAS — Technical Architecture

---

## Overview

This document describes the technical architecture of ATLAS, QuantumLayer's governance layer for autonomous systems. It covers component design, trust boundaries, data flows, deployment models, and key invariants.

**Prerequisite:** [Pack 1: Grand Vision](./01-pack-1-grand-vision.md)

---

## Architecture Principles

### Core Invariants

These invariants are non-negotiable and enforced by design:

| Invariant | Description |
|-----------|-------------|
| **Policy-before-execution** | No action reaches backend systems without passing through the Policy Decision Point |
| **Privacy-before-intelligence** | Sensitive data is transformed by VEIL-lite before being returned to untrusted agents |
| **No direct agent-to-core access** | Agents never connect directly to banking/core systems; all access is mediated |
| **Append-only audit** | The Audit Ledger is immutable; records can only be added, never modified or deleted |
| **Human authority** | High-risk actions require explicit human approval; automation cannot bypass this gate |

### Trust Boundaries

```
┌─────────────────────────────────────────────────────────────────────┐
│                        UNTRUSTED ZONE                                │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                  │
│  │   Siri      │  │   Alexa     │  │ Third-party │                  │
│  │   Agent     │  │   Agent     │  │   Agent     │                  │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘                  │
└─────────┼────────────────┼────────────────┼─────────────────────────┘
          │                │                │
          ▼                ▼                ▼
══════════════════════════════════════════════════════════════════════
                      TRUST BOUNDARY (TLS + AuthN)
══════════════════════════════════════════════════════════════════════
          │
          ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      ATLAS GOVERNANCE ZONE                           │
│                                                                      │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │                    Agent Gateway                             │    │
│  │            (AuthN, Rate Limit, Request Validation)           │    │
│  └─────────────────────────┬───────────────────────────────────┘    │
│                            │                                         │
│  ┌─────────────────────────▼───────────────────────────────────┐    │
│  │              Risk Classifier / Intent Extractor              │    │
│  │               (Deterministic rule matching)                  │    │
│  └─────────────────────────┬───────────────────────────────────┘    │
│                            │                                         │
│  ┌─────────────────────────▼───────────────────────────────────┐    │
│  │              Policy Decision Point (PDP)                     │    │
│  │         (ALLOW / ALLOW_WITH_OBLIGATIONS / DENY / ESCALATE)   │    │
│  └───────────┬─────────────┬─────────────┬─────────────────────┘    │
│              │             │             │                           │
│      ┌───────▼───┐ ┌───────▼───┐ ┌───────▼───┐                      │
│      │  VEIL-    │ │  Workflow │ │   HITL    │                      │
│      │  lite     │ │  Orch.    │ │  Manager  │                      │
│      │ (Privacy) │ │  (State)  │ │ (Approval)│                      │
│      └───────────┘ └───────────┘ └───────────┘                      │
│                            │                                         │
│  ┌─────────────────────────▼───────────────────────────────────┐    │
│  │                   Adapter Layer                              │    │
│  │              (TrueLayer, Core Banking, etc.)                 │    │
│  └─────────────────────────┬───────────────────────────────────┘    │
│                            │                                         │
│  ┌─────────────────────────┴───────────────────────────────────┐    │
│  │                    Audit Ledger                              │    │
│  │              (Append-only, Signed, Exportable)               │    │
│  └─────────────────────────────────────────────────────────────┘    │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
          │
══════════════════════════════════════════════════════════════════════
                      TRUST BOUNDARY (mTLS + Network Isolation)
══════════════════════════════════════════════════════════════════════
          │
          ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      TRUSTED ZONE (Bank-Controlled)                  │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                  │
│  │   Core      │  │   Payment   │  │   Customer  │                  │
│  │   Banking   │  │   Rails     │  │   Data      │                  │
│  └─────────────┘  └─────────────┘  └─────────────┘                  │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Component Architecture

### Layer 1: Agent Gateway

**Purpose:** Single entry point for all agent requests. Authenticates, validates, and rate-limits before processing.

| Responsibility | Implementation |
|----------------|----------------|
| Authentication | API key or OAuth bearer token validation |
| Agent identification | Extract `agent_id` from credentials |
| Request validation | Schema validation against OpenAPI spec |
| Rate limiting | Token bucket per agent_id |
| Correlation ID | Generate UUID if not provided |
| Request logging | Log to Audit Ledger (ingress event) |

**Endpoints exposed:**
- `POST /v1/agent/request` — Submit action request
- Health/ready probes

**Does NOT:**
- Make policy decisions
- Access backend systems
- Transform response data

---

### Layer 2: Risk Classifier / Intent Extractor

**Purpose:** Parse the agent request and classify the intended action. Deterministic, rule-based matching.

| Input | Output |
|-------|--------|
| Raw request body | `Intent` object with action type, parameters, risk level |

**Classification rules** (see [Policy Engine](./07-policy-engine.md) for full spec):

| Action Pattern | Intent Type | Base Risk |
|----------------|-------------|-----------|
| `balance.*`, `get_balance` | `BALANCE_CHECK` | LOW |
| `transactions.*`, `get_transactions` | `TRANSACTION_HISTORY` | MEDIUM |
| `payment.*`, `transfer.*`, `pay` | `PAYMENT_INITIATION` | HIGH |

**Design notes:**
- No ML/LLM in classification path — deterministic pattern matching only
- Unknown intents default to HIGH risk
- Ambiguous requests are rejected with `INVALID_INTENT` error

---

### Layer 3: Policy Decision Point (PDP)

**Purpose:** Core decision engine. Applies policy rules to classified intent and produces a decision.

**Inputs:**
- `Intent` (from classifier)
- `agent_id` (from gateway)
- `customer_ref` (from request)
- Policy ruleset

**Outputs:**
- `Decision`: `ALLOW`, `ALLOW_WITH_OBLIGATIONS`, `DENY`, `ESCALATE`
- `Obligations`: transformations, conditions, requirements
- `Reason`: human-readable explanation

**Decision matrix:**

| Risk Level | Default Decision | Obligations |
|------------|------------------|-------------|
| LOW | ALLOW | None |
| MEDIUM | ALLOW_WITH_OBLIGATIONS | VEIL-lite transformations |
| HIGH | ESCALATE | Requires HITL approval |

**Policy overrides:**
- Specific agent_id can be granted elevated trust (reduce HIGH → MEDIUM)
- Specific customer_ref can have custom rules
- Time-of-day, amount thresholds, velocity checks (future)

See [Policy Engine](./07-policy-engine.md) for complete specification.

---

### Layer 4: VEIL-lite (Privacy Transformation)

**Purpose:** Apply privacy-preserving transformations to data before returning to untrusted agents.

**When invoked:** Decision is `ALLOW_WITH_OBLIGATIONS` and obligations include VEIL transformations.

**Transformations for transaction data:**

| Field | Transformation |
|-------|----------------|
| `merchant_name` | Redact → `[REDACTED]` |
| `description` | Redact → `[REDACTED]` |
| `reference` | Redact → `[REDACTED]` |
| `amount` | Aggregate to category totals |
| `timestamp` | Preserve date, remove time |
| `category` | Preserve (standardised categories) |

See [VEIL-lite](./08-veil-lite.md) for complete specification.

---

### Layer 5: Workflow Orchestrator

**Purpose:** Manage the lifecycle of requests that span multiple steps or require asynchronous processing.

**State machine:**

```
┌─────────────┐
│  RECEIVED   │
└──────┬──────┘
       │ classify
       ▼
┌─────────────┐
│  CLASSIFIED │
└──────┬──────┘
       │ evaluate
       ▼
┌─────────────┐     ALLOW      ┌─────────────┐
│  EVALUATED  │───────────────▶│  EXECUTING  │
└──────┬──────┘                └──────┬──────┘
       │ ESCALATE                     │ complete
       ▼                              ▼
┌─────────────┐   APPROVED     ┌─────────────┐
│  PENDING_   │───────────────▶│  COMPLETED  │
│  APPROVAL   │                └─────────────┘
└──────┬──────┘
       │ DENIED / TIMEOUT
       ▼
┌─────────────┐
│  REJECTED   │
└─────────────┘
```

See [Workflow Orchestrator](./09-workflow-orchestrator.md) for complete specification.

---

### Layer 6: Human-in-the-Loop (HITL) Manager

**Purpose:** Present escalated requests to human operators and capture their decisions.

**Responsibilities:**
- Queue pending approvals
- Expose API for human decision UI
- Enforce approval timeout (configurable, default 5 minutes)
- Record human decision with timestamp, user_id, reason

**Endpoints:**
- `GET /v1/human/requests/{correlation_id}` — Fetch pending request details
- `POST /v1/human/requests/{correlation_id}/decision` — Submit approval/denial

**Human decision payload:**
```json
{
  "decision": "APPROVED",
  "user_id": "operator@bank.com",
  "reason": "Customer confirmed via phone",
  "timestamp": "2025-02-15T10:30:00Z"
}
```

---

### Layer 7: Adapter Layer

**Purpose:** Integrate with external systems (banking APIs, payment rails, data providers).

**PoC Adapter: TrueLayer**
- OAuth 2.0 with PKCE
- Account balance retrieval
- Transaction history retrieval
- Payment initiation (sandbox)

**Adapter contract:**
```
interface BankingAdapter {
  getBalance(customer_ref: string): Promise<BalanceResponse>
  getTransactions(customer_ref: string, from: Date, to: Date): Promise<Transaction[]>
  initiatePayment(customer_ref: string, payment: PaymentRequest): Promise<PaymentResponse>
}
```

See [TrueLayer Auth Integration](./10-truelayer-auth-integration.md) for complete specification.

---

### Layer 8: Audit Ledger

**Purpose:** Append-only log of all governance events.

**Event types:**
- `REQUEST_RECEIVED`
- `INTENT_CLASSIFIED`
- `DECISION_MADE`
- `VEIL_TRANSFORMATION_APPLIED`
- `HUMAN_APPROVAL_REQUESTED`
- `HUMAN_DECISION_RECEIVED`
- `ACTION_EXECUTED`
- `RESPONSE_SENT`

**Storage requirements:**
- Append-only (no updates, no deletes)
- Signed entries (HMAC or asymmetric)
- Indexed by `correlation_id`, `agent_id`, `customer_ref`, `timestamp`
- Exportable as JSON or CSV

See [Audit Ledger and Export](./12-audit-ledger-and-export.md) for complete specification.

---

### Layer 9: Observability

**Purpose:** Metrics, logging, and tracing for operational visibility.

**Key metrics:**
- `atlas_requests_total{agent_id, intent_type, decision}`
- `atlas_request_duration_seconds{intent_type}`
- `atlas_pending_approvals{status}`
- `atlas_adapter_calls_total{adapter, operation, status}`

**Tracing:**
- Correlation ID propagated through all layers
- Span per component
- Trace export to configured backend

See [Observability](./13-observability.md) for complete specification.

---

## Data Flow: Complete Request Lifecycle

### Example: Payment Initiation (HIGH Risk)

```
1. Agent sends POST /v1/agent/request
   {
     "action": "payment.initiate",
     "customer_ref": "cust_123",
     "params": { "payee": "John", "amount": 50.00 }
   }

2. Agent Gateway:
   - Validates API key → agent_id: "alexa_agent_001"
   - Generates correlation_id: "corr_abc123"
   - Logs REQUEST_RECEIVED to Audit Ledger

3. Risk Classifier:
   - Pattern match "payment.initiate" → PAYMENT_INITIATION
   - Base risk: HIGH
   - Logs INTENT_CLASSIFIED

4. Policy Decision Point:
   - Risk: HIGH → Decision: ESCALATE
   - Reason: "Payment initiation requires human approval"
   - Logs DECISION_MADE

5. Workflow Orchestrator:
   - State: RECEIVED → CLASSIFIED → EVALUATED → PENDING_APPROVAL
   - Logs HUMAN_APPROVAL_REQUESTED

6. HITL Manager:
   - Queues request for human review
   - Returns 202 Accepted to agent with pending status

7. Human Operator:
   - Views request in dashboard
   - Submits POST /v1/human/requests/corr_abc123/decision
     { "decision": "APPROVED", "user_id": "op@bank.com" }
   - Logs HUMAN_DECISION_RECEIVED

8. Workflow Orchestrator:
   - State: PENDING_APPROVAL → EXECUTING
   - Invokes Adapter Layer

9. Adapter Layer (TrueLayer):
   - Initiates payment via TrueLayer sandbox API
   - Logs ACTION_EXECUTED

10. Response:
    - Returns payment confirmation to agent
    - Logs RESPONSE_SENT
```

---

## Deployment Models

### Model 1: Bank-Hosted (Recommended for Production)

```
┌──────────────────────────────────────────────────────┐
│                  Bank Infrastructure                  │
│  ┌──────────────────────────────────────────────┐    │
│  │              ATLAS Runtime                    │    │
│  │  (Deployed in bank's cloud/on-prem)          │    │
│  └──────────────────────────────────────────────┘    │
│                        │                              │
│  ┌──────────────────────────────────────────────┐    │
│  │            Core Banking Systems               │    │
│  └──────────────────────────────────────────────┘    │
└──────────────────────────────────────────────────────┘
```

**Characteristics:**
- ATLAS runs inside bank's security perimeter
- No customer data leaves bank infrastructure
- Bank controls all infrastructure, updates, and access
- QuantumLayer provides software, bank operates it

### Model 2: Vendor-Hosted with Strict Boundary (PoC/Pilot)

```
┌───────────────────────┐         ┌───────────────────────┐
│  QuantumLayer Cloud   │         │  Bank Infrastructure  │
│  ┌─────────────────┐  │   TLS   │  ┌─────────────────┐  │
│  │ ATLAS Runtime   │◄─┼─────────┼──│  API Gateway    │  │
│  │ (Governance)    │  │         │  │  (mTLS proxy)   │  │
│  └─────────────────┘  │         │  └────────┬────────┘  │
│           │           │         │           │           │
│  ┌────────▼────────┐  │         │  ┌────────▼────────┐  │
│  │  Audit Ledger   │  │         │  │  Core Banking   │  │
│  │  (Encrypted)    │  │         │  └─────────────────┘  │
│  └─────────────────┘  │         │                       │
└───────────────────────┘         └───────────────────────┘
```

**Characteristics:**
- Strict data boundary: customer data never stored in vendor cloud
- ATLAS sees data in transit, applies policy, does not persist PII
- Audit ledger stores only correlation IDs and decisions, not data payloads
- Suitable for PoC/pilot; production should migrate to Model 1

### Model 3: TrueLayer Sandbox (PoC Demo)

```
┌───────────────────────┐
│   Demo Environment    │
│  ┌─────────────────┐  │         ┌───────────────────────┐
│  │ ATLAS Runtime   │◄─┼─────────│  TrueLayer Sandbox    │
│  │ + Agent Sim     │  │  OAuth  │  (Mock Banks)         │
│  │ + Dashboard     │  │         └───────────────────────┘
│  └─────────────────┘  │
│           │           │
│  ┌────────▼────────┐  │
│  │  Local SQLite   │  │
│  │  (Audit Log)    │  │
│  └─────────────────┘  │
└───────────────────────┘
```

**Characteristics:**
- Self-contained demo environment
- TrueLayer Sandbox provides mock bank with real OAuth flow
- No real money, no real customer data
- Runs on developer laptop or single VM

---

## Security Boundaries

### What Agents Can Access

| Resource | Access Level |
|----------|--------------|
| POST /v1/agent/request | Yes (with valid API key) |
| Raw banking data | Never |
| VEIL-transformed data | Yes (if policy allows) |
| Human approval queue | Never |
| Audit ledger | Never |

### What Human Operators Can Access

| Resource | Access Level |
|----------|--------------|
| Pending approval queue | Yes (authenticated) |
| Request details (limited) | Yes |
| Submit approval/denial | Yes |
| Audit ledger (read) | Yes |
| Agent credentials | Never |

### What Audit Ledger Contains

| Data Type | Included |
|-----------|----------|
| Correlation IDs | Yes |
| Timestamps | Yes |
| Agent IDs | Yes |
| Customer refs (hashed) | Yes |
| Decisions and reasons | Yes |
| Raw request payloads | Configurable (default: no) |
| Response payloads | Never |

---

## Key Non-Functional Requirements

| Requirement | Target |
|-------------|--------|
| Latency (p99) | < 500ms for LOW risk requests |
| Availability | 99.9% (production) |
| Throughput | 100 req/s per node (PoC); horizontally scalable |
| Audit retention | 7 years (configurable) |
| Approval timeout | 5 minutes (configurable) |

---

## Technology Stack (PoC)

| Component | Technology |
|-----------|------------|
| Runtime | Node.js 20 LTS or Python 3.11+ |
| API Framework | Express/Fastify or FastAPI |
| Database (Audit) | SQLite (PoC), PostgreSQL (production) |
| State Machine | Custom or XState |
| OAuth Client | TrueLayer SDK or custom |
| Dashboard | React (minimal) |
| Observability | OpenTelemetry + Prometheus |

---

## Related Documents

- [Pack 3: Banking PoC](./03-pack-3-banking-poc-truelayer.md) — Demo scope and success criteria
- [Policy Engine](./07-policy-engine.md) — Detailed policy rules
- [VEIL-lite](./08-veil-lite.md) — Privacy transformations
- [TrueLayer Auth](./10-truelayer-auth-integration.md) — OAuth integration
- [Security Threat Model](./11-security-threat-model-lite.md) — Threats and mitigations
