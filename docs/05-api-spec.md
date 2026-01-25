# API Specification

## ATLAS Governance API — v1

---

## Overview

This document specifies all HTTP endpoints exposed by the ATLAS governance layer.

**Base URL:** `http://localhost:3001` (development)

**Authentication:**
- Agent endpoints: API key in `X-API-Key` header
- Human endpoints: Bearer token or session cookie (simplified for PoC)
- Admin endpoints: Bearer token or session cookie

**Content Type:** `application/json`

---

## Common Headers

### Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-API-Key` | Agent endpoints | Agent authentication key |
| `Authorization` | Human/Admin | Bearer token |
| `X-Correlation-ID` | Optional | Client-provided correlation ID; generated if absent |
| `Content-Type` | POST/PUT | `application/json` |

### Response Headers

| Header | Description |
|--------|-------------|
| `X-Correlation-ID` | Correlation ID for request tracing |
| `X-Request-ID` | Unique request identifier |

---

## Error Response Format

All error responses follow this structure:

```json
{
  "error": {
    "code": "INVALID_REQUEST",
    "message": "Human-readable error message",
    "details": {
      "field": "additional context"
    }
  },
  "correlation_id": "corr_abc123",
  "timestamp": "2025-02-15T10:30:00Z"
}
```

### Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `INVALID_REQUEST` | 400 | Malformed request body |
| `INVALID_ACTION` | 400 | Unrecognised action type |
| `UNAUTHORIZED` | 401 | Missing or invalid credentials |
| `FORBIDDEN` | 403 | Valid credentials but insufficient permissions |
| `NOT_FOUND` | 404 | Resource not found |
| `CONFLICT` | 409 | State conflict (e.g., decision already submitted) |
| `RATE_LIMITED` | 429 | Too many requests |
| `INTERNAL_ERROR` | 500 | Server error |
| `ADAPTER_ERROR` | 502 | Downstream service error |
| `TIMEOUT` | 504 | Request timeout |

---

## Agent Endpoints

### POST /v1/agent/request

Submit an action request on behalf of a customer.

**Authentication:** API key required

**Request Body:**

