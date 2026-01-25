# Workflow Orchestrator

## Request Lifecycle Management

---

## Overview

The Workflow Orchestrator manages the lifecycle of agent requests through ATLAS. It maintains state, coordinates component interactions, handles asynchronous approval flows, and ensures requests reach a terminal state.

---

## State Machine

### States

| State | Description | Entry Trigger |
|-------|-------------|---------------|
| `RECEIVED` | Request received and validated | Agent request arrives |
| `CLASSIFIED` | Intent extracted and classified | Classification complete |
| `EVALUATED` | Policy decision made | PDP evaluation complete |
| `PENDING_APPROVAL` | Waiting for human decision | Decision is ESCALATE |
| `EXECUTING` | Action being performed | ALLOW or APPROVED |
| `COMPLETED` | Successfully finished | Execution success |
| `REJECTED` | Denied or timed out | DENY, DENIED, or timeout |
| `FAILED` | Execution error | Adapter error |

### State Diagram

```
                    ┌─────────────────┐
                    │    RECEIVED     │
                    └────────┬────────┘
                             │ classify()
                             ▼
                    ┌─────────────────┐
                    │   CLASSIFIED    │
                    └────────┬────────┘
                             │ evaluate()
                             ▼
                    ┌─────────────────┐
       ┌────────────│   EVALUATED     │────────────┐
       │            └────────┬────────┘            │
       │ DENY                │ ESCALATE            │ ALLOW /
       │                     │                     │ ALLOW_WITH_OBLIGATIONS
       │                     ▼                     │
       │            ┌─────────────────┐            │
       │            │PENDING_APPROVAL │            │
       │            └────────┬────────┘            │
       │       ┌─────────────┼─────────────┐       │
       │       │ TIMEOUT     │ DENIED      │       │
       │       │             │             │       │
       │       ▼             ▼             │       │
       │  ┌─────────────────────────────┐  │       │
       └─▶│       REJECTED              │◀─┘       │
          └─────────────────────────────┘          │
                                                   │
                             ┌─────────────────────┘
                             │ APPROVED
                             ▼
                    ┌─────────────────┐
                    │   EXECUTING     │
                    └────────┬────────┘
                             │
               ┌─────────────┴─────────────┐
               │ success                   │ error
               ▼                           ▼
      ┌─────────────────┐        ┌─────────────────┐
      │   COMPLETED     │        │     FAILED      │
      └─────────────────┘        └─────────────────┘
```

---

## Transitions

| From | To | Trigger | Guard Conditions |
|------|----|---------|------------------|
| `RECEIVED` | `CLASSIFIED` | `classify()` | Classification succeeds |
| `RECEIVED` | `REJECTED` | `classify()` | Classification fails |
| `CLASSIFIED` | `EVALUATED` | `evaluate()` | Always proceeds |
| `EVALUATED` | `EXECUTING` | `execute()` | Decision is ALLOW |
| `EVALUATED` | `EXECUTING` | `execute()` | Decision is ALLOW_WITH_OBLIGATIONS |
| `EVALUATED` | `PENDING_APPROVAL` | `escalate()` | Decision is ESCALATE |
| `EVALUATED` | `REJECTED` | `reject()` | Decision is DENY |
| `PENDING_APPROVAL` | `EXECUTING` | `approve()` | Human approves |
| `PENDING_APPROVAL` | `REJECTED` | `deny()` | Human denies |
| `PENDING_APPROVAL` | `REJECTED` | `timeout()` | Approval timeout |
| `EXECUTING` | `COMPLETED` | `complete()` | Execution succeeds |
| `EXECUTING` | `FAILED` | `fail()` | Execution error |

---

## Implementation

### TypeScript Interface

```typescript
interface WorkflowOrchestrator {
  // Create new workflow from request
  create(request: IntentRequest): Promise<WorkflowState>;

  // Get current workflow state
  get(correlationId: string): Promise<WorkflowState | null>;

  // Transition to next state
  transition(
    correlationId: string,
    event: WorkflowEvent,
    data?: unknown
  ): Promise<WorkflowState>;

  // List workflows by status
  list(filter: WorkflowFilter): Promise<WorkflowState[]>;

  // Check for timed-out approvals
  processTimeouts(): Promise<void>;
}

type WorkflowEvent =
  | 'CLASSIFY'
  | 'EVALUATE'
  | 'EXECUTE'
  | 'ESCALATE'
  | 'APPROVE'
  | 'DENY'
  | 'COMPLETE'
  | 'FAIL'
  | 'TIMEOUT';

interface WorkflowFilter {
  state?: WorkflowStatus;
  agent_id?: string;
  customer_ref?: string;
  created_after?: string;
  created_before?: string;
  limit?: number;
  offset?: number;
}
```

