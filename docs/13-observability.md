# Observability

## Metrics, Logging, and Tracing

---

## Overview

This document specifies the observability strategy for ATLAS, covering correlation IDs, structured logging, metrics, and distributed tracing.

**PoC scope:** Basic implementation with correlation IDs and key metrics.

**Production scope:** Full OpenTelemetry integration with APM.

---

## Correlation IDs

### Purpose

Every request through ATLAS is tagged with a `correlation_id` that:
- Links all logs for a single request
- Connects events across services
- Enables end-to-end tracing
- Appears in audit ledger

### Generation

```typescript
function generateCorrelationId(): string {
  // Format: corr_{timestamp_base36}_{random}
  const timestamp = Date.now().toString(36);
  const random = crypto.randomBytes(6).toString('base64url');
  return `corr_${timestamp}_${random}`;
}
```

**Example:** `corr_lz5k8m_a1B2c3D4`

### Propagation

```typescript
// Middleware to extract/generate correlation ID
function correlationMiddleware(req: Request, res: Response, next: NextFunction) {
  // Check for incoming correlation ID
  let correlationId = req.headers['x-correlation-id'] as string;

  // Generate if not provided
  if (!correlationId) {
    correlationId = generateCorrelationId();
  }

  // Store in request context
  req.correlationId = correlationId;

  // Add to response headers
  res.setHeader('X-Correlation-ID', correlationId);

  // Add to async local storage for logging
  correlationContext.run({ correlationId }, () => next());
}
```

### In Logs

Every log entry includes the correlation ID:

```json
{
  "timestamp": "2025-02-15T10:30:00.123Z",
  "level": "info",
  "correlation_id": "corr_lz5k8m_a1B2c3D4",
  "component": "policy_engine",
  "message": "Decision made",
  "data": { "outcome": "ESCALATE" }
}
```

---

## Structured Logging

### Log Format

All logs are JSON-structured:

```typescript
interface LogEntry {
  timestamp: string;          // ISO 8601
  level: 'debug' | 'info' | 'warn' | 'error';
  correlation_id?: string;
  component: string;          // e.g., 'gateway', 'policy_engine', 'adapter'
  message: string;
  data?: Record<string, unknown>;
  error?: {
    name: string;
    message: string;
    stack?: string;
  };
  duration_ms?: number;
}
```

### Log Levels

| Level | Usage | Example |
|-------|-------|---------|
| `debug` | Detailed diagnostics | "Parsing action string: payment.initiate" |
| `info` | Normal operations | "Request received", "Decision made" |
| `warn` | Potential issues | "Token expires in 5 minutes", "Rate limit approaching" |
| `error` | Failures | "Adapter call failed", "Database error" |

### Logger Implementation

```typescript
import { AsyncLocalStorage } from 'async_hooks';

const correlationContext = new AsyncLocalStorage<{ correlationId: string }>();

class Logger {
  private component: string;

  constructor(component: string) {
    this.component = component;
  }

  info(message: string, data?: Record<string, unknown>): void {
    this.log('info', message, data);
  }

  warn(message: string, data?: Record<string, unknown>): void {
    this.log('warn', message, data);
  }

  error(message: string, error?: Error, data?: Record<string, unknown>): void {
    this.log('error', message, {
      ...data,
      error: error ? {
        name: error.name,
        message: error.message,
        stack: error.stack
      } : undefined
    });
  }

  private log(level: string, message: string, data?: Record<string, unknown>): void {
    const ctx = correlationContext.getStore();

    const entry: LogEntry = {
      timestamp: new Date().toISOString(),
      level: level as any,
      correlation_id: ctx?.correlationId,
      component: this.component,
      message,
      data
    };

    console.log(JSON.stringify(entry));
  }
}

// Usage
const logger = new Logger('policy_engine');
logger.info('Decision made', { outcome: 'ESCALATE', risk: 'HIGH' });
```

---

## Metrics

### Metric Types

| Type | Description | Example |
|------|-------------|---------|
| Counter | Cumulative count | `atlas_requests_total` |
| Gauge | Current value | `atlas_pending_approvals` |
| Histogram | Distribution | `atlas_request_duration_seconds` |

