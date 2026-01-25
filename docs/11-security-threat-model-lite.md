# Security Threat Model (Lite)

## PoC Security Considerations

---

## Overview

This document identifies security threats relevant to the ATLAS Banking PoC and specifies mitigations. This is a "lite" threat model focused on demo-scope risks; production deployment requires a comprehensive security review.

---

## Threat Actors

| Actor | Capability | Motivation |
|-------|------------|------------|
| **Malicious Agent** | API access, crafted payloads | Data exfiltration, unauthorised transactions |
| **Compromised Operator** | Dashboard access, approval authority | Fraudulent approvals, data theft |
| **External Attacker** | Network access, web vulnerabilities | System compromise, data breach |
| **Insider Threat** | Code/config access | Backdoors, policy bypass |

---

## Threat Categories

### 1. Authentication & Authorization Threats

#### T1.1: Agent Credential Theft

**Threat:** Attacker obtains agent API key and impersonates legitimate agent.

**Impact:** Unauthorised requests on behalf of customers.

**Mitigations:**
- [ ] API keys transmitted only over TLS
- [ ] API keys hashed in storage (bcrypt)
- [ ] Rate limiting per API key
- [ ] API key rotation capability
- [ ] Anomaly detection on usage patterns (production)

#### T1.2: Session Hijacking (Operator)

**Threat:** Attacker steals operator session and submits fraudulent approvals.

**Impact:** Unauthorised payment approvals.

**Mitigations (PoC):**
- [ ] Session tokens with short expiry
- [ ] Secure cookie flags (HttpOnly, Secure, SameSite)

**Mitigations (Production):**
- [ ] Multi-factor authentication
- [ ] Session binding to IP/device
- [ ] Step-up authentication for approvals

---

### 2. OAuth/TrueLayer Threats

#### T2.1: CSRF on OAuth Callback

**Threat:** Attacker tricks user into completing OAuth flow for attacker-controlled account.

**Impact:** Attacker gains access to victim's bank account via ATLAS.

**Mitigations:**
- [x] State parameter with cryptographic random value
- [x] State stored server-side with expiry
- [x] State validated before token exchange
- [x] State is single-use

#### T2.2: Authorization Code Interception

**Threat:** Attacker intercepts authorization code and exchanges it for tokens.

**Impact:** Attacker obtains access to victim's bank account.

**Mitigations:**
- [x] PKCE (Proof Key for Code Exchange)
- [x] Code verifier never transmitted to TrueLayer until exchange
- [x] Short code lifetime (enforced by TrueLayer)

#### T2.3: Token Theft

**Threat:** Attacker obtains access/refresh tokens from storage or transit.

**Impact:** Attacker can access banking APIs directly.

**Mitigations (PoC):**
- [ ] Tokens stored in database (not encrypted - demo only)
- [ ] Access tokens short-lived (1 hour)
- [ ] TLS for all token transmission

**Mitigations (Production):**
- [ ] Tokens encrypted at rest (AES-256-GCM)
- [ ] Encryption keys in HSM/KMS
- [ ] Token binding to ATLAS instance
- [ ] Refresh token rotation

#### T2.4: Open Redirect

**Threat:** Attacker manipulates redirect_uri to capture authorization code.

**Impact:** Authorization code stolen.

**Mitigations:**
- [x] Redirect URI is hardcoded, not user-controllable
- [x] TrueLayer validates redirect_uri matches registered value

---

### 3. Input Validation Threats

#### T3.1: Prompt Injection

**Threat:** Agent sends crafted action/params attempting to manipulate classification.

**Impact:** High-risk action misclassified as low-risk.

**Mitigations:**
- [x] Deterministic pattern matching (no LLM in classification)
- [x] Unknown intents default to HIGH risk
- [x] Strict schema validation on all inputs
- [x] No user input in policy evaluation expressions

#### T3.2: SQL Injection

**Threat:** Attacker injects SQL via agent request parameters.

