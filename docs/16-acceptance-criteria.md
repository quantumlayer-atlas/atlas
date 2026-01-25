# Acceptance Criteria

## Definition of Done for ATLAS Banking PoC

---

## Overview

This document defines what "done" means for the ATLAS Banking PoC. All criteria must be met before the demo is considered complete.

---

## PoC-Level Acceptance Criteria

### Must Have (P0)

| ID | Criterion | Validation Method |
|----|-----------|-------------------|
| P0-1 | All three demo journeys complete successfully | Manual demo walkthrough |
| P0-2 | TrueLayer OAuth flow works end-to-end | Connect new customer |
| P0-3 | Balance check returns real balance | API call verification |
| P0-4 | Transaction history returns sanitised data | Visual inspection |
| P0-5 | Payment initiation requires human approval | Workflow verification |
| P0-6 | Human approval triggers payment execution | End-to-end test |
| P0-7 | Audit log captures all events | Export and review |
| P0-8 | Dashboard displays all components | Visual inspection |
| P0-9 | No raw PII visible to agent | Response inspection |
| P0-10 | Demo runs reliably 5+ times in a row | Repeated testing |

### Should Have (P1)

| ID | Criterion | Validation Method |
|----|-----------|-------------------|
| P1-1 | Audit export produces valid JSON | Parse exported file |
| P1-2 | Audit export produces valid CSV | Parse exported file |
| P1-3 | Timeline updates in real-time | Visual during demo |
| P1-4 | Approval timeout works correctly | Wait for timeout |
| P1-5 | Rate limiting prevents abuse | Load test |
| P1-6 | Error messages are user-friendly | Error scenario testing |
| P1-7 | Demo can be reset cleanly | Reset and run again |

### Nice to Have (P2)

| ID | Criterion | Validation Method |
|----|-----------|-------------------|
| P2-1 | Response times < 2 seconds | Timing measurement |
| P2-2 | Dashboard is visually polished | Stakeholder review |
| P2-3 | Loading states visible | UI testing |
| P2-4 | Mobile-responsive dashboard | Device testing |

---

## Journey-Level Acceptance Criteria

### Journey 1: Balance Check (LOW Risk)

**Scenario:** Agent requests account balance for a connected customer.

| Step | Expected Behaviour | ✓ |
|------|-------------------|---|
| 1. Agent sends `POST /v1/agent/request` with action `balance.get` | Request accepted | ☐ |
| 2. Request is classified | Intent type: `BALANCE_CHECK`, Risk: `LOW` | ☐ |
| 3. Policy engine evaluates | Decision: `ALLOW` | ☐ |
| 4. TrueLayer adapter fetches balance | Real balance retrieved | ☐ |
| 5. Response returned to agent | Balance amount in GBP | ☐ |
| 6. Audit log updated | Events: RECEIVED, CLASSIFIED, DECISION, EXECUTED, RESPONSE | ☐ |
| 7. Total time | < 2 seconds | ☐ |

**Acceptance:** All steps pass.

---

### Journey 2: Transaction History (MEDIUM Risk)

**Scenario:** Agent requests transaction history for a connected customer.

| Step | Expected Behaviour | ✓ |
|------|-------------------|---|
| 1. Agent sends `POST /v1/agent/request` with action `transactions.list` | Request accepted | ☐ |
| 2. Request is classified | Intent type: `TRANSACTION_HISTORY`, Risk: `MEDIUM` | ☐ |
| 3. Policy engine evaluates | Decision: `ALLOW_WITH_OBLIGATIONS` | ☐ |
| 4. TrueLayer adapter fetches transactions | Raw transactions retrieved | ☐ |
| 5. VEIL-lite transforms response | Merchant names: `[REDACTED]` | ☐ |
| 6. VEIL-lite transforms response | References: `[REDACTED]` | ☐ |
| 7. VEIL-lite transforms response | Timestamps truncated to date | ☐ |
| 8. Category field preserved | Categories visible (e.g., `EATING_OUT`) | ☐ |
| 9. Response returned to agent | Sanitised transaction list | ☐ |
| 10. Audit log updated | Includes VEIL_TRANSFORMATION event | ☐ |

**Acceptance:** All steps pass. No merchant names or references visible in response.

---

### Journey 3: Payment Initiation (HIGH Risk)

**Scenario:** Agent requests payment on behalf of connected customer.

#### Part A: Request to Approval Queue

| Step | Expected Behaviour | ✓ |
|------|-------------------|---|
| 1. Agent sends `POST /v1/agent/request` with action `payment.initiate` | Request accepted | ☐ |
| 2. Request is classified | Intent type: `PAYMENT_INITIATION`, Risk: `HIGH` | ☐ |
| 3. Policy engine evaluates | Decision: `ESCALATE` | ☐ |
| 4. Workflow transitions | State: `PENDING_APPROVAL` | ☐ |
| 5. Response returned to agent | Status: `PENDING_APPROVAL`, poll URL provided | ☐ |
| 6. Request visible in approval queue | Dashboard shows pending request | ☐ |
| 7. Audit log updated | Includes HUMAN_APPROVAL_REQUESTED event | ☐ |