### Core Metrics

#### Request Metrics

```typescript
// Counter: Total requests by outcome
atlas_requests_total{
  agent_id="alexa_agent_001",
  intent_type="PAYMENT_INITIATION",
  decision="ESCALATE",
  status="success"
}

// Histogram: Request duration
atlas_request_duration_seconds{
  intent_type="BALANCE_CHECK",
  decision="ALLOW"
}

// Counter: Errors
atlas_errors_total{
  component="adapter",
  error_type="timeout"
}
```

#### Workflow Metrics

```typescript
// Gauge: Current pending approvals
atlas_pending_approvals{
  status="waiting"
}

// Counter: Workflow outcomes
atlas_workflow_completed_total{
  final_state="COMPLETED"
}

// Histogram: Approval response time
atlas_approval_response_time_seconds{}

// Counter: Approval timeouts
atlas_approval_timeout_total{}
```

#### Adapter Metrics

```typescript
// Counter: Adapter calls
atlas_adapter_calls_total{
  adapter="truelayer",
  operation="get_balance",
  status="success"
}

// Histogram: Adapter latency
atlas_adapter_duration_seconds{
  adapter="truelayer",
  operation="get_balance"
}

// Counter: Token refreshes
atlas_token_refresh_total{
  status="success"
}
```

### Prometheus Implementation

```typescript
import { Counter, Gauge, Histogram, Registry } from 'prom-client';

const registry = new Registry();

// Requests
const requestsTotal = new Counter({
  name: 'atlas_requests_total',
  help: 'Total requests processed',
  labelNames: ['agent_id', 'intent_type', 'decision', 'status'],
  registers: [registry]
});

// Request duration
const requestDuration = new Histogram({
  name: 'atlas_request_duration_seconds',
  help: 'Request duration in seconds',
  labelNames: ['intent_type', 'decision'],
  buckets: [0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10],
  registers: [registry]
});

// Pending approvals
const pendingApprovals = new Gauge({
  name: 'atlas_pending_approvals',
  help: 'Current number of pending approvals',
  registers: [registry]
});

// Export endpoint
app.get('/metrics', async (req, res) => {
  res.set('Content-Type', registry.contentType);
  res.end(await registry.metrics());
});
```

### Usage in Code

```typescript
// Record request
const timer = requestDuration.startTimer({ intent_type: 'BALANCE_CHECK' });
try {
  const result = await processRequest(request);
  requestsTotal.inc({
    agent_id: request.agent_id,
    intent_type: 'BALANCE_CHECK',
    decision: result.decision,
    status: 'success'
  });
  timer({ decision: result.decision });
} catch (error) {
  requestsTotal.inc({
    agent_id: request.agent_id,
    intent_type: 'BALANCE_CHECK',
    decision: 'ERROR',
    status: 'error'
  });
  timer({ decision: 'ERROR' });
}

// Update gauge
pendingApprovals.set(await countPendingApprovals());
```

---

## Tracing (Production)

### OpenTelemetry Integration

```typescript
import { NodeSDK } from '@opentelemetry/sdk-node';
import { getNodeAutoInstrumentations } from '@opentelemetry/auto-instrumentations-node';
import { OTLPTraceExporter } from '@opentelemetry/exporter-trace-otlp-http';

const sdk = new NodeSDK({
  traceExporter: new OTLPTraceExporter({
    url: process.env.OTEL_EXPORTER_OTLP_ENDPOINT
  }),
  instrumentations: [getNodeAutoInstrumentations()]
});

sdk.start();
```

### Manual Spans

