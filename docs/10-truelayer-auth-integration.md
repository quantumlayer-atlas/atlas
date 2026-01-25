# TrueLayer Auth Integration

## OAuth 2.0 Flow for Banking Access

---

## Overview

This document specifies the TrueLayer integration for the Banking PoC. TrueLayer provides Open Banking APIs with a real OAuth 2.0 flow, allowing ATLAS to access account data and initiate payments through their sandbox environment.

**Key characteristics:**
- Real OAuth 2.0 with PKCE
- Sandbox environment (no real money)
- Mock bank for testing
- Production-compatible flow

---

## TrueLayer Sandbox Setup

### Prerequisites

1. Create a TrueLayer account at https://console.truelayer.com
2. Create a new application in sandbox mode
3. Note down:
   - `client_id`
   - `client_secret`
   - Redirect URI (configure as `http://localhost:3001/v1/truelayer/auth/callback`)

### Sandbox Configuration

```bash
# .env file
TRUELAYER_CLIENT_ID=sandbox-your-client-id
TRUELAYER_CLIENT_SECRET=your-client-secret
TRUELAYER_REDIRECT_URI=http://localhost:3001/v1/truelayer/auth/callback
TRUELAYER_ENV=sandbox
```

### Mock Bank Credentials

TrueLayer sandbox provides a mock bank for testing:

| Field | Value |
|-------|-------|
| Bank | "Mock UK Bank" |
| Username | `john` |
| Password | `doe` |
| OTP (if required) | `123456` |

---

## OAuth 2.0 Flow

### Flow Diagram

```
┌──────────┐     ┌──────────┐     ┌──────────────┐     ┌──────────┐
│  User    │     │  ATLAS   │     │  TrueLayer   │     │ Mock Bank│
└────┬─────┘     └────┬─────┘     └──────┬───────┘     └────┬─────┘
     │                │                   │                  │
     │ 1. Start auth  │                   │                  │
     │───────────────▶│                   │                  │
     │                │                   │                  │
     │                │ 2. Generate state │                  │
     │                │    + PKCE         │                  │
     │                │                   │                  │
     │ 3. Redirect    │                   │                  │
     │◀───────────────│                   │                  │
     │                │                   │                  │
     │ 4. Auth URL ──────────────────────▶│                  │
     │                │                   │                  │
     │                │                   │ 5. Bank selection│
     │                │                   │◀────────────────▶│
     │                │                   │                  │
     │                │                   │ 6. Login         │
     │                │                   │◀────────────────▶│
     │                │                   │                  │
     │                │                   │ 7. Consent       │
     │                │                   │◀────────────────▶│
     │                │                   │                  │
     │ 8. Callback with code              │                  │
     │◀───────────────────────────────────│                  │
     │                │                   │                  │
     │───────────────▶│                   │                  │
     │                │ 9. Exchange code  │                  │
     │                │──────────────────▶│                  │
     │                │                   │                  │
     │                │ 10. Access token  │                  │
     │                │◀──────────────────│                  │
     │                │                   │                  │
     │ 11. Success    │                   │                  │
     │◀───────────────│                   │                  │
     │                │                   │                  │
```

### Step-by-Step

#### Step 1-3: Initiate Authorization

**Endpoint:** `GET /v1/truelayer/auth/start?customer_ref=demo_customer`

```typescript
async function startAuth(customerRef: string): Promise<RedirectResponse> {
  // Generate state for CSRF protection
  const state = crypto.randomBytes(32).toString('hex');

  // Generate PKCE code verifier and challenge
  const codeVerifier = crypto.randomBytes(32).toString('base64url');
  const codeChallenge = crypto
    .createHash('sha256')
    .update(codeVerifier)
    .digest('base64url');

  // Store state and verifier (expires in 10 minutes)
  await storeAuthState(state, {
    customer_ref: customerRef,
    code_verifier: codeVerifier,
    created_at: Date.now(),
    expires_at: Date.now() + 10 * 60 * 1000
  });

  // Build authorization URL
  const authUrl = new URL('https://auth.truelayer-sandbox.com/');
  authUrl.searchParams.set('response_type', 'code');
  authUrl.searchParams.set('client_id', process.env.TRUELAYER_CLIENT_ID);
  authUrl.searchParams.set('redirect_uri', process.env.TRUELAYER_REDIRECT_URI);
  authUrl.searchParams.set('scope', 'accounts balance transactions payments');
  authUrl.searchParams.set('state', state);
  authUrl.searchParams.set('code_challenge', codeChallenge);
  authUrl.searchParams.set('code_challenge_method', 'S256');
  authUrl.searchParams.set('providers', 'uk-ob-all uk-oauth-all');

  return { redirect_url: authUrl.toString() };
}
```