### Core Implementation

```typescript
class WorkflowOrchestratorImpl implements WorkflowOrchestrator {
  constructor(
    private db: Database,
    private classifier: RiskClassifier,
    private policyEngine: PolicyEngine,
    private veil: VeilTransformer,
    private hitl: HITLManager,
    private adapter: BankingAdapter,
    private auditLedger: AuditLedger
  ) {}

  async create(request: IntentRequest): Promise<WorkflowState> {
    const workflow: WorkflowState = {
      correlation_id: request.correlation_id,
      state: 'RECEIVED',
      state_history: [],
      request: request,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString()
    };

    await this.db.saveWorkflow(workflow);
    await this.auditLedger.log({
      correlation_id: request.correlation_id,
      event_type: 'REQUEST_RECEIVED',
      agent_id: request.agent_id,
      customer_ref: request.customer_ref,
      data: { action: request.action }
    });

    return workflow;
  }

  async transition(
    correlationId: string,
    event: WorkflowEvent,
    data?: unknown
  ): Promise<WorkflowState> {
    const workflow = await this.get(correlationId);
    if (!workflow) {
      throw new Error(`Workflow not found: ${correlationId}`);
    }

    const transition = this.getTransition(workflow.state, event);
    if (!transition) {
      throw new Error(`Invalid transition: ${workflow.state} + ${event}`);
    }

    // Record state history
    workflow.state_history.push({
      from_state: workflow.state,
      to_state: transition.to,
      timestamp: new Date().toISOString(),
      trigger: event
    });

    // Update state
    workflow.state = transition.to;
    workflow.updated_at = new Date().toISOString();

    // Execute transition action
    await transition.action(workflow, data);

    // Save and return
    await this.db.saveWorkflow(workflow);
    return workflow;
  }

  private getTransition(
    currentState: WorkflowStatus,
    event: WorkflowEvent
  ): Transition | null {
    const transitions: Record<string, Transition> = {
      'RECEIVED:CLASSIFY': {
        to: 'CLASSIFIED',
        action: async (wf) => {
          wf.intent = await this.classifier.classify(wf.request);
          await this.auditLedger.log({
            correlation_id: wf.correlation_id,
            event_type: 'INTENT_CLASSIFIED',
            data: { intent_type: wf.intent.intent_type, risk: wf.intent.base_risk }
          });
        }
      },
      'CLASSIFIED:EVALUATE': {
        to: 'EVALUATED',
        action: async (wf) => {
          wf.decision = await this.policyEngine.evaluate(wf.intent!, {
            agent_id: wf.request.agent_id,
            customer_ref: wf.request.customer_ref
          });
          await this.auditLedger.log({
            correlation_id: wf.correlation_id,
            event_type: 'DECISION_MADE',
            data: {
              outcome: wf.decision.outcome,
              risk_level: wf.decision.risk_level,
              reason: wf.decision.reason
            }
          });
        }
      },
      'EVALUATED:ESCALATE': {
        to: 'PENDING_APPROVAL',
        action: async (wf) => {
          const timeout = 5 * 60 * 1000; // 5 minutes
          wf.expires_at = new Date(Date.now() + timeout).toISOString();
          await this.hitl.queueForApproval(wf);
          await this.auditLedger.log({
            correlation_id: wf.correlation_id,
            event_type: 'HUMAN_APPROVAL_REQUESTED',
            data: { expires_at: wf.expires_at }
          });
        }
      },
      'EVALUATED:EXECUTE': {
        to: 'EXECUTING',
        action: async (wf) => {
          // Apply VEIL transformations if needed
          // Then proceed to execution
        }
      },
      'PENDING_APPROVAL:APPROVE': {
        to: 'EXECUTING',
        action: async (wf, data: HumanDecision) => {
          wf.human_decision = data;
          await this.auditLedger.log({
            correlation_id: wf.correlation_id,
            event_type: 'HUMAN_DECISION_RECEIVED',
            user_id: data.user_id,
            data: { decision: 'APPROVED', reason: data.reason }
          });
        }
      },
      'PENDING_APPROVAL:DENY': {
        to: 'REJECTED',
        action: async (wf, data: HumanDecision) => {
          wf.human_decision = data;
          await this.auditLedger.log({
            correlation_id: wf.correlation_id,
            event_type: 'HUMAN_DECISION_RECEIVED',
            user_id: data.user_id,
            data: { decision: 'DENIED', reason: data.reason }
          });
        }
      },
      'PENDING_APPROVAL:TIMEOUT': {
        to: 'REJECTED',
        action: async (wf) => {
          await this.auditLedger.log({
            correlation_id: wf.correlation_id,
            event_type: 'REQUEST_EXPIRED',
            data: { reason: 'Approval timeout' }
          });
        }
      },
      'EXECUTING:COMPLETE': {
        to: 'COMPLETED',
        action: async (wf, data) => {
          wf.result = data;
          await this.auditLedger.log({
            correlation_id: wf.correlation_id,
            event_type: 'ACTION_EXECUTED',
            data: { success: true }
          });
        }
      },
      'EXECUTING:FAIL': {
        to: 'FAILED',
        action: async (wf, data: WorkflowError) => {
          wf.error = data;
          await this.auditLedger.log({
            correlation_id: wf.correlation_id,
            event_type: 'ACTION_FAILED',
            data: { error: data.code, message: data.message }
          });
        }
      }
    };

    return transitions[`${currentState}:${event}`] || null;
  }

  async processTimeouts(): Promise<void> {
    const now = new Date().toISOString();
    const expired = await this.db.query(`
      SELECT * FROM workflows
      WHERE state = 'PENDING_APPROVAL'
      AND expires_at < ?
    `, [now]);

    for (const workflow of expired) {
      await this.transition(workflow.correlation_id, 'TIMEOUT');
    }
  }
}
```