```typescript
import { trace, SpanStatusCode } from '@opentelemetry/api';

const tracer = trace.getTracer('atlas');

async function processRequest(request: IntentRequest) {
  return tracer.startActiveSpan('processRequest', async (span) => {
    try {
      span.setAttributes({
        'atlas.correlation_id': request.correlation_id,
        'atlas.agent_id': request.agent_id,
        'atlas.action': request.action
      });

      // Classification span
      const intent = await tracer.startActiveSpan('classify', async (classifySpan) => {
        const result = await classifier.classify(request);
        classifySpan.setAttributes({
          'atlas.intent_type': result.intent_type,
          'atlas.risk_level': result.base_risk
        });
        classifySpan.end();
        return result;
      });

      // Policy span
      const decision = await tracer.startActiveSpan('evaluate', async (policySpan) => {
        const result = await policyEngine.evaluate(intent);
        policySpan.setAttributes({
          'atlas.decision': result.outcome
        });
        policySpan.end();
        return result;
      });

      span.setStatus({ code: SpanStatusCode.OK });
      return decision;
    } catch (error) {
      span.setStatus({ code: SpanStatusCode.ERROR, message: error.message });
      throw error;
    } finally {
      span.end();
    }
  });
}
```

### Trace Context Propagation

```typescript
// Extract trace context from incoming request
const parentContext = propagation.extract(
  context.active(),
  req.headers,
  defaultTextMapGetter
);

// Use parent context for new spans
context.with(parentContext, () => {
  tracer.startActiveSpan('handle_request', async (span) => {
    // Processing...
  });
});

// Inject context into outgoing requests
const headers = {};
propagation.inject(context.active(), headers, defaultTextMapSetter);
fetch(url, { headers });
```

---

## Dashboard (PoC)

### Key Visualisations

1. **Request Timeline**
   - Real-time stream of events
   - Colour-coded by decision
   - Clickable for details

2. **Decision Distribution**
   - Pie chart: ALLOW / ALLOW_WITH_OBLIGATIONS / ESCALATE / DENY
   - Time-series: decisions per minute

3. **Latency**
   - P50, P95, P99 request duration
   - By intent type

4. **Pending Approvals**
   - Current count
   - Average time to decision
   - Timeout rate

### Implementation

```typescript
// Real-time updates via Server-Sent Events
app.get('/api/events/stream', (req, res) => {
  res.setHeader('Content-Type', 'text/event-stream');
  res.setHeader('Cache-Control', 'no-cache');

  const listener = (event: AuditEvent) => {
    res.write(`data: ${JSON.stringify(event)}\n\n`);
  };

  eventEmitter.on('audit', listener);

  req.on('close', () => {
    eventEmitter.off('audit', listener);
  });
});
```

---

## Alerting (Production)

### Alert Rules

| Alert | Condition | Severity |
|-------|-----------|----------|
| High Error Rate | error_rate > 5% for 5m | Critical |
| Slow Requests | p99 > 5s for 5m | Warning |
| Pending Approvals | count > 100 for 10m | Warning |
| Approval Timeout Rate | timeout_rate > 10% for 5m | Warning |
| Adapter Failures | adapter_error_rate > 10% for 5m | Critical |
| Token Refresh Failures | refresh_failures > 5 in 1h | Warning |

### Prometheus Alert Example

```yaml
groups:
  - name: atlas
    rules:
      - alert: HighErrorRate
        expr: |
          sum(rate(atlas_requests_total{status="error"}[5m]))
          /
          sum(rate(atlas_requests_total[5m]))
          > 0.05
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: High error rate in ATLAS
          description: Error rate is {{ $value | humanizePercentage }}

      - alert: SlowRequests
        expr: |
          histogram_quantile(0.99, rate(atlas_request_duration_seconds_bucket[5m])) > 5
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: ATLAS requests are slow
          description: P99 latency is {{ $value }}s
```

---

## Health Checks

### Endpoints

```typescript
// Liveness: Is the process running?
app.get('/health', (req, res) => {
  res.json({ status: 'ok', timestamp: new Date().toISOString() });
});

// Readiness: Can we handle requests?
app.get('/ready', async (req, res) => {
  const checks = {
    database: await checkDatabase(),
    truelayer: await checkTrueLayer()
  };

  const allHealthy = Object.values(checks).every(c => c === 'ok');

  res.status(allHealthy ? 200 : 503).json({
    status: allHealthy ? 'ready' : 'not_ready',
    checks,
    timestamp: new Date().toISOString()
  });
});
```

---

## Related Documents

- [Audit Ledger](./12-audit-ledger-and-export.md) — Event storage
- [API Spec](./05-api-spec.md) — Health endpoints
- [Runbook](./15-runbook-local-dev.md) — Accessing metrics
