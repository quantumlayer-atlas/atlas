# Demo Script

## ATLAS Banking PoC — 10-Minute Demonstration

---

## Pre-Demo Checklist

| Item | Status |
|------|--------|
| TrueLayer sandbox credentials configured | ☐ |
| Customer "demo_customer" has completed bank consent flow | ☐ |
| ATLAS backend running (verify with health check) | ☐ |
| Dashboard accessible at http://localhost:3000 | ☐ |
| Audit ledger cleared (fresh demo) | ☐ |
| Browser zoom at 125% (visibility) | ☐ |
| Presenter notes visible on second screen | ☐ |

---

## Demo Script

### [0:00 - 0:30] Introduction

**Show:** Title slide or dashboard landing page

**Say:**
> "Thank you for joining us. Today I'm going to demonstrate ATLAS — QuantumLayer's governance layer for autonomous systems.
>
> In the next ten minutes, I'll show you how ATLAS protects a bank when an AI agent — like Siri or Alexa — tries to perform banking operations on behalf of a customer.
>
> This isn't a chatbot demo. This is a governance demo. ATLAS doesn't make decisions — it enforces the rules that humans define."

---

### [0:30 - 1:30] Context Setting

**Show:** Dashboard with Agent Simulator panel visible

**Say:**
> "Here's our demo environment. On the left, we have an Agent Simulator — this represents any third-party AI agent that a customer might authorise to access their bank account.
>
> On the right, we have a Timeline view that shows every event in real-time.
>
> Below, we have a Human Approval Queue — where high-risk actions wait for human review.
>
> Let me explain what's happening behind the scenes. When the agent makes a request, it goes through ATLAS. ATLAS classifies the risk, applies policy, and decides whether to allow, sanitise, or escalate.
>
> The agent never talks directly to the bank. ATLAS is always in the middle."

---

### [1:30 - 3:30] Journey 1: Balance Check (LOW Risk)

**Action:** Click "Check Balance" button in Agent Simulator

**Say:**
> "Let's start with a simple balance check. The customer asks their voice assistant 'What's my balance?' The agent sends this request to the bank.
>
> Watch the timeline..."

**Show:** Timeline updating in real-time

**Point out:**
> "You can see the request was received. ATLAS classified it as a BALANCE_CHECK intent with LOW risk. The policy engine automatically approved it — no human intervention needed.
>
> The balance — £1,234.56 — is returned to the agent. The whole process took less than a second.
>
> For low-risk, read-only operations, ATLAS gets out of the way. Speed and convenience are preserved."

**Show:** Audit events in timeline

**Say:**
> "Notice that every step was logged. We have a complete audit trail: who requested what, when, what decision was made, and why."

---

### [3:30 - 6:00] Journey 2: Transaction History (MEDIUM Risk)

**Action:** Click "View Transactions" button in Agent Simulator

**Say:**
> "Now let's try something more sensitive. The customer asks 'Show me my recent transactions.'
>
> Transaction history contains sensitive information — where you shop, what you buy, who you pay. We don't want that data flowing freely to every AI agent."

**Show:** Timeline updating

**Point out:**
> "ATLAS classified this as TRANSACTION_HISTORY with MEDIUM risk. The decision is ALLOW — but with obligations.
>
> Those obligations say: apply VEIL-lite privacy transformations before returning the data."

**Show:** Response comparison (if UI supports) or describe

**Say:**
> "Let me show you what the agent actually receives.
>
> The raw bank data includes merchant names like 'Costa Coffee' and references like 'POS 12345678'.
>
> But the agent receives sanitised data: merchant names are redacted, references are redacted, and transactions are aggregated by category.
>
> The agent knows the customer spent £324 on eating out this month. It doesn't know they went to Costa Coffee twelve times."

**Emphasise:**
> "This is privacy-before-intelligence. The AI can still be useful — it can answer 'How much did I spend on food?' — but it can't profile the customer's behaviour at a granular level.
>
> The bank stays in control of what data leaves its boundary."

---

### [6:00 - 9:00] Journey 3: Payment Initiation (HIGH Risk)

**Action:** Click "Pay £50" button in Agent Simulator

**Say:**
> "Now for the high-stakes scenario. The customer says 'Pay £50 to John.'
>
> This is a payment initiation. Money will move. This is not a read operation — it's an action with real consequences."