#### Steps 4-7: User Consent Journey

User is redirected to TrueLayer Connect:
1. Selects their bank (Mock UK Bank for sandbox)
2. Logs in with bank credentials
3. Reviews and grants consent for:
   - Account access
   - Balance viewing
   - Transaction history
   - Payment initiation

#### Steps 8-10: Callback and Token Exchange

**Endpoint:** `GET /v1/truelayer/auth/callback?code=xxx&state=yyy`

```typescript
async function handleCallback(code: string, state: string): Promise<void> {
  // Validate state (CSRF protection)
  const authState = await getAuthState(state);
  if (!authState) {
    throw new SecurityError('Invalid or expired state parameter');
  }

  if (Date.now() > authState.expires_at) {
    await deleteAuthState(state);
    throw new SecurityError('Authorization request expired');
  }

  // Exchange code for tokens
  const tokenResponse = await fetch('https://auth.truelayer-sandbox.com/connect/token', {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: new URLSearchParams({
      grant_type: 'authorization_code',
      code: code,
      redirect_uri: process.env.TRUELAYER_REDIRECT_URI,
      client_id: process.env.TRUELAYER_CLIENT_ID,
      client_secret: process.env.TRUELAYER_CLIENT_SECRET,
      code_verifier: authState.code_verifier
    })
  });

  if (!tokenResponse.ok) {
    const error = await tokenResponse.json();
    throw new AuthError(`Token exchange failed: ${error.error_description}`);
  }

  const tokens = await tokenResponse.json();

  // Store tokens mapped to customer_ref
  await storeCustomerConnection(authState.customer_ref, {
    access_token: tokens.access_token,
    refresh_token: tokens.refresh_token,
    access_token_expires_at: new Date(Date.now() + tokens.expires_in * 1000).toISOString(),
    refresh_token_expires_at: new Date(Date.now() + 90 * 24 * 60 * 60 * 1000).toISOString(), // 90 days
    scopes: tokens.scope.split(' '),
    connected_at: new Date().toISOString()
  });

  // Clean up auth state
  await deleteAuthState(state);

  // Log to audit
  await auditLedger.log({
    event_type: 'TRUELAYER_CONNECTED',
    customer_ref: authState.customer_ref,
    data: { scopes: tokens.scope }
  });
}
```

---

## Token Management

### Token Storage

```typescript
interface CustomerConnection {
  customer_ref: string;
  access_token: string;         // Should be encrypted at rest
  refresh_token: string;        // Should be encrypted at rest
  access_token_expires_at: string;
  refresh_token_expires_at: string;
  scopes: string[];
  provider: string;
  connected_at: string;
  last_used_at?: string;
  status: 'ACTIVE' | 'EXPIRED' | 'REVOKED';
}
```

### Token Refresh

```typescript
async function refreshTokenIfNeeded(customerRef: string): Promise<string> {
  const connection = await getCustomerConnection(customerRef);

  if (!connection) {
    throw new NotFoundError('Customer not connected');
  }

  // Check if access token is still valid (with 5 minute buffer)
  const expiresAt = new Date(connection.access_token_expires_at);
  const bufferMs = 5 * 60 * 1000;

  if (Date.now() + bufferMs < expiresAt.getTime()) {
    return connection.access_token;
  }

  // Check if refresh token is expired
  const refreshExpiresAt = new Date(connection.refresh_token_expires_at);
  if (Date.now() > refreshExpiresAt.getTime()) {
    await updateConnectionStatus(customerRef, 'EXPIRED');
    throw new AuthError('Refresh token expired. Customer must re-authenticate.');
  }

  // Refresh the token
  const tokenResponse = await fetch('https://auth.truelayer-sandbox.com/connect/token', {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: new URLSearchParams({
      grant_type: 'refresh_token',
      refresh_token: connection.refresh_token,
      client_id: process.env.TRUELAYER_CLIENT_ID,
      client_secret: process.env.TRUELAYER_CLIENT_SECRET
    })
  });

  if (!tokenResponse.ok) {
    await updateConnectionStatus(customerRef, 'EXPIRED');
    throw new AuthError('Token refresh failed');
  }

  const tokens = await tokenResponse.json();

  // Update stored tokens
  await updateCustomerConnection(customerRef, {
    access_token: tokens.access_token,
    refresh_token: tokens.refresh_token || connection.refresh_token,
    access_token_expires_at: new Date(Date.now() + tokens.expires_in * 1000).toISOString()
  });

  await auditLedger.log({
    event_type: 'TOKEN_REFRESHED',
    customer_ref: customerRef
  });

  return tokens.access_token;
}
```

