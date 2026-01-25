# Open Questions and Assumptions

## Items Requiring Clarification

---

## Overview

This document tracks assumptions made during PoC development and open questions that require stakeholder input. Items are prioritised by impact on delivery.

---

## Assumptions

### Architecture Assumptions

| ID | Assumption | Impact if Wrong | Status |
|----|------------|-----------------|--------|
| A1 | Single-tenant deployment for PoC | Would need tenant isolation | Accepted |
| A2 | SQLite sufficient for PoC scale | Would need PostgreSQL migration | Accepted |
| A3 | Synchronous request processing acceptable | Would need queue infrastructure | Accepted |
| A4 | Single Node.js process adequate | Would need clustering | Accepted |
| A5 | Dashboard served from same origin as API | Would need CORS configuration | Accepted |

### TrueLayer Assumptions

| ID | Assumption | Impact if Wrong | Status |
|----|------------|-----------------|--------|
| A6 | Sandbox credentials available immediately | Could delay Week 1 | **Verify** |
| A7 | Mock UK Bank has sufficient test data | May need alternative mock | Accepted |
| A8 | OAuth flow works from localhost | May need ngrok/tunneling | Accepted |
| A9 | Token refresh works reliably in sandbox | Need backup auth flow | Accepted |
| A10 | Payment initiation sandbox returns success | May return mock failure | Accepted |

### Security Assumptions

| ID | Assumption | Impact if Wrong | Status |
|----|------------|-----------------|--------|
| A11 | Token encryption not required for PoC | Must add before production | Accepted |
| A12 | Static API keys acceptable for demo | Need rotation mechanism | Accepted |
| A13 | No MFA required for operator login | Must add for production | Accepted |
| A14 | Audit log signing deferred to production | Need integrity mechanism | Accepted |

### Demo Assumptions

| ID | Assumption | Impact if Wrong | Status |
|----|------------|-----------------|--------|
| A15 | Demo laptop has Node.js 20 installed | Need installation step | **Verify** |
| A16 | Stable internet for TrueLayer calls | Need offline fallback | Accepted |
| A17 | Demo audience is technical | May need simpler explanation | **Verify** |
| A18 | 10 minutes is sufficient | May need shorter/longer | **Verify** |

---

## Open Questions

### High Priority (Must Resolve Before Week 2)

#### Q1: TrueLayer Account Ownership

**Question:** Who owns the TrueLayer developer account for the PoC?

**Options:**
1. QuantumLayer creates account (simpler, but customer may want ownership)
2. Customer creates account, shares credentials
3. Customer creates account, QuantumLayer staff added as team member

**Impact:** Determines who can access console, reset credentials, view logs.

**Status:** ❓ Pending decision

---

#### Q2: Demo Customer Data

**Question:** What customer data should appear in the demo?

**Options:**
1. Use TrueLayer sandbox mock data (generic, may not resonate)
2. Pre-populate with realistic demo data (need to create)
3. Use live test account with controlled transactions

**Impact:** Demo narrative and relatability.

**Status:** ❓ Pending decision

---

#### Q3: Human Operator Identity

**Question:** Who is the human operator in the demo?

**Options:**
1. Bank fraud analyst (internal bank employee)
2. Customer themselves (via mobile notification)
3. Customer service agent (on behalf of customer)

**Impact:** Changes the narrative and UI terminology.

**Status:** ❓ Pending decision

---

### Medium Priority (Resolve Before Week 4)

#### Q4: Branding and Visuals

**Question:** Should the demo dashboard use QuantumLayer branding?

**Options:**
1. Full QuantumLayer branding
2. Neutral/generic styling
3. Customer-specific mock branding

**Impact:** Dashboard design, asset requirements.

**Status:** ❓ Pending decision

---

#### Q5: Error Scenario Demo

**Question:** Should we demonstrate error/failure scenarios?

**Options:**
1. Only happy path (cleaner demo)
2. Include denial flow (shows control)
3. Include timeout flow (shows safety)

**Impact:** Demo script length, rehearsal complexity.

**Status:** ❓ Pending decision

---

#### Q6: Audit Export Format

**Question:** What format does the customer prefer for audit exports?

**Options:**
1. JSON only
2. JSON + CSV
3. JSON + CSV + PDF report

**Impact:** Export implementation scope.

**Status:** ❓ Pending decision

---

### Low Priority (Resolve Before Production)

#### Q7: Policy Configuration UI

**Question:** Should policy rules be configurable via UI in production?

**Options:**
1. Config file only (simpler, version-controlled)
2. Database + admin UI (more flexible)
3. Both (config as default, UI for overrides)

**Impact:** Production feature scope.

**Status:** ⏳ Deferred to production planning

---

#### Q8: Multi-Agent Support

**Question:** How should multiple agents be managed?

**Options:**
1. Single admin manages all agents
2. Self-service agent registration
3. Agent marketplace model

**Impact:** Production feature scope.

**Status:** ⏳ Deferred to production planning

---

#### Q9: Deployment Model

**Question:** Where will production ATLAS be deployed?

**Options:**
1. Bank's cloud (AWS/Azure/GCP)
2. Bank's on-premise data centre
3. QuantumLayer hosted (with data boundary)

**Impact:** Production architecture, compliance.

**Status:** ⏳ Deferred to production planning

---

## Decision Log

| Date | Question | Decision | Decided By |
|------|----------|----------|------------|
| 2025-01-15 | A1: Single-tenant | Accepted for PoC | Tech Lead |
| 2025-01-15 | A2: SQLite | Accepted for PoC | Tech Lead |
| TBD | Q1: TrueLayer ownership | | |
| TBD | Q2: Demo data | | |
| TBD | Q3: Operator identity | | |

---

## Clarification Requests

### To: Product Owner

Please confirm the following by **[Date]**:

1. [ ] Q1: TrueLayer account ownership
2. [ ] Q3: Human operator persona for demo
3. [ ] A17: Demo audience technical level
4. [ ] A18: Demo duration preference

### To: Customer

Please confirm the following by **[Date]**:

1. [ ] Q2: Demo data preferences
2. [ ] Q4: Branding requirements
3. [ ] Q6: Audit export format preference

### To: IT/Infrastructure

Please confirm the following by **[Date]**:

1. [ ] A15: Demo laptop specifications
2. [ ] A16: Network availability for demo venue

---

## Risk Items from Open Questions

| Question | Risk if Unresolved | Mitigation |
|----------|-------------------|------------|
| Q1 | TrueLayer access blocked | Use QuantumLayer account as default |
| Q2 | Generic demo data not compelling | Prepare custom data option |
| Q3 | Inconsistent narrative | Default to "bank operator" persona |
| A6 | Week 1 delay | Start TrueLayer setup day 1 |

---

## Revision History

| Date | Change | Author |
|------|--------|--------|
| 2025-01-15 | Initial document | [Author] |
| TBD | Updated with Q1-Q3 decisions | |

---

## Related Documents

- [Pack 3: Banking PoC](./03-pack-3-banking-poc-truelayer.md) — Scope definition
- [Build Plan](./14-build-plan-week-by-week.md) — Timeline implications
- [Acceptance Criteria](./16-acceptance-criteria.md) — What "done" means
