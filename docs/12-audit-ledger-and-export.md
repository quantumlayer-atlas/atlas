# Audit Ledger and Export

## Immutable Governance Records

---

## Overview

The Audit Ledger is ATLAS's immutable record of all governance decisions and actions. Every request, classification, decision, transformation, human approval, and execution is logged with full context for compliance, investigation, and reporting.

**Key properties:**
- Append-only (no updates, no deletes)
- Linked by correlation_id
- Exportable in standard formats
- Queryable by multiple dimensions

---

## Event Types

### Request Lifecycle Events

| Event Type | Trigger | Key Data |
|------------|---------|----------|
| `REQUEST_RECEIVED` | Agent request arrives | action, agent_id, customer_ref |
| `REQUEST_VALIDATED` | Schema validation passes | validation_result |
| `INTENT_CLASSIFIED` | Classification complete | intent_type, risk_level, confidence |
| `DECISION_MADE` | Policy evaluation complete | outcome, reason, matched_rules |
| `VEIL_TRANSFORMATION_APPLIED` | Data sanitised | obligations_applied, fields_transformed |
| `HUMAN_APPROVAL_REQUESTED` | Request escalated | expires_at |
| `HUMAN_DECISION_RECEIVED` | Operator submits decision | decision, user_id, reason |
| `ACTION_EXECUTED` | Adapter call succeeds | result_summary |
| `ACTION_FAILED` | Adapter call fails | error_code, error_message |
| `RESPONSE_SENT` | Response returned to agent | status, duration_ms |
| `REQUEST_EXPIRED` | Approval timeout | timeout_reason |

### System Events

| Event Type | Trigger | Key Data |
|------------|---------|----------|
| `TRUELAYER_CONNECTED` | OAuth flow complete | customer_ref, scopes |
| `TOKEN_REFRESHED` | Token refresh success | customer_ref |
| `TOKEN_EXPIRED` | Refresh failed | customer_ref, reason |
| `AGENT_RATE_LIMITED` | Rate limit exceeded | agent_id, limit |
| `SYSTEM_ERROR` | Unexpected error | error_code, stack_trace_id |

---

## Event Schema

```typescript
interface AuditEvent {
  // Unique identifier (time-sortable)
  event_id: string;           // Format: evt_{timestamp_ms}_{random}

  // Correlation
  correlation_id: string;     // Links all events for a request

  // Event classification
  event_type: AuditEventType;
  severity: 'DEBUG' | 'INFO' | 'WARN' | 'ERROR';

  // Actors
  agent_id?: string;          // Agent that initiated request
  customer_ref?: string;      // Customer context (hashed in export)
  user_id?: string;           // Human operator (for HITL events)

  // Event data (type-specific)
  data: Record<string, unknown>;

  // Timing
  timestamp: string;          // ISO 8601 with milliseconds
  duration_ms?: number;       // For events with duration

  // Integrity (production)
  hash?: string;              // SHA-256 of event content
  prev_hash?: string;         // Hash of previous event (chain)
}
```

### Example Events

**REQUEST_RECEIVED:**
```json
{
  "event_id": "evt_1708000200123_a1b2c3",
  "correlation_id": "corr_abc123def456",
  "event_type": "REQUEST_RECEIVED",
  "severity": "INFO",
  "agent_id": "alexa_agent_001",
  "customer_ref": "cust_demo_001",
  "data": {
    "action": "payment.initiate",
    "params_summary": { "amount": 50, "currency": "GBP" },
    "source_ip": "192.168.1.100",
    "user_agent": "ATLAS-Agent-SDK/1.0"
  },
  "timestamp": "2025-02-15T10:30:00.123Z"
}
```

**DECISION_MADE:**
```json
{
  "event_id": "evt_1708000200167_d4e5f6",
  "correlation_id": "corr_abc123def456",
  "event_type": "DECISION_MADE",
  "severity": "INFO",
  "agent_id": "alexa_agent_001",
  "customer_ref": "cust_demo_001",
  "data": {
    "outcome": "ESCALATE",
    "risk_level": "HIGH",
    "reason": "Payment initiation requires human approval",
    "matched_rules": ["rule_payment_escalate"],
    "policy_version": "1.0.0"
  },
  "timestamp": "2025-02-15T10:30:00.167Z"
}
```