**Impact:** Data breach, data manipulation.

**Mitigations:**
- [x] Parameterised queries only
- [x] ORM with parameter binding
- [x] No raw SQL with string concatenation

#### T3.3: JSON Injection

**Threat:** Attacker crafts JSON to bypass validation or corrupt data.

**Impact:** Policy bypass, data corruption.

**Mitigations:**
- [x] JSON schema validation on all inputs
- [x] Strict parsing (no JSON5, no comments)
- [x] Size limits on request bodies

---

### 4. Replay & Race Condition Threats

#### T4.1: Request Replay

**Threat:** Attacker captures and replays a valid request.

**Impact:** Duplicate transactions, approval bypass.

**Mitigations:**
- [x] Correlation ID uniqueness check
- [ ] Request timestamp validation (within 5 minutes)
- [ ] Idempotency keys for payment requests (production)

#### T4.2: Approval Race Condition

**Threat:** Attacker submits multiple approval requests simultaneously.

**Impact:** Duplicate approvals, inconsistent state.

**Mitigations:**
- [x] Optimistic locking on workflow state
- [x] Idempotent approval submission
- [x] Database transaction for state updates

#### T4.3: Time-of-Check/Time-of-Use (TOCTOU)

**Threat:** Token expires between check and use.

**Impact:** Failed operations, inconsistent state.

**Mitigations:**
- [x] Token refresh with buffer time (5 minutes before expiry)
- [x] Retry with fresh token on 401

---

### 5. Data Protection Threats

#### T5.1: Sensitive Data Exposure to Agent

**Threat:** Agent receives unredacted PII.

**Impact:** Privacy breach, regulatory violation.

**Mitigations:**
- [x] VEIL-lite applied before response
- [x] Audit log of all transformations
- [x] Default to maximum redaction

#### T5.2: Audit Log Tampering

**Threat:** Attacker modifies audit log to hide malicious activity.

**Impact:** Loss of audit integrity, compliance failure.

**Mitigations (PoC):**
- [x] Append-only table (no UPDATE/DELETE permissions)
- [ ] Hash chain for tamper detection

**Mitigations (Production):**
- [ ] Cryptographic signing of entries
- [ ] Write-once storage
- [ ] Real-time replication to separate system
- [ ] Independent audit of audit system

#### T5.3: Over-Scoped Token Access

**Threat:** ATLAS requests more permissions than needed.

**Impact:** Unnecessary risk exposure.

**Mitigations:**
- [x] Request only required scopes
- [x] Scope validation on token storage
- [ ] Periodic scope review

---

### 6. AI Assist Threats

#### T6.1: AI Prompt Injection via Brief Context

**Threat:** Attacker crafts agent request attempting to manipulate AI-generated brief.

**Impact:** Misleading briefs that could influence human operator decisions.

**Mitigations:**
- [x] AI is ADVISORY ONLY - never affects policy decisions
- [x] Privacy-safe context only (no raw PII in prompts)
- [x] Customer references are hashed before inclusion
- [x] Payee information is redacted (first 4 chars + ***)
- [x] Brief explicitly marked as AI-generated in audit trail
- [x] Human operator makes final decision regardless of brief

#### T6.2: AI Service Denial/Failure

**Threat:** AI service is unavailable or returns errors.

**Impact:** Briefs not generated.

**Mitigations:**
- [x] Fail-open design: System continues without briefs
- [x] Strict timeout (default 5 seconds)
- [x] NoopGenerator fallback when AI disabled/unavailable
- [x] Errors logged but do not block workflow

#### T6.3: AI Data Exfiltration

**Threat:** Sensitive data sent to external AI provider.

**Impact:** Privacy breach, regulatory violation.

**Mitigations:**
- [x] Customer reference hashed (only first 8 bytes of SHA256 + "...")
- [x] No raw account numbers or personal identifiers
- [x] No tokens or credentials in context
- [x] Local Ollama option (data stays on-premises)
- [x] Audit logging of all AI interactions