**Show:** Timeline updating, then stopping at PENDING_APPROVAL

**Point out:**
> "Watch what happens. ATLAS classified this as PAYMENT_INITIATION with HIGH risk. The decision is ESCALATE.
>
> The request is now paused. It's sitting in the Human Approval Queue, waiting for a human to review it."

**Show:** Human Approval Queue with pending request

**Say:**
> "This is human-in-the-loop governance. The AI proposes. The policy evaluates. But for high-risk actions, a human must authorise.
>
> Let me show you what the operator sees."

**Show:** Approval details

**Point out:**
> "The operator can see: this is a payment for £50 to 'John', requested by agent 'alexa_agent_001' on behalf of customer 'demo_customer'.
>
> The operator doesn't need to understand AI. They just need to answer: should this payment happen?
>
> In a real bank, this could be the customer themselves via a mobile app notification, or a fraud analyst on a dashboard."

**Action:** Click "APPROVE" button

**Say:**
> "I'm approving this payment."

**Show:** Timeline updating with approval and execution

**Point out:**
> "Now watch the timeline. The human decision was recorded. The workflow transitioned to EXECUTING. The payment was initiated via our TrueLayer sandbox adapter.
>
> The agent receives confirmation that the payment was submitted.
>
> This entire flow — from agent request to human approval to payment execution — is fully audited."

---

### [9:00 - 10:00] Audit Export & Closing

**Action:** Click "Export JSON" or "Export CSV" button

**Say:**
> "Finally, let me show you the audit trail.
>
> Everything we just did is recorded in an append-only ledger. I can export it as JSON or CSV for compliance review."

**Show:** Downloaded file or preview

**Point out:**
> "Every event has a correlation ID that links it to the original request. We can trace exactly what happened, when, and why.
>
> For regulatory reporting, for incident investigation, for customer disputes — the bank has a complete record."

**Wrap up:**
> "That's ATLAS.
>
> We didn't block AI access to banking. We governed it. Low-risk actions flow through automatically. Medium-risk actions are allowed with privacy protections. High-risk actions require human approval.
>
> The agent gets speed and functionality. The bank gets control and auditability. The customer gets convenience with safety.
>
> Thank you. I'm happy to take questions."

---

## Backup Scenarios

### If TrueLayer is slow or unresponsive

> "The banking adapter is experiencing some latency — this sometimes happens with sandbox environments. In production, we'd have timeouts and fallback messaging. Let me show you the audit log of a successful run we captured earlier..."

**Action:** Show pre-recorded video or screenshots

### If approval times out

> "The request timed out waiting for approval — that's actually a feature. High-risk actions have a configurable timeout, and if no human approves in time, the request is rejected. This prevents stale authorisations."

### If asked about real bank integration

> "This demo uses TrueLayer Sandbox, which provides real OAuth flows but no real money movement. For production, ATLAS would integrate with the bank's core systems via a similar adapter pattern. The governance layer remains the same."

---

## Q&A Talking Points

| Question | Answer |
|----------|--------|
| "What if the agent tries to manipulate the classification?" | ATLAS uses deterministic pattern matching. Unknown or ambiguous intents default to HIGH risk. We don't trust agent-provided classifications. |
| "Can the bank customise the risk levels?" | Yes. Policy rules are configurable. A bank might allow higher thresholds for trusted agents or specific customers. |
| "How does this scale?" | ATLAS is stateless for the policy engine. Workflows are stored in a database. It horizontally scales like any API service. |
| "What about latency?" | Low-risk requests complete in under 500ms. The main latency comes from the underlying banking API, not ATLAS. |
| "Is this AI?" | ATLAS is not AI — it's deterministic governance. It doesn't use machine learning for decisions. That's the point: predictable, testable, auditable. |

---

## Technical Backup

### Verify backend is running
```bash
curl http://localhost:3001/health
# Expected: {"status":"ok"}
```

### Check TrueLayer connection
```bash
curl http://localhost:3001/v1/truelayer/status?customer_ref=demo_customer
# Expected: {"status":"connected","expires_at":"..."}
```

### Reset demo state
```bash
# Clear audit log
rm -f data/audit.db && npm run db:init

# Restart backend
npm run dev
```
