# Runbook: Local Development

## Setup, Configuration, and Running the Demo

---

## Prerequisites

### Required Software

| Software | Version | Purpose |
|----------|---------|---------|
| Node.js | 20 LTS | Runtime |
| npm | 10+ | Package manager |
| Git | 2.40+ | Version control |
| SQLite | 3.40+ | Database (usually pre-installed) |

### Optional Software

| Software | Purpose |
|----------|---------|
| VS Code | Recommended IDE |
| Postman | API testing |
| TablePlus | SQLite browser |

---

## Initial Setup

### 1. Clone Repository

```bash
git clone https://github.com/quantumlayer/atlas-poc.git
cd atlas-poc
```

### 2. Install Dependencies

```bash
npm install
```

### 3. Configure Environment

Create `.env` file from template:

```bash
cp .env.example .env
```

Edit `.env` with your values:

```bash
# Server
PORT=3001
NODE_ENV=development

# TrueLayer (Sandbox)
TRUELAYER_CLIENT_ID=sandbox-your-client-id
TRUELAYER_CLIENT_SECRET=your-client-secret
TRUELAYER_REDIRECT_URI=http://localhost:3001/v1/truelayer/auth/callback
TRUELAYER_ENV=sandbox

# Agent Authentication
DEMO_AGENT_API_KEY=demo_key_12345

# Database
DATABASE_PATH=./data/atlas.db

# Logging
LOG_LEVEL=debug
```

### 4. Get TrueLayer Credentials

1. Go to https://console.truelayer.com
2. Create an account or log in
3. Create a new application in **Sandbox** mode
4. Copy `client_id` and `client_secret`
5. Add redirect URI: `http://localhost:3001/v1/truelayer/auth/callback`
6. Enable scopes: `accounts`, `balance`, `transactions`, `payments`

### 5. Initialize Database

```bash
npm run db:init
```

This creates `./data/atlas.db` with all required tables.

---

## Running the Application

### Start Backend

```bash
npm run dev
```

Backend runs at http://localhost:3001

**Expected output:**
```
[info] Starting ATLAS server...
[info] Database connected: ./data/atlas.db
[info] Server listening on port 3001
[info] Health check: http://localhost:3001/health
```

### Start Dashboard (separate terminal)

```bash
cd dashboard
npm install
npm run dev
```

Dashboard runs at http://localhost:3000

### Verify Setup

```bash
# Check backend health
curl http://localhost:3001/health
# Expected: {"status":"ok","timestamp":"..."}

# Check readiness
curl http://localhost:3001/ready
# Expected: {"status":"ready","checks":{"database":"ok"}}
```

---

## TrueLayer Setup (Pre-Demo)

### Connect Demo Customer

1. Open browser: http://localhost:3001/v1/truelayer/auth/start?customer_ref=demo_customer

2. You'll be redirected to TrueLayer Connect

3. Select "Mock UK Bank" from the bank list

4. Log in with sandbox credentials:
   - Username: `john`
   - Password: `doe`

5. Grant consent for all requested permissions

6. You'll be redirected back to ATLAS with "Connected" message

### Verify Connection

```bash
curl http://localhost:3001/v1/truelayer/status?customer_ref=demo_customer
```

**Expected response:**
```json
{
  "customer_ref": "demo_customer",
  "status": "CONNECTED",
  "connected_at": "2025-02-15T10:00:00Z",
  "provider": "mock-bank-uk",
  "scopes": ["accounts", "balance", "transactions", "payments"]
}
```

---

## Running the Demo

### Using the Dashboard

1. Open http://localhost:3000

2. **Agent Simulator** panel:
   - Click "Check Balance" → See balance returned
   - Click "View Transactions" → See sanitised transactions
   - Click "Pay £50" → See request go to approval queue

3. **Timeline** panel:
   - Watch events appear in real-time
   - Click on events to see details

4. **Approval Queue** panel:
   - See pending payment request
   - Click "Approve" or "Deny"
   - Watch result in timeline

5. **Export**:
   - Click "Export JSON" or "Export CSV"
   - Check downloaded file

### Using cURL

#### Balance Check

```bash
curl -X POST http://localhost:3001/v1/agent/request \
  -H "Content-Type: application/json" \
  -H "X-API-Key: demo_key_12345" \
  -d '{
    "action": "balance.get",
    "customer_ref": "demo_customer"
  }'
```

#### Transaction History

```bash
curl -X POST http://localhost:3001/v1/agent/request \
  -H "Content-Type: application/json" \
  -H "X-API-Key: demo_key_12345" \
  -d '{
    "action": "transactions.list",
    "customer_ref": "demo_customer",
    "params": {
      "from": "2025-01-01",
      "to": "2025-02-28"
    }
  }'
```

#### Payment Initiation