```json
{
  "action": "balance.get",
  "customer_ref": "cust_demo_001",
  "params": {},
  "metadata": {
    "session_id": "sess_xyz",
    "device_type": "voice_assistant"
  }
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `action` | string | Yes | Action identifier (e.g., `balance.get`, `transactions.list`, `payment.initiate`) |
| `customer_ref` | string | Yes | Customer reference for token lookup |
| `params` | object | No | Action-specific parameters |
| `metadata` | object | No | Additional context (not used for policy decisions) |

**Action-Specific Params:**

| Action | Params |
|--------|--------|
| `balance.get` | `{}` |
| `transactions.list` | `{ "from": "2025-01-01", "to": "2025-02-01" }` |
| `payment.initiate` | `{ "payee_name": "John", "amount": 50.00, "currency": "GBP", "reference": "Dinner" }` |

**Response — Immediate Success (LOW risk):**

HTTP 200 OK

```json
{
  "correlation_id": "corr_abc123",
  "status": "COMPLETED",
  "decision": "ALLOW",
  "risk_level": "LOW",
  "result": {
    "balance": {
      "current": 1234.56,
      "available": 1200.00,
      "currency": "GBP"
    }
  },
  "timestamp": "2025-02-15T10:30:00Z"
}
```

**Response — Sanitised Success (MEDIUM risk):**

HTTP 200 OK

```json
{
  "correlation_id": "corr_def456",
  "status": "COMPLETED",
  "decision": "ALLOW_WITH_OBLIGATIONS",
  "risk_level": "MEDIUM",
  "obligations_applied": ["VEIL_REDACT_MERCHANT", "VEIL_REDACT_REFERENCE"],
  "result": {
    "transactions": [
      {
        "transaction_id": "txn_001",
        "date": "2025-02-10",
        "amount": -42.50,
        "currency": "GBP",
        "merchant_name": "[REDACTED]",
        "description": "[REDACTED]",
        "category": "EATING_OUT",
        "reference": "[REDACTED]"
      }
    ],
    "summary": {
      "period": "2025-02",
      "total_in": 2500.00,
      "total_out": -1823.45
    }
  },
  "timestamp": "2025-02-15T10:30:00Z"
}
```

**Response — Pending Approval (HIGH risk):**

HTTP 202 Accepted

```json
{
  "correlation_id": "corr_ghi789",
  "status": "PENDING_APPROVAL",
  "decision": "ESCALATE",
  "risk_level": "HIGH",
  "message": "This action requires human approval. Please wait for authorisation.",
  "expires_at": "2025-02-15T10:35:00Z",
  "poll_url": "/v1/agent/request/corr_ghi789/status",
  "timestamp": "2025-02-15T10:30:00Z"
}
```

**Response — Denied:**

HTTP 200 OK (not 403, since this is a business decision not an auth error)

```json
{
  "correlation_id": "corr_jkl012",
  "status": "DENIED",
  "decision": "DENY",
  "risk_level": "HIGH",
  "reason": "Payment amount exceeds agent limit",
  "timestamp": "2025-02-15T10:30:00Z"
}
```

---

### GET /v1/agent/request/{correlation_id}/status

Poll for the status of a pending request.

**Authentication:** API key required (same agent that submitted the request)

**Response — Still Pending:**

HTTP 200 OK

```json
{
  "correlation_id": "corr_ghi789",
  "status": "PENDING_APPROVAL",
  "message": "Awaiting human approval",
  "expires_at": "2025-02-15T10:35:00Z",
  "timestamp": "2025-02-15T10:31:00Z"
}
```

**Response — Approved and Completed:**

HTTP 200 OK

```json
{
  "correlation_id": "corr_ghi789",
  "status": "COMPLETED",
  "decision": "ALLOW",
  "result": {
    "payment": {
      "payment_id": "pay_abc123",
      "status": "INITIATED",
      "amount": 50.00,
      "currency": "GBP",
      "payee_name": "John"
    }
  },
  "timestamp": "2025-02-15T10:32:00Z"
}
```

**Response — Denied or Timeout:**

HTTP 200 OK

```json
{
  "correlation_id": "corr_ghi789",
  "status": "REJECTED",
  "reason": "Human operator denied the request",
  "timestamp": "2025-02-15T10:32:00Z"
}
```

---

## Human Operator Endpoints

### GET /v1/human/requests

List pending requests awaiting human approval.

**Authentication:** Bearer token required

**Query Parameters:**

| Param | Type | Description |
|-------|------|-------------|
| `status` | string | Filter by status: `PENDING`, `APPROVED`, `DENIED`, `EXPIRED` |
| `limit` | integer | Max results (default: 20) |
| `offset` | integer | Pagination offset |

**Response:**

HTTP 200 OK

```json
{
  "requests": [
    {
      "correlation_id": "corr_ghi789",
      "agent_id": "alexa_agent_001",
      "customer_ref": "cust_demo_001",
      "action": "payment.initiate",
      "params": {
        "payee_name": "John",
        "amount": 50.00,
        "currency": "GBP"
      },
      "risk_level": "HIGH",
      "status": "PENDING",
      "created_at": "2025-02-15T10:30:00Z",
      "expires_at": "2025-02-15T10:35:00Z"
    }
  ],
  "total": 1,
  "limit": 20,
  "offset": 0
}
```

---

### GET /v1/human/requests/{correlation_id}

Get details of a specific request.

**Authentication:** Bearer token required

**Response:**

HTTP 200 OK

```json
{
  "correlation_id": "corr_ghi789",
  "agent_id": "alexa_agent_001",
  "agent_name": "Alexa Voice Agent",
  "customer_ref": "cust_demo_001",
  "action": "payment.initiate",
  "intent_type": "PAYMENT_INITIATION",
  "params": {
    "payee_name": "John",
    "amount": 50.00,
    "currency": "GBP",
    "reference": "Dinner"
  },
  "risk_level": "HIGH",
  "risk_factors": [
    "Payment initiation is always HIGH risk",
    "Agent is not in trusted agent list"
  ],
  "status": "PENDING",
  "created_at": "2025-02-15T10:30:00Z",
  "expires_at": "2025-02-15T10:35:00Z",
  "timeline": [
    {
      "event": "REQUEST_RECEIVED",
      "timestamp": "2025-02-15T10:30:00.123Z"
    },
    {
      "event": "INTENT_CLASSIFIED",
      "timestamp": "2025-02-15T10:30:00.145Z",
      "data": { "intent_type": "PAYMENT_INITIATION" }
    },
    {
      "event": "DECISION_MADE",
      "timestamp": "2025-02-15T10:30:00.167Z",
      "data": { "decision": "ESCALATE" }
    }
  ]
}
```

---

### POST /v1/human/requests/{correlation_id}/decision

Submit approval or denial for a pending request.

**Authentication:** Bearer token required

**Request Body:**

```json
{
  "decision": "APPROVED",
  "reason": "Customer confirmed via phone call"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `decision` | string | Yes | `APPROVED` or `DENIED` |
| `reason` | string | No | Explanation for the decision |

**Response — Success:**

HTTP 200 OK

```json
{
  "correlation_id": "corr_ghi789",
  "status": "DECISION_RECORDED",
  "decision": "APPROVED",
  "user_id": "operator@bank.com",
  "reason": "Customer confirmed via phone call",
  "timestamp": "2025-02-15T10:32:00Z",
  "next_state": "EXECUTING"
}
```

**Response — Already Decided:**

HTTP 409 Conflict

```json
{
  "error": {
    "code": "CONFLICT",
    "message": "Decision already submitted for this request"
  },
  "existing_decision": "APPROVED",
  "decided_at": "2025-02-15T10:32:00Z"
}
```

**Response — Expired:**

HTTP 410 Gone

```json
{
  "error": {
    "code": "EXPIRED",
    "message": "Request has expired and can no longer be approved"
  },
  "expired_at": "2025-02-15T10:35:00Z"
}
```

---

## Audit Endpoints

### GET /v1/audit/events

Query audit events with filtering.

**Authentication:** Bearer token required

**Query Parameters:**

| Param | Type | Description |
|-------|------|-------------|
| `correlation_id` | string | Filter by correlation ID |
| `agent_id` | string | Filter by agent ID |
| `customer_ref` | string | Filter by customer reference |
| `event_type` | string | Filter by event type |
| `from` | ISO datetime | Start of time range |
| `to` | ISO datetime | End of time range |
| `limit` | integer | Max results (default: 100) |
| `offset` | integer | Pagination offset |

**Response:**

HTTP 200 OK

```json
{
  "events": [
    {
      "event_id": "evt_001",
      "correlation_id": "corr_ghi789",
      "event_type": "REQUEST_RECEIVED",
      "agent_id": "alexa_agent_001",
      "customer_ref": "cust_demo_001",
      "timestamp": "2025-02-15T10:30:00.123Z",
      "data": {
        "action": "payment.initiate",
        "source_ip": "192.168.1.100"
      }
    },
    {
      "event_id": "evt_002",
      "correlation_id": "corr_ghi789",
      "event_type": "INTENT_CLASSIFIED",
      "agent_id": "alexa_agent_001",
      "customer_ref": "cust_demo_001",
      "timestamp": "2025-02-15T10:30:00.145Z",
      "data": {
        "intent_type": "PAYMENT_INITIATION",
        "risk_level": "HIGH"
      }
    }
  ],
  "total": 8,
  "limit": 100,
  "offset": 0
}
```

---

### GET /v1/audit/export

Export audit events in JSON or CSV format.

**Authentication:** Bearer token required

**Query Parameters:**

| Param | Type | Description |
|-------|------|-------------|
| `format` | string | `json` or `csv` (default: `json`) |
| `correlation_id` | string | Filter by correlation ID |
| `from` | ISO datetime | Start of time range |
| `to` | ISO datetime | End of time range |

**Response — JSON:**

HTTP 200 OK
Content-Type: application/json
Content-Disposition: attachment; filename="audit_export_20250215.json"

```json
{
  "export_metadata": {
    "generated_at": "2025-02-15T11:00:00Z",
    "generated_by": "operator@bank.com",
    "filters": {
      "from": "2025-02-15T00:00:00Z",
      "to": "2025-02-15T23:59:59Z"
    },
    "total_events": 42
  },
  "events": [
    { "...": "..." }
  ]
}
```

**Response — CSV:**

HTTP 200 OK
Content-Type: text/csv
Content-Disposition: attachment; filename="audit_export_20250215.csv"

```csv
event_id,correlation_id,event_type,agent_id,customer_ref,timestamp,data
evt_001,corr_ghi789,REQUEST_RECEIVED,alexa_agent_001,cust_demo_001,2025-02-15T10:30:00.123Z,"{""action"":""payment.initiate""}"
evt_002,corr_ghi789,INTENT_CLASSIFIED,alexa_agent_001,cust_demo_001,2025-02-15T10:30:00.145Z,"{""intent_type"":""PAYMENT_INITIATION""}"
```

---

## TrueLayer Integration Endpoints

### GET /v1/truelayer/auth/start

Initiate TrueLayer OAuth flow for a customer.

**Authentication:** None (customer-facing)

**Query Parameters:**

| Param | Type | Required | Description |
|-------|------|----------|-------------|
| `customer_ref` | string | Yes | Customer reference to associate with connection |
| `redirect_uri` | string | No | Override callback URI |

**Response:**

HTTP 302 Redirect

Location: `https://auth.truelayer-sandbox.com/connect?client_id=...&scope=...&state=...`

---

### GET /v1/truelayer/auth/callback

OAuth callback handler. Not called directly by users.

**Query Parameters:**

| Param | Type | Description |
|-------|------|-------------|
| `code` | string | Authorization code from TrueLayer |
| `state` | string | State parameter for CSRF protection |
| `error` | string | Error code if consent denied |

**Response — Success:**

HTTP 302 Redirect to success page

**Response — Error:**

HTTP 302 Redirect to error page

---

### GET /v1/truelayer/status

Check TrueLayer connection status for a customer.

**Authentication:** Bearer token required

**Query Parameters:**

| Param | Type | Required | Description |
|-------|------|----------|-------------|
| `customer_ref` | string | Yes | Customer reference |

**Response — Connected:**

HTTP 200 OK

```json
{
  "customer_ref": "cust_demo_001",
  "status": "CONNECTED",
  "connected_at": "2025-02-14T09:00:00Z",
  "expires_at": "2025-02-14T10:00:00Z",
  "provider": "mock-bank-uk",
  "scopes": ["accounts", "balance", "transactions", "payments"]
}
```

**Response — Not Connected:**

HTTP 200 OK

```json
{
  "customer_ref": "cust_demo_001",
  "status": "NOT_CONNECTED",
  "connect_url": "/v1/truelayer/auth/start?customer_ref=cust_demo_001"
}
```

**Response — Expired:**

HTTP 200 OK

```json
{
  "customer_ref": "cust_demo_001",
  "status": "EXPIRED",
  "expired_at": "2025-02-14T10:00:00Z",
  "connect_url": "/v1/truelayer/auth/start?customer_ref=cust_demo_001"
}
```

---

### POST /v1/truelayer/refresh

Manually trigger token refresh for a customer.

**Authentication:** Bearer token required

**Request Body:**

```json
{
  "customer_ref": "cust_demo_001"
}
```

**Response — Success:**

HTTP 200 OK

```json
{
  "customer_ref": "cust_demo_001",
  "status": "REFRESHED",
  "expires_at": "2025-02-15T11:00:00Z"
}
```

**Response — Cannot Refresh:**

HTTP 400 Bad Request

```json
{
  "error": {
    "code": "REFRESH_FAILED",
    "message": "Refresh token expired. Customer must re-authenticate."
  }
}
```

---

## Health & Diagnostics

### GET /health

Basic health check.

**Authentication:** None

**Response:**

HTTP 200 OK

```json
{
  "status": "ok",
  "timestamp": "2025-02-15T10:30:00Z"
}
```

---

### GET /ready

Readiness check including dependencies.

**Authentication:** None

**Response — Ready:**

HTTP 200 OK

```json
{
  "status": "ready",
  "checks": {
    "database": "ok",
    "truelayer": "ok"
  },
  "timestamp": "2025-02-15T10:30:00Z"
}
```

**Response — Not Ready:**

HTTP 503 Service Unavailable

```json
{
  "status": "not_ready",
  "checks": {
    "database": "ok",
    "truelayer": "unreachable"
  },
  "timestamp": "2025-02-15T10:30:00Z"
}
```

---

## Related Documents

- [Data Models](./06-data-models.md) — Request/response schemas
- [Policy Engine](./07-policy-engine.md) — Decision logic
- [TrueLayer Auth](./10-truelayer-auth-integration.md) — OAuth flow details
- [Audit Ledger](./12-audit-ledger-and-export.md) — Event types and storage