---

## Request Processing Flow

### Synchronous Path (LOW Risk)

```typescript
async function processRequest(request: IntentRequest): Promise<AgentResponse> {
  const orchestrator = getOrchestrator();

  // 1. Create workflow
  let workflow = await orchestrator.create(request);

  // 2. Classify
  workflow = await orchestrator.transition(workflow.correlation_id, 'CLASSIFY');

  // 3. Evaluate
  workflow = await orchestrator.transition(workflow.correlation_id, 'EVALUATE');

  // 4. Check decision
  if (workflow.decision!.outcome === 'ALLOW') {
    // 5. Execute
    workflow = await orchestrator.transition(workflow.correlation_id, 'EXECUTE');

    // 6. Get result from adapter
    const result = await adapter.execute(workflow);

    // 7. Complete
    workflow = await orchestrator.transition(workflow.correlation_id, 'COMPLETE', result);

    return {
      correlation_id: workflow.correlation_id,
      status: 'COMPLETED',
      result: result
    };
  }

  // Handle other outcomes...
}
```

### Asynchronous Path (HIGH Risk)

```typescript
async function processHighRiskRequest(request: IntentRequest): Promise<AgentResponse> {
  const orchestrator = getOrchestrator();

  // Steps 1-3: Same as above
  let workflow = await orchestrator.create(request);
  workflow = await orchestrator.transition(workflow.correlation_id, 'CLASSIFY');
  workflow = await orchestrator.transition(workflow.correlation_id, 'EVALUATE');

  // 4. Escalate
  if (workflow.decision!.outcome === 'ESCALATE') {
    workflow = await orchestrator.transition(workflow.correlation_id, 'ESCALATE');

    // Return pending status to agent
    return {
      correlation_id: workflow.correlation_id,
      status: 'PENDING_APPROVAL',
      expires_at: workflow.expires_at,
      poll_url: `/v1/agent/request/${workflow.correlation_id}/status`
    };
  }
}

// Called when human submits decision
async function handleHumanDecision(
  correlationId: string,
  decision: HumanDecision
): Promise<void> {
  const orchestrator = getOrchestrator();

  if (decision.decision === 'APPROVED') {
    // Approve and execute
    let workflow = await orchestrator.transition(correlationId, 'APPROVE', decision);

    // Execute
    const result = await adapter.execute(workflow);
    await orchestrator.transition(correlationId, 'COMPLETE', result);
  } else {
    // Deny
    await orchestrator.transition(correlationId, 'DENY', decision);
  }
}
```

---

## Timeout Processing

A background job runs periodically to expire stale approval requests:

```typescript
// Run every 30 seconds
setInterval(async () => {
  const orchestrator = getOrchestrator();
  await orchestrator.processTimeouts();
}, 30_000);
```

---

## Concurrency Handling

### Optimistic Locking

Each workflow has a version number. Updates check the version:

```sql
UPDATE workflows
SET state = ?, updated_at = ?, version = version + 1
WHERE correlation_id = ? AND version = ?
```