```bash
curl -X POST http://localhost:3001/v1/agent/request \
  -H "Content-Type: application/json" \
  -H "X-API-Key: demo_key_12345" \
  -d '{
    "action": "payment.initiate",
    "customer_ref": "demo_customer",
    "params": {
      "payee_name": "John Smith",
      "amount": 50.00,
      "currency": "GBP",
      "reference": "Demo payment"
    }
  }'
```

#### Approve Payment

First, get the correlation_id from the payment response, then:

```bash
curl -X POST http://localhost:3001/v1/human/requests/{correlation_id}/decision \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer demo_operator" \
  -d '{
    "decision": "APPROVED",
    "reason": "Demo approval"
  }'
```

#### Export Audit Log

```bash
# JSON format
curl "http://localhost:3001/v1/audit/export?format=json" \
  -H "Authorization: Bearer demo_operator" \
  -o audit_export.json

# CSV format
curl "http://localhost:3001/v1/audit/export?format=csv" \
  -H "Authorization: Bearer demo_operator" \
  -o audit_export.csv
```

---

## Resetting Demo State

### Clear All Data

```bash
npm run demo:reset
```

This will:
- Delete all workflows
- Delete all audit events
- Keep customer connections (TrueLayer tokens)

### Full Reset (Including Tokens)

```bash
rm ./data/atlas.db
npm run db:init
```

You'll need to re-connect TrueLayer after a full reset.

---

## Troubleshooting

### TrueLayer OAuth Fails

**Symptom:** Redirect to error page after bank selection

**Possible causes:**
1. Client ID/secret incorrect → Check `.env`
2. Redirect URI mismatch → Must exactly match TrueLayer console
3. Sandbox not enabled → Create new app in sandbox mode

**Debug:**
```bash
curl http://localhost:3001/v1/truelayer/status?customer_ref=demo_customer
```

### Token Expired

**Symptom:** "Token expired" error on API calls

**Solution:**
```bash
# Trigger refresh
curl -X POST http://localhost:3001/v1/truelayer/refresh \
  -H "Content-Type: application/json" \
  -d '{"customer_ref": "demo_customer"}'
```

If refresh fails, customer must re-authenticate.

### Database Locked

**Symptom:** "SQLITE_BUSY" errors

**Solution:**
```bash
# Kill any lingering processes
pkill -f "node.*atlas"

# Restart
npm run dev
```

### Port Already in Use

**Symptom:** "EADDRINUSE" error on startup

**Solution:**
```bash
# Find process using port
lsof -i :3001

# Kill it
kill -9 <PID>

# Or use different port
PORT=3002 npm run dev
```

### API Key Rejected

**Symptom:** 401 Unauthorized on agent requests

**Solution:**
1. Check `X-API-Key` header is present
2. Verify key matches `DEMO_AGENT_API_KEY` in `.env`
3. No extra whitespace in key

---

## Development Commands

| Command | Description |
|---------|-------------|
| `npm run dev` | Start backend in development mode |
| `npm run build` | Build for production |
| `npm run test` | Run all tests |
| `npm run test:watch` | Run tests in watch mode |
| `npm run lint` | Run ESLint |
| `npm run format` | Format code with Prettier |
| `npm run db:init` | Initialize database |
| `npm run demo:reset` | Reset demo state |

---

## Logs

### View Live Logs

Logs are written to stdout in JSON format:

```bash
npm run dev 2>&1 | jq .
```

### Filter by Level

```bash
npm run dev 2>&1 | jq 'select(.level == "error")'
```

### Filter by Correlation ID

```bash
npm run dev 2>&1 | jq 'select(.correlation_id == "corr_abc123")'
```

---

## Environment Variables Reference

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `PORT` | No | 3001 | Server port |
| `NODE_ENV` | No | development | Environment |
| `TRUELAYER_CLIENT_ID` | Yes | - | TrueLayer client ID |
| `TRUELAYER_CLIENT_SECRET` | Yes | - | TrueLayer client secret |
| `TRUELAYER_REDIRECT_URI` | Yes | - | OAuth callback URL |
| `TRUELAYER_ENV` | No | sandbox | TrueLayer environment |
| `DEMO_AGENT_API_KEY` | Yes | - | API key for demo agent |
| `DATABASE_PATH` | No | ./data/atlas.db | SQLite database path |
| `LOG_LEVEL` | No | info | Logging level |
| `APPROVAL_TIMEOUT_MS` | No | 300000 | Approval timeout (5 min) |

---

## Related Documents

- [Demo Script](./04-demo-script.md) — Timed walkthrough
- [API Spec](./05-api-spec.md) — Endpoint details
- [TrueLayer Auth](./10-truelayer-auth-integration.md) — OAuth flow
- [Build Plan](./14-build-plan-week-by-week.md) — Development schedule