**HUMAN_DECISION_RECEIVED:**
```json
{
  "event_id": "evt_1708000335000_g7h8i9",
  "correlation_id": "corr_abc123def456",
  "event_type": "HUMAN_DECISION_RECEIVED",
  "severity": "INFO",
  "agent_id": "alexa_agent_001",
  "customer_ref": "cust_demo_001",
  "user_id": "operator@bank.com",
  "data": {
    "decision": "APPROVED",
    "reason": "Customer confirmed via phone",
    "response_time_ms": 134833
  },
  "timestamp": "2025-02-15T10:32:15.000Z"
}
```

---

## Storage

### Database Schema (SQLite PoC)

```sql
CREATE TABLE audit_events (
  event_id TEXT PRIMARY KEY,
  correlation_id TEXT NOT NULL,
  event_type TEXT NOT NULL,
  severity TEXT NOT NULL DEFAULT 'INFO',
  agent_id TEXT,
  customer_ref TEXT,
  user_id TEXT,
  data_json TEXT NOT NULL,
  timestamp TEXT NOT NULL,
  duration_ms INTEGER,
  hash TEXT,
  prev_hash TEXT
);

-- No UPDATE or DELETE triggers - append only enforced at application level
-- In production, use database permissions to prevent UPDATE/DELETE

-- Indexes for common queries
CREATE INDEX idx_audit_correlation ON audit_events(correlation_id);
CREATE INDEX idx_audit_timestamp ON audit_events(timestamp);
CREATE INDEX idx_audit_type ON audit_events(event_type);
CREATE INDEX idx_audit_agent ON audit_events(agent_id);
CREATE INDEX idx_audit_customer ON audit_events(customer_ref);
CREATE INDEX idx_audit_user ON audit_events(user_id);
```

### Append-Only Enforcement