---

### 7. Availability Threats

#### T7.1: Denial of Service

**Threat:** Attacker floods API with requests.

**Impact:** Service unavailable, legitimate requests fail.

**Mitigations:**
- [x] Rate limiting per agent
- [x] Request size limits
- [ ] DDoS protection (production)
- [ ] Circuit breaker for downstream calls

#### T7.2: Resource Exhaustion

**Threat:** Attacker creates many pending approvals, exhausting storage/connections.

**Impact:** System slowdown or crash.

**Mitigations:**
- [x] Approval timeout (5 minutes)
- [x] Maximum pending approvals per agent
- [x] Database connection pooling

---

## Threat Matrix

| Threat ID | Severity | Likelihood | Risk | Mitigated in PoC |
|-----------|----------|------------|------|------------------|
| T1.1 | High | Medium | High | Partial |
| T1.2 | High | Low | Medium | Partial |
| T2.1 | Critical | Medium | High | Yes |
| T2.2 | Critical | Medium | High | Yes |
| T2.3 | Critical | Medium | High | Partial |
| T2.4 | High | Low | Medium | Yes |
| T3.1 | High | Medium | High | Yes |
| T3.2 | Critical | Medium | High | Yes |
| T3.3 | Medium | Low | Low | Yes |
| T4.1 | Medium | Medium | Medium | Partial |
| T4.2 | Medium | Low | Low | Yes |
| T4.3 | Low | Medium | Low | Yes |
| T5.1 | High | Medium | High | Yes |
| T5.2 | High | Low | Medium | Partial |
| T5.3 | Medium | Low | Low | Yes |
| T6.1 | Medium | Low | Low | Yes |
| T6.2 | Low | Medium | Low | Yes |
| T6.3 | Medium | Low | Low | Yes |
| T7.1 | Medium | Medium | Medium | Partial |
| T7.2 | Medium | Low | Low | Yes |

---

## PoC Security Limitations

The following security measures are **not implemented** in the PoC:

| Control | Reason | Production Requirement |
|---------|--------|----------------------|
| Token encryption at rest | Demo simplicity | Required |
| MFA for operators | Demo simplicity | Required |
| Signed audit entries | Demo simplicity | Required |
| WAF/DDoS protection | Demo simplicity | Required |
| HSM for secrets | Cost/complexity | Required |
| Penetration testing | Not in scope | Required before production |
| SOC 2 compliance | Not in scope | Required for enterprise |
| PCI-DSS compliance | Not in scope | Required for payments |

---

## Security Testing Checklist

### Pre-Demo

- [ ] Verify HTTPS is enforced
- [ ] Test CSRF protection (invalid state)
- [ ] Test rate limiting
- [ ] Verify VEIL redactions
- [ ] Check no sensitive data in logs
- [ ] Verify API key validation

### Pre-Production (Future)

- [ ] Penetration test
- [ ] Static code analysis (SAST)
- [ ] Dependency vulnerability scan
- [ ] OAuth flow security review
- [ ] Audit log integrity verification
- [ ] Token storage encryption verification

---

## Incident Response (PoC)

### If API Key Compromised

1. Identify affected agent
2. Revoke API key immediately
3. Generate new API key
4. Review audit logs for suspicious activity
5. Notify affected customers if data accessed

### If Token Compromised

1. Identify affected customer_ref
2. Mark connection as REVOKED
3. Revoke tokens at TrueLayer if possible
4. Customer must re-authenticate
5. Review audit logs

### If Audit Log Tampered

1. Compare with any backup/replica
2. Identify scope of tampering
3. Preserve evidence
4. Rebuild from last known good state
5. Investigate root cause

---

## Related Documents

- [TrueLayer Auth](./10-truelayer-auth-integration.md) — OAuth security details
- [Audit Ledger](./12-audit-ledger-and-export.md) — Audit integrity
- [API Spec](./05-api-spec.md) — Input validation requirements
