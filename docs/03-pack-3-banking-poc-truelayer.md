# Pack 3: Banking PoC with TrueLayer

## Proof of Concept Specification

---

## Executive Summary

This document defines the scope, requirements, and success criteria for the ATLAS Banking PoC. The demo showcases ATLAS governing an external AI agent attempting banking operations, using TrueLayer Sandbox for real OAuth flows without moving real money.

**Target demo date:** March 2025
**Build duration:** ~6 weeks
**Key checkpoint:** Week 2 — working end-to-end demo

---

## Demo Story

> **Scenario:** A customer has authorised a third-party AI agent (simulating Siri, Alexa, or a fintech app) to access their bank account. The agent attempts various banking operations. ATLAS intercepts each request, classifies the risk, enforces policy, and either allows, sanitises, or escalates to a human operator.

### The Three Journeys

| # | Action | Risk Level | ATLAS Behaviour | Outcome |
|---|--------|------------|-----------------|---------|
| 1 | Check account balance | LOW | Auto-allow | Balance returned to agent |
| 2 | View transaction history | MEDIUM | Allow with sanitisation | Aggregated, redacted data returned |
| 3 | Initiate £50 payment | HIGH | Escalate to human | Blocked until operator approves |

### Demo Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                    DEMO DASHBOARD                                │
│  ┌─────────────────────┐  ┌───────────────────────────────────┐ │
│  │   Agent Simulator   │  │         Timeline View             │ │
│  │  ┌───────────────┐  │  │  10:00:01 Request received...     │ │
│  │  │ Check Balance │  │  │  10:00:02 Risk: LOW               │ │
│  │  ├───────────────┤  │  │  10:00:02 Decision: ALLOW         │ │
│  │  │ View Txns     │  │  │  10:00:03 Balance: £1,234.56      │ │
│  │  ├───────────────┤  │  │  ...                              │ │
│  │  │ Pay £50       │  │  │                                   │ │
│  │  └───────────────┘  │  └───────────────────────────────────┘ │
│  └─────────────────────┘                                        │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                  Human Approval Queue                        ││
│  │  ┌─────────────────────────────────────────────────────────┐││
│  │  │ Payment £50 to John — PENDING APPROVAL                  │││
│  │  │ [APPROVE] [DENY]                                        │││
│  │  └─────────────────────────────────────────────────────────┘││
│  └─────────────────────────────────────────────────────────────┘│
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                  Audit Export                                ││
│  │  [Export JSON] [Export CSV]                                  ││
│  └─────────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────────┘
```

---

## Scope Definition

### In Scope (PoC)

| Component | Included Functionality |
|-----------|----------------------|
| **Agent Gateway** | API key auth, request validation, correlation ID generation |
| **Risk Classifier** | Deterministic pattern matching for 3 intent types |
| **Policy Engine** | LOW/MEDIUM/HIGH classification, static rules |
| **VEIL-lite** | Transaction sanitisation (redact merchant, aggregate amounts) |
| **Workflow Orchestrator** | State machine for request lifecycle |
| **HITL Manager** | Approval queue, decision capture, timeout handling |
| **TrueLayer Adapter** | OAuth flow, balance, transactions, payment initiation |
| **Audit Ledger** | Append-only SQLite, JSON/CSV export |
| **Dashboard** | Agent simulator, timeline, approval UI, export buttons |
| **Observability** | Correlation ID propagation, basic metrics |

### Out of Scope (PoC)

| Component | Reason |
|-----------|--------|
| Production-grade auth (OAuth/OIDC for operators) | Use static demo credentials |
| LLM/NLP intent extraction | Deterministic matching sufficient for demo |
| Multi-tenancy | Single demo tenant |
| Horizontal scaling | Single-node deployment |
| Real bank integration | TrueLayer Sandbox only |
| Mobile app | Web dashboard only |
| Encryption at rest | SQLite unencrypted (demo only) |
| Policy management UI | Hard-coded policy rules |
| Velocity/fraud checks | Static risk levels |
| Webhooks/async notifications | Polling-based UI |

---

## Why TrueLayer?

| Requirement | TrueLayer Sandbox Capability |
|-------------|------------------------------|
| Real OAuth 2.0 flow | Yes — full redirect, consent, code exchange |
| No real money | Yes — sandbox environment with mock banks |
| UK Open Banking compatibility | Yes — mirrors production API patterns |
| Account balance API | Yes |
| Transaction history API | Yes |
| Payment initiation API | Yes (sandbox mode) |
| Quick setup | Yes — API keys available immediately |
| Documentation quality | Excellent |

**Alternative considered:** Mock server. Rejected because real OAuth flow demonstrates ATLAS handling real-world auth complexity.

---

## Success Criteria

### Demo Success

| Criterion | Validation |
|-----------|------------|
| Balance check completes < 2 seconds | Stopwatch during demo |
| Transaction history returns sanitised data | Visual inspection of response |
| Payment blocked until approval | Payment does not initiate before human clicks |
| Human approval triggers payment | Payment initiates after approval |
| Audit log contains all events | Export and review |
| No raw PII visible to agent | Response inspection |

### Technical Success

| Criterion | Validation |
|-----------|------------|
| TrueLayer OAuth flow works end-to-end | Token obtained, refresh works |
| Correlation ID present in all logs | Log inspection |
| State machine transitions correctly | Unit tests pass |
| Audit log is append-only | Attempt update/delete fails |
| Policy rules are deterministic | Same input → same output |

---

## Customer Journey: TrueLayer Consent

Before the demo, the "customer" must link their bank account via TrueLayer.

### Consent Flow (Pre-Demo Setup)

```
1. User navigates to: /v1/truelayer/auth/start?customer_ref=demo_customer