---

## Banking API Calls

### Get Balance

```typescript
async function getBalance(customerRef: string): Promise<Balance> {
  const accessToken = await refreshTokenIfNeeded(customerRef);

  const response = await fetch('https://api.truelayer-sandbox.com/data/v1/accounts', {
    headers: { 'Authorization': `Bearer ${accessToken}` }
  });

  if (!response.ok) {
    throw new AdapterError('Failed to fetch accounts');
  }

  const { results: accounts } = await response.json();

  // Get balance for first account (demo simplification)
  const balanceResponse = await fetch(
    `https://api.truelayer-sandbox.com/data/v1/accounts/${accounts[0].account_id}/balance`,
    { headers: { 'Authorization': `Bearer ${accessToken}` } }
  );

  const { results: balances } = await balanceResponse.json();

  return {
    account_id: accounts[0].account_id,
    current: balances[0].current,
    available: balances[0].available,
    currency: balances[0].currency,
    updated_at: balances[0].update_timestamp
  };
}
```

### Get Transactions

```typescript
async function getTransactions(
  customerRef: string,
  from: string,
  to: string
): Promise<Transaction[]> {
  const accessToken = await refreshTokenIfNeeded(customerRef);

  // Get accounts
  const accountsResponse = await fetch(
    'https://api.truelayer-sandbox.com/data/v1/accounts',
    { headers: { 'Authorization': `Bearer ${accessToken}` } }
  );

  const { results: accounts } = await accountsResponse.json();

  // Get transactions for first account
  const transactionsUrl = new URL(
    `https://api.truelayer-sandbox.com/data/v1/accounts/${accounts[0].account_id}/transactions`
  );
  transactionsUrl.searchParams.set('from', from);
  transactionsUrl.searchParams.set('to', to);

  const txnResponse = await fetch(transactionsUrl.toString(), {
    headers: { 'Authorization': `Bearer ${accessToken}` }
  });

  const { results: transactions } = await txnResponse.json();

  return transactions.map((txn: any) => ({
    transaction_id: txn.transaction_id,
    account_id: accounts[0].account_id,
    timestamp: txn.timestamp,
    amount: txn.amount,
    currency: txn.currency,
    transaction_type: txn.transaction_type,
    merchant_name: txn.merchant_name,
    description: txn.description,
    category: txn.transaction_category,
    reference: txn.reference
  }));
}
```

### Initiate Payment

```typescript
async function initiatePayment(
  customerRef: string,
  payment: PaymentRequest
): Promise<PaymentResult> {
  // For payments, we need a separate payment token
  // This is a simplified flow for the PoC

  const accessToken = await refreshTokenIfNeeded(customerRef);

  // Get account details for the payment source
  const accountsResponse = await fetch(
    'https://api.truelayer-sandbox.com/data/v1/accounts',
    { headers: { 'Authorization': `Bearer ${accessToken}` } }
  );
  const { results: accounts } = await accountsResponse.json();

  // Create payment (sandbox mode)
  const paymentResponse = await fetch(
    'https://api.truelayer-sandbox.com/single-immediate-payments',
    {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${accessToken}`,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        single_immediate_payment: {
          beneficiary: {
            name: payment.payee_name,
            // In sandbox, we use test account numbers
            account: {
              type: 'sort_code_account_number',
              sort_code: '040004',
              account_number: '12345678'
            }
          },
          amount: payment.amount * 100, // Convert to pence
          currency: payment.currency,
          reference: payment.reference || 'ATLAS Payment'
        }
      })
    }
  );

  if (!paymentResponse.ok) {
    const error = await paymentResponse.json();
    throw new AdapterError(`Payment initiation failed: ${error.error}`);
  }

  const paymentResult = await paymentResponse.json();

  return {
    payment_id: paymentResult.single_immediate_payment_id,
    status: 'INITIATED',
    amount: payment.amount,
    currency: payment.currency,
    payee_name: payment.payee_name,
    created_at: new Date().toISOString(),
    status_url: paymentResult.status_uri
  };
}
```

---

## Security Considerations

### State Parameter (CSRF Protection)

- State is cryptographically random (32 bytes)
- State is stored server-side with expiry
- State is verified on callback before any processing
- State is single-use (deleted after verification)

### PKCE (Proof Key for Code Exchange)

- Prevents authorization code interception attacks
- Code verifier is stored server-side, never sent to TrueLayer
- Only code challenge (hash) is sent in authorization URL
- Code verifier is sent during token exchange

### Token Storage

| Consideration | PoC Approach | Production Requirement |
|---------------|--------------|----------------------|
| Encryption | Plain text in SQLite | Encrypt with AES-256-GCM |
| Key management | N/A | HSM or cloud KMS |
| Access logging | Audit log | Enhanced access audit |
| Token rotation | On refresh | On refresh + periodic |

---

## Error Handling

### Error Types

| Error | Cause | Response |
|-------|-------|----------|
| `STATE_INVALID` | CSRF attack or expired state | Redirect to error page |
| `CONSENT_DENIED` | User denied consent | Mark as not connected |
| `TOKEN_EXCHANGE_FAILED` | Invalid code or client credentials | Log and retry |
| `TOKEN_REFRESH_FAILED` | Expired refresh token | Mark as expired, require re-auth |
| `API_ERROR` | TrueLayer API error | Return adapter error |
| `RATE_LIMITED` | Too many requests | Backoff and retry |

### Retry Strategy

```typescript
async function withRetry<T>(
  fn: () => Promise<T>,
  maxRetries: number = 3
): Promise<T> {
  let lastError: Error;

  for (let attempt = 1; attempt <= maxRetries; attempt++) {
    try {
      return await fn();
    } catch (error) {
      lastError = error;

      if (!isRetryable(error)) {
        throw error;
      }

      const backoffMs = Math.pow(2, attempt) * 100;
      await sleep(backoffMs);
    }
  }

  throw lastError;
}

function isRetryable(error: Error): boolean {
  return error instanceof RateLimitError ||
         error instanceof NetworkError ||
         error instanceof TimeoutError;
}
```

---

## Testing

### Unit Tests

```typescript
describe('TrueLayerAuth', () => {
  describe('startAuth', () => {
    it('should generate valid authorization URL', async () => {
      const result = await startAuth('test_customer');

      const url = new URL(result.redirect_url);
      expect(url.hostname).toBe('auth.truelayer-sandbox.com');
      expect(url.searchParams.get('response_type')).toBe('code');
      expect(url.searchParams.get('state')).toHaveLength(64);
      expect(url.searchParams.get('code_challenge')).toBeDefined();
    });
  });

  describe('handleCallback', () => {
    it('should reject invalid state', async () => {
      await expect(handleCallback('code', 'invalid_state'))
        .rejects.toThrow('Invalid or expired state');
    });

    it('should exchange code for tokens', async () => {
      // Setup valid state
      const state = await setupTestState('test_customer');

      // Mock token endpoint
      mockTrueLayerTokenEndpoint({
        access_token: 'test_access',
        refresh_token: 'test_refresh',
        expires_in: 3600
      });

      await handleCallback('valid_code', state);

      const connection = await getCustomerConnection('test_customer');
      expect(connection.access_token).toBe('test_access');
    });
  });
});
```

### Integration Tests

```typescript
describe('TrueLayer Integration', () => {
  // These tests require TrueLayer sandbox credentials

  it('should complete full OAuth flow', async () => {
    // 1. Start auth
    const authResult = await startAuth('integration_test');

    // 2. Simulate user consent (in real test, use Playwright/Puppeteer)
    // ...

    // 3. Verify connection stored
    const connection = await getCustomerConnection('integration_test');
    expect(connection.status).toBe('ACTIVE');
  });

  it('should fetch balance after connection', async () => {
    // Assumes test customer is already connected
    const balance = await getBalance('integration_test');

    expect(balance.current).toBeGreaterThanOrEqual(0);
    expect(balance.currency).toBe('GBP');
  });
});
```

---

## Related Documents

- [API Spec](./05-api-spec.md) — TrueLayer endpoints
- [Security Threat Model](./11-security-threat-model-lite.md) — OAuth threats
- [Data Models](./06-data-models.md) — CustomerConnection schema
- [Runbook](./15-runbook-local-dev.md) — TrueLayer setup instructions