If the update affects 0 rows, the workflow was modified by another process.

### Idempotency

Human decisions are idempotent. Submitting the same decision twice returns success:

```typescript
async function submitDecision(correlationId: string, decision: HumanDecision) {
  const workflow = await orchestrator.get(correlationId);

  // Already has this decision?
  if (workflow.human_decision?.decision === decision.decision) {
    return { status: 'ALREADY_RECORDED' };
  }

  // Already in terminal state?
  if (['COMPLETED', 'REJECTED', 'FAILED'].includes(workflow.state)) {
    throw new ConflictError('Workflow already completed');
  }

  // Process decision
  await orchestrator.transition(correlationId, decision.decision === 'APPROVED' ? 'APPROVE' : 'DENY', decision);
}
```

---

## Persistence

### Database Schema

```sql
CREATE TABLE workflows (
  correlation_id TEXT PRIMARY KEY,
  agent_id TEXT NOT NULL,
  customer_ref TEXT NOT NULL,
  state TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 1,
  request_json TEXT NOT NULL,
  intent_json TEXT,
  decision_json TEXT,
  human_decision_json TEXT,
  result_json TEXT,
  error_json TEXT,
  state_history_json TEXT NOT NULL DEFAULT '[]',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  expires_at TEXT,

  -- Indexes
  CONSTRAINT chk_state CHECK (state IN (
    'RECEIVED', 'CLASSIFIED', 'EVALUATED',
    'PENDING_APPROVAL', 'EXECUTING',
    'COMPLETED', 'REJECTED', 'FAILED'
  ))
);

CREATE INDEX idx_workflows_state ON workflows(state);
CREATE INDEX idx_workflows_expires ON workflows(expires_at) WHERE state = 'PENDING_APPROVAL';
```

---

## Metrics

| Metric | Description |
|--------|-------------|
| `atlas_workflow_created_total` | Total workflows created |
| `atlas_workflow_completed_total{outcome}` | Workflows reaching terminal state |
| `atlas_workflow_duration_seconds{final_state}` | Time from RECEIVED to terminal |
| `atlas_pending_approvals_gauge` | Current pending approval count |
| `atlas_approval_timeout_total` | Approvals that timed out |
| `atlas_approval_response_time_seconds` | Human decision response time |

---

## Testing

```typescript
describe('WorkflowOrchestrator', () => {
  describe('state transitions', () => {
    it('should process LOW risk request synchronously', async () => {
      const request = createTestRequest('balance.get');
      const orchestrator = createTestOrchestrator();

      let wf = await orchestrator.create(request);
      expect(wf.state).toBe('RECEIVED');

      wf = await orchestrator.transition(wf.correlation_id, 'CLASSIFY');
      expect(wf.state).toBe('CLASSIFIED');

      wf = await orchestrator.transition(wf.correlation_id, 'EVALUATE');
      expect(wf.state).toBe('EVALUATED');
      expect(wf.decision.outcome).toBe('ALLOW');

      wf = await orchestrator.transition(wf.correlation_id, 'EXECUTE');
      expect(wf.state).toBe('EXECUTING');

      wf = await orchestrator.transition(wf.correlation_id, 'COMPLETE', { balance: 100 });
      expect(wf.state).toBe('COMPLETED');
    });

    it('should escalate HIGH risk request', async () => {
      const request = createTestRequest('payment.initiate');
      const orchestrator = createTestOrchestrator();

      let wf = await orchestrator.create(request);
      wf = await orchestrator.transition(wf.correlation_id, 'CLASSIFY');
      wf = await orchestrator.transition(wf.correlation_id, 'EVALUATE');

      expect(wf.decision.outcome).toBe('ESCALATE');

      wf = await orchestrator.transition(wf.correlation_id, 'ESCALATE');
      expect(wf.state).toBe('PENDING_APPROVAL');
      expect(wf.expires_at).toBeDefined();
    });

    it('should timeout expired approvals', async () => {
      const orchestrator = createTestOrchestrator();
      // Create workflow in PENDING_APPROVAL with past expiry
      await createExpiredWorkflow(orchestrator);

      await orchestrator.processTimeouts();

      const wf = await orchestrator.get('expired_id');
      expect(wf.state).toBe('REJECTED');
    });
  });
});
```

---

## Related Documents

- [Policy Engine](./07-policy-engine.md) — Decision evaluation
- [Data Models](./06-data-models.md) — WorkflowState structure
- [API Spec](./05-api-spec.md) — Agent and human endpoints
- [Audit Ledger](./12-audit-ledger-and-export.md) — Event logging