#### Part B: Human Approval

| Step | Expected Behaviour | ✓ |
|------|-------------------|---|
| 8. Operator views request details | Amount, payee, customer visible | ☐ |
| 9. Operator clicks "Approve" | Decision submitted | ☐ |
| 10. Workflow transitions | State: `EXECUTING` | ☐ |
| 11. TrueLayer adapter initiates payment | Payment API called | ☐ |
| 12. Workflow transitions | State: `COMPLETED` | ☐ |
| 13. Agent polls status | Status: `COMPLETED`, payment confirmation | ☐ |
| 14. Audit log updated | Includes HUMAN_DECISION and ACTION_EXECUTED events | ☐ |

#### Part C: Human Denial

| Step | Expected Behaviour | ✓ |
|------|-------------------|---|
| 8. Operator clicks "Deny" | Decision submitted | ☐ |
| 9. Workflow transitions | State: `REJECTED` | ☐ |
| 10. Agent polls status | Status: `REJECTED`, reason provided | ☐ |
| 11. No payment initiated | TrueLayer payment API NOT called | ☐ |

#### Part D: Timeout

| Step | Expected Behaviour | ✓ |
|------|-------------------|---|
| 8. No action for 5 minutes | Timeout occurs | ☐ |
| 9. Workflow transitions | State: `REJECTED` | ☐ |
| 10. Agent polls status | Status: `REJECTED`, reason: timeout | ☐ |
| 11. Audit log updated | Includes REQUEST_EXPIRED event | ☐ |

**Acceptance:** Parts A + B pass. Parts C and D pass independently.

---

## Technical Acceptance Criteria

### API

| Criterion | Validation |
|-----------|------------|
| All endpoints return valid JSON | Schema validation |
| All endpoints include correlation_id in response | Response inspection |
| Error responses follow standard format | Error scenario testing |
| 401 returned for missing/invalid API key | Auth testing |
| Rate limiting returns 429 when exceeded | Load testing |

### Database

| Criterion | Validation |
|-----------|------------|
| Schema matches data model spec | Schema inspection |
| Audit table is append-only | Attempt UPDATE/DELETE |
| Workflows persist across restarts | Restart and check |
| Tokens stored securely | Code review |

### Security

| Criterion | Validation |
|-----------|------------|
| CSRF protection on OAuth flow | Invalid state test |
| PKCE implemented correctly | Code challenge verification |
| No SQL injection vulnerabilities | Parameterised query audit |
| API keys not logged | Log inspection |
| Correlation IDs are unique | Collision test |

### Observability

| Criterion | Validation |
|-----------|------------|
| All requests have correlation ID | Log inspection |
| Logs are structured JSON | Parse logs |
| Key metrics are emitted | /metrics endpoint |
| Health check responds correctly | Endpoint test |

---

## Demo Acceptance Criteria

### Environment

| Criterion | Validation |
|-----------|------------|
| Runs on demo laptop | Test on target machine |
| Works offline (except TrueLayer) | Network disconnect test |
| Starts in < 30 seconds | Timing |
| Recovers from restart | Kill and restart |

### Presentation

| Criterion | Validation |
|-----------|------------|
| 10-minute demo fits in time | Rehearsal |
| All UI elements visible at 125% zoom | Visual check |
| No visual glitches during demo | Rehearsal |
| Backup video available | Recording exists |

### Reliability

| Criterion | Validation |
|-----------|------------|
| Demo succeeds 5 times in a row | Repeated testing |
| No uncaught exceptions during demo | Error monitoring |
| TrueLayer fallback works | Simulate TrueLayer failure |

---

## Documentation Acceptance Criteria

| Criterion | Validation |
|-----------|------------|
| All 18 docs complete | File count |
| No broken internal links | Link checker |
| Terminology consistent | Review |
| Runbook enables setup from scratch | Fresh machine test |
| Demo script matches actual flow | Rehearsal |

---

## Sign-off Checklist

### Week 2 Checkpoint

| Approver | Criterion | Date | Signature |
|----------|-----------|------|-----------|
| Dev Lead | Core journeys working | | |
| PM | Scope matches spec | | |

### Final Demo

| Approver | Criterion | Date | Signature |
|----------|-----------|------|-----------|
| Dev Lead | All P0 criteria pass | | |
| PM | Demo rehearsed successfully | | |
| Stakeholder | Demo meets expectations | | |

---

## Exception Handling

If a P0 criterion cannot be met:

1. Document the gap and reason
2. Propose workaround or mitigation
3. Get PM approval before proceeding
4. Update this document with accepted deviation

If a P1/P2 criterion is deprioritised:

1. Note in this document
2. Add to backlog for future work

---

## Related Documents

- [Pack 3: Banking PoC](./03-pack-3-banking-poc-truelayer.md) — Scope definition
- [Build Plan](./14-build-plan-week-by-week.md) — Delivery schedule
- [Demo Script](./04-demo-script.md) — Presentation guide