```typescript
class AuditLedger {
  async log(event: Omit<AuditEvent, 'event_id' | 'timestamp'>): Promise<void> {
    const eventId = this.generateEventId();
    const timestamp = new Date().toISOString();

    const fullEvent: AuditEvent = {
      event_id: eventId,
      timestamp: timestamp,
      severity: 'INFO',
      ...event
    };

    // Optional: Add hash chain for integrity
    if (this.hashingEnabled) {
      const prevEvent = await this.getLatestEvent(event.correlation_id);
      fullEvent.prev_hash = prevEvent?.hash;
      fullEvent.hash = this.computeHash(fullEvent);
    }

    // INSERT only - never UPDATE
    await this.db.run(`
      INSERT INTO audit_events (
        event_id, correlation_id, event_type, severity,
        agent_id, customer_ref, user_id,
        data_json, timestamp, duration_ms, hash, prev_hash
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `, [
      fullEvent.event_id,
      fullEvent.correlation_id,
      fullEvent.event_type,
      fullEvent.severity,
      fullEvent.agent_id,
      fullEvent.customer_ref,
      fullEvent.user_id,
      JSON.stringify(fullEvent.data),
      fullEvent.timestamp,
      fullEvent.duration_ms,
      fullEvent.hash,
      fullEvent.prev_hash
    ]);
  }

  private generateEventId(): string {
    const timestamp = Date.now();
    const random = crypto.randomBytes(3).toString('hex');
    return `evt_${timestamp}_${random}`;
  }

  private computeHash(event: AuditEvent): string {
    const content = JSON.stringify({
      event_id: event.event_id,
      correlation_id: event.correlation_id,
      event_type: event.event_type,
      data: event.data,
      timestamp: event.timestamp,
      prev_hash: event.prev_hash
    });
    return crypto.createHash('sha256').update(content).digest('hex');
  }
}
```

---

## Querying

### Query by Correlation ID

Get all events for a single request:

```typescript
async function getEventsByCorrelation(correlationId: string): Promise<AuditEvent[]> {
  return await db.all(`
    SELECT * FROM audit_events
    WHERE correlation_id = ?
    ORDER BY timestamp ASC
  `, [correlationId]);
}
```

### Query by Time Range

Get events within a time window:

```typescript
async function getEventsByTimeRange(
  from: string,
  to: string,
  limit: number = 1000
): Promise<AuditEvent[]> {
  return await db.all(`
    SELECT * FROM audit_events
    WHERE timestamp >= ? AND timestamp <= ?
    ORDER BY timestamp ASC
    LIMIT ?
  `, [from, to, limit]);
}
```

### Query by Agent

Get all events for an agent:

```typescript
async function getEventsByAgent(
  agentId: string,
  limit: number = 100
): Promise<AuditEvent[]> {
  return await db.all(`
    SELECT * FROM audit_events
    WHERE agent_id = ?
    ORDER BY timestamp DESC
    LIMIT ?
  `, [agentId, limit]);
}
```

---

## Export

### JSON Export

```typescript
async function exportToJson(
  filter: ExportFilter
): Promise<JsonExport> {
  const events = await queryEvents(filter);

  return {
    export_metadata: {
      generated_at: new Date().toISOString(),
      generated_by: filter.user_id,
      filters: {
        from: filter.from,
        to: filter.to,
        correlation_id: filter.correlation_id
      },
      total_events: events.length,
      format_version: '1.0'
    },
    events: events.map(e => sanitizeForExport(e))
  };
}

function sanitizeForExport(event: AuditEvent): AuditEvent {
  // Hash customer_ref for privacy in exports
  if (event.customer_ref) {
    event.customer_ref = hashForExport(event.customer_ref);
  }
  return event;
}
```

**Output:**
```json
{
  "export_metadata": {
    "generated_at": "2025-02-15T12:00:00Z",
    "generated_by": "admin@bank.com",
    "filters": {
      "from": "2025-02-15T00:00:00Z",
      "to": "2025-02-15T23:59:59Z"
    },
    "total_events": 42,
    "format_version": "1.0"
  },
  "events": [
    {
      "event_id": "evt_1708000200123_a1b2c3",
      "correlation_id": "corr_abc123def456",
      "event_type": "REQUEST_RECEIVED",
      "...": "..."
    }
  ]
}
```

### CSV Export

```typescript
async function exportToCsv(filter: ExportFilter): Promise<string> {
  const events = await queryEvents(filter);

  const headers = [
    'event_id',
    'correlation_id',
    'event_type',
    'severity',
    'agent_id',
    'customer_ref_hash',
    'user_id',
    'timestamp',
    'duration_ms',
    'data'
  ];

  const rows = events.map(e => [
    e.event_id,
    e.correlation_id,
    e.event_type,
    e.severity,
    e.agent_id || '',
    e.customer_ref ? hashForExport(e.customer_ref) : '',
    e.user_id || '',
    e.timestamp,
    e.duration_ms?.toString() || '',
    JSON.stringify(e.data).replace(/"/g, '""')  // Escape quotes
  ]);

  return [
    headers.join(','),
    ...rows.map(r => r.map(v => `"${v}"`).join(','))
  ].join('\n');
}
```

**Output:**
```csv
"event_id","correlation_id","event_type","severity","agent_id","customer_ref_hash","user_id","timestamp","duration_ms","data"
"evt_1708000200123_a1b2c3","corr_abc123def456","REQUEST_RECEIVED","INFO","alexa_agent_001","hash_xyz","","2025-02-15T10:30:00.123Z","","{""action"":""payment.initiate""}"
```

---

## Integrity Verification

### Hash Chain Verification

```typescript
async function verifyChainIntegrity(correlationId: string): Promise<VerificationResult> {
  const events = await getEventsByCorrelation(correlationId);

  if (events.length === 0) {
    return { valid: true, events_checked: 0 };
  }

  let errors: string[] = [];

  for (let i = 0; i < events.length; i++) {
    const event = events[i];

    // Verify hash matches content
    const expectedHash = computeHash(event);
    if (event.hash !== expectedHash) {
      errors.push(`Event ${event.event_id}: hash mismatch`);
    }

    // Verify chain linkage
    if (i > 0) {
      const prevEvent = events[i - 1];
      if (event.prev_hash !== prevEvent.hash) {
        errors.push(`Event ${event.event_id}: chain broken`);
      }
    }
  }

  return {
    valid: errors.length === 0,
    events_checked: events.length,
    errors: errors.length > 0 ? errors : undefined
  };
}
```

---

## Retention

### Retention Policy (PoC)

| Data Type | Retention | Rationale |
|-----------|-----------|-----------|
| Audit events | 30 days | Demo data, not production |
| Workflow state | 7 days | Short-lived demo |
| Customer connections | Session | Demo only |

### Retention Policy (Production)

| Data Type | Retention | Rationale |
|-----------|-----------|-----------|
| Audit events | 7 years | Regulatory requirement |
| Workflow state | 90 days | Operational queries |
| Aggregated metrics | Indefinite | Analytics |

### Archival (Future)

```typescript
async function archiveOldEvents(olderThan: Date): Promise<void> {
  // Export to cold storage
  const events = await db.all(`
    SELECT * FROM audit_events
    WHERE timestamp < ?
    ORDER BY timestamp ASC
  `, [olderThan.toISOString()]);

  // Write to S3/GCS/Azure Blob
  await writeToArchive(events);

  // Only delete after archive confirmed
  await db.run(`
    DELETE FROM audit_events
    WHERE timestamp < ?
  `, [olderThan.toISOString()]);
}
```

---

## Dashboard Integration

### Timeline View Data

```typescript
async function getTimelineForRequest(correlationId: string): Promise<TimelineEntry[]> {
  const events = await getEventsByCorrelation(correlationId);

  return events.map(e => ({
    timestamp: e.timestamp,
    event_type: e.event_type,
    icon: getIconForEventType(e.event_type),
    title: getTitleForEvent(e),
    details: getDetailsForEvent(e),
    severity: e.severity
  }));
}

function getTitleForEvent(event: AuditEvent): string {
  const titles: Record<string, string> = {
    'REQUEST_RECEIVED': 'Request received from agent',
    'INTENT_CLASSIFIED': `Classified as ${event.data.intent_type}`,
    'DECISION_MADE': `Decision: ${event.data.outcome}`,
    'HUMAN_APPROVAL_REQUESTED': 'Awaiting human approval',
    'HUMAN_DECISION_RECEIVED': `${event.data.decision} by operator`,
    'ACTION_EXECUTED': 'Action completed successfully',
    'RESPONSE_SENT': 'Response sent to agent'
  };
  return titles[event.event_type] || event.event_type;
}
```

---

## Testing

```typescript
describe('AuditLedger', () => {
  describe('logging', () => {
    it('should create event with generated ID', async () => {
      await auditLedger.log({
        correlation_id: 'test_123',
        event_type: 'REQUEST_RECEIVED',
        data: { action: 'test' }
      });

      const events = await getEventsByCorrelation('test_123');
      expect(events).toHaveLength(1);
      expect(events[0].event_id).toMatch(/^evt_\d+_[a-f0-9]+$/);
    });

    it('should maintain hash chain', async () => {
      await auditLedger.log({ correlation_id: 'chain_test', event_type: 'A', data: {} });
      await auditLedger.log({ correlation_id: 'chain_test', event_type: 'B', data: {} });

      const events = await getEventsByCorrelation('chain_test');
      expect(events[1].prev_hash).toBe(events[0].hash);
    });
  });

  describe('export', () => {
    it('should export valid JSON', async () => {
      const exported = await exportToJson({ from: '2025-01-01', to: '2025-12-31' });

      expect(exported.export_metadata.format_version).toBe('1.0');
      expect(Array.isArray(exported.events)).toBe(true);
    });

    it('should hash customer_ref in export', async () => {
      await auditLedger.log({
        correlation_id: 'export_test',
        event_type: 'TEST',
        customer_ref: 'real_customer_id',
        data: {}
      });

      const exported = await exportToJson({ correlation_id: 'export_test' });
      expect(exported.events[0].customer_ref).not.toBe('real_customer_id');
    });
  });
});
```

---

## Related Documents

- [Data Models](./06-data-models.md) — AuditEvent schema
- [API Spec](./05-api-spec.md) — Export endpoints
- [Security Threat Model](./11-security-threat-model-lite.md) — Audit tampering threats
- [Observability](./13-observability.md) — Metrics from audit data