2. ATLAS redirects to TrueLayer Connect
   → TrueLayer shows bank selector (mock bank)
   → User selects "Mock UK Bank"
   → User logs in with sandbox credentials
   → User grants consent

3. TrueLayer redirects back: /v1/truelayer/auth/callback?code=xxx&state=yyy

4. ATLAS exchanges code for access_token + refresh_token

5. ATLAS stores tokens mapped to customer_ref

6. User sees "Connected" confirmation

7. Demo proceeds with customer_ref=demo_customer
```

---

## API Summary

| Endpoint | Purpose | Actor |
|----------|---------|-------|
| `POST /v1/agent/request` | Submit action request | Agent |
| `GET /v1/human/requests/{id}` | Get pending request details | Human Operator |
| `POST /v1/human/requests/{id}/decision` | Submit approval/denial | Human Operator |
| `GET /v1/audit/events` | Query audit events | Operator/Admin |
| `GET /v1/audit/export` | Export audit log | Operator/Admin |
| `GET /v1/truelayer/auth/start` | Begin OAuth flow | Setup/Customer |
| `GET /v1/truelayer/auth/callback` | OAuth callback | TrueLayer redirect |
| `GET /v1/truelayer/status` | Check connection status | Setup/Admin |

Full specification: [API Spec](./05-api-spec.md)

---

## Data Sanitisation Example

### Raw Transaction (from TrueLayer)

```json
{
  "transaction_id": "txn_123",
  "timestamp": "2025-02-10T14:32:15Z",
  "amount": -42.50,
  "currency": "GBP",
  "merchant_name": "Costa Coffee",
  "description": "COSTA COFFEE LONDON",
  "category": "EATING_OUT",
  "reference": "POS 12345678"
}
```

### Sanitised Transaction (returned to agent)

```json
{
  "transaction_id": "txn_123",
  "date": "2025-02-10",
  "amount": -42.50,
  "currency": "GBP",
  "merchant_name": "[REDACTED]",
  "description": "[REDACTED]",
  "category": "EATING_OUT",
  "reference": "[REDACTED]"
}
```

### Aggregated Response (alternative mode)

```json
{
  "period": "2025-02",
  "summary": [
    { "category": "EATING_OUT", "total": -324.50, "count": 12 },
    { "category": "GROCERIES", "total": -456.78, "count": 8 },
    { "category": "TRANSPORT", "total": -123.00, "count": 15 }
  ]
}
```

---

## Technology Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Language | TypeScript/Node.js | Fast development, strong typing, good TrueLayer SDK |
| API Framework | Express | Simple, well-known, sufficient for PoC |
| Database | SQLite | Zero-config, file-based, adequate for demo |
| Dashboard | React + Vite | Fast build, modern DX |
| State Machine | XState | Proven library, visualisable |
| OAuth Client | Custom (Axios) | TrueLayer SDK optional; raw calls for transparency |

---

## Risk Register (PoC-Specific)

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| TrueLayer sandbox downtime | Low | High | Have recorded video backup |
| OAuth flow complexity | Medium | Medium | Test thoroughly in Week 1 |
| Demo laptop network issues | Medium | High | Pre-load all dependencies; have hotspot |
| Scope creep | High | High | Strict scope freeze after Week 1 |
| UI polish delays | Medium | Medium | Function over form; polish in Week 3+ |

---

## Path to Production

The PoC is explicitly scoped for demonstration. Production deployment requires:

| Gap | Production Requirement |
|-----|----------------------|
| Auth | OAuth 2.0/OIDC for operators; API key rotation |
| Database | PostgreSQL with encryption at rest |
| Deployment | Kubernetes or bank's container platform |
| Audit | Cryptographic signing, tamper-evident storage |
| Scaling | Horizontal scaling, load balancing |
| Monitoring | Full APM, alerting, on-call |
| Compliance | PCI-DSS, SOC 2, bank security review |
| Policy | Dynamic policy management, version control |
| Multi-tenancy | Tenant isolation, per-tenant config |

---

## Deliverables Checklist

### Week 2 Checkpoint

- [ ] TrueLayer OAuth flow working
- [ ] Balance check journey complete
- [ ] Transaction history journey complete (sanitised)
- [ ] Payment initiation journey complete (with approval)
- [ ] Basic dashboard visible
- [ ] Audit log populated

### Final Demo

- [ ] All three journeys work reliably
- [ ] Dashboard is presentable
- [ ] Timeline shows real-time updates
- [ ] Human approval works smoothly
- [ ] Audit export produces valid JSON/CSV
- [ ] 10-minute demo script rehearsed

---

## Related Documents

- [Demo Script](./04-demo-script.md) — Timed walkthrough
- [API Spec](./05-api-spec.md) — Endpoint definitions
- [TrueLayer Auth](./10-truelayer-auth-integration.md) — OAuth details
- [Build Plan](./14-build-plan-week-by-week.md) — Week-by-week schedule
- [Acceptance Criteria](./16-acceptance-criteria.md) — Definition of done
