# Policy Engine

## Deterministic Policy Decision Point (PDP)

---

## Overview

The Policy Engine is the core decision-making component of ATLAS. It evaluates classified intents against a set of deterministic rules and produces a decision with any required obligations.

**Key properties:**
- **Deterministic:** Same input always produces same output
- **Testable:** Rules can be unit tested in isolation
- **Auditable:** All rule matches are logged
- **Configurable:** Rules can be modified without code changes (production)

---

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Policy Engine                         │
│                                                          │
│  ┌────────────────────────────────────────────────────┐ │
│  │                 Rule Loader                         │ │
│  │         (Load rules from config/DB)                 │ │
│  └────────────────────────┬───────────────────────────┘ │
│                           │                              │
│  ┌────────────────────────▼───────────────────────────┐ │
│  │              Rule Evaluator                         │ │
│  │    (Match conditions, apply priority ordering)      │ │
│  └────────────────────────┬───────────────────────────┘ │
│                           │                              │
│  ┌────────────────────────▼───────────────────────────┐ │
│  │           Obligation Resolver                       │ │
│  │    (Collect obligations from matched rules)         │ │
│  └────────────────────────┬───────────────────────────┘ │
│                           │                              │
│  ┌────────────────────────▼───────────────────────────┐ │
│  │            Decision Builder                         │ │
│  │    (Construct final Decision object)                │ │
│  └────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
```

---

## Risk Classification

### Base Risk Levels

Each intent type has a base risk level:

| Intent Type | Base Risk | Rationale |
|-------------|-----------|-----------|
| `BALANCE_CHECK` | LOW | Read-only, non-sensitive summary |
| `TRANSACTION_HISTORY` | MEDIUM | Contains potentially sensitive PII |
| `PAYMENT_INITIATION` | HIGH | Moves money, irreversible action |
| `UNKNOWN` | HIGH | Unknown actions default to highest risk |

### Risk Modifiers

Risk can be adjusted based on context:

| Modifier | Effect | Example |
|----------|--------|---------|
| Trusted agent | Risk - 1 level | First-party app might get MEDIUM → LOW |
| Restricted agent | Risk + 1 level | New/untested agent gets MEDIUM → HIGH |
| High amount | Risk + 1 level | Payment > £500 always HIGH |
| Time-of-day | Risk + 1 level | After-hours transactions (future) |
| Velocity | Risk + 1 level | Many requests in short period (future) |

**PoC scope:** Only base risk levels are implemented. Modifiers are documented for production.

---

## Decision Outcomes

| Outcome | Description | Next Step |
|---------|-------------|-----------|
| `ALLOW` | Proceed immediately | Execute via adapter |
| `ALLOW_WITH_OBLIGATIONS` | Proceed with conditions | Apply obligations, then execute |
| `DENY` | Reject the request | Return denial to agent |
| `ESCALATE` | Require human approval | Queue for HITL |

---

## Default Policy Rules (PoC)

### Rule 1: Balance Check — Allow

```yaml
rule_id: rule_balance_allow
name: Allow Balance Check
priority: 100
conditions:
  - field: intent.intent_type
    operator: eq
    value: BALANCE_CHECK
outcome: ALLOW
obligations: []
```

### Rule 2: Transaction History — Allow with VEIL

```yaml
rule_id: rule_transactions_veil
name: Transaction History with Sanitisation
priority: 100
conditions:
  - field: intent.intent_type
    operator: eq
    value: TRANSACTION_HISTORY
outcome: ALLOW_WITH_OBLIGATIONS
obligations:
  - type: VEIL_REDACT_MERCHANT
    config: { replacement: "[REDACTED]" }
  - type: VEIL_REDACT_REFERENCE
    config: { replacement: "[REDACTED]" }
  - type: VEIL_REDACT_DESCRIPTION
    config: { replacement: "[REDACTED]" }
```

### Rule 3: Payment — Escalate

```yaml
rule_id: rule_payment_escalate
name: Payment Requires Approval
priority: 100
conditions:
  - field: intent.intent_type
    operator: eq
    value: PAYMENT_INITIATION
outcome: ESCALATE
obligations:
  - type: REQUIRE_HUMAN_APPROVAL
    config: { timeout_seconds: 300 }
```

### Rule 4: Unknown Intent — Deny

```yaml
rule_id: rule_unknown_deny
name: Deny Unknown Intents
priority: 1  # Lowest priority, catches everything else
conditions:
  - field: intent.intent_type
    operator: eq
    value: UNKNOWN
outcome: DENY
obligations: []
```

---

## Rule Evaluation Algorithm

```
function evaluate(intent: Intent, context: EvaluationContext): Decision {
  // 1. Load applicable rules
  const rules = loadRules()
    .filter(r => r.active)
    .sort((a, b) => b.priority - a.priority)  // Higher priority first

  // 2. Find first matching rule
  let matchedRule = null
  const matchedRules = []

  for (const rule of rules) {
    if (matchesConditions(rule.conditions, intent, context)) {
      matchedRules.push(rule.rule_id)
      if (!matchedRule) {
        matchedRule = rule  // First match wins
      }
    }
  }

  // 3. No match = deny (fail-closed)
  if (!matchedRule) {
    return {
      outcome: 'DENY',
      reason: 'No matching policy rule',
      matched_rules: []
    }
  }

  // 4. Collect obligations from matched rule
  const obligations = [...matchedRule.obligations]

  // 5. Build decision
  return {
    correlation_id: intent.correlation_id,
    outcome: matchedRule.outcome,
    risk_level: calculateFinalRisk(intent.base_risk, context),
    obligations: obligations,
    reason: matchedRule.name,
    matched_rules: matchedRules,
    decided_at: new Date().toISOString()
  }
}

function matchesConditions(conditions, intent, context): boolean {
  return conditions.every(cond => {
    const value = getFieldValue(cond.field, { intent, context })
    return evaluateCondition(cond.operator, value, cond.value)
  })
}
```

---

## Condition Operators

| Operator | Description | Example |
|----------|-------------|---------|
| `eq` | Equals | `field: "type", value: "PAYMENT"` |
| `neq` | Not equals | `field: "type", value: "UNKNOWN"` |
| `gt` | Greater than | `field: "amount", value: 100` |
| `gte` | Greater than or equal | `field: "amount", value: 100` |
| `lt` | Less than | `field: "amount", value: 50` |
| `lte` | Less than or equal | `field: "amount", value: 50` |
| `in` | In list | `field: "type", value: ["A", "B"]` |
| `contains` | String contains | `field: "name", value: "test"` |

---

## Field Paths

Fields are accessed using dot notation:

| Path | Description |
|------|-------------|
| `intent.intent_type` | The classified intent type |
| `intent.base_risk` | The base risk level |
| `intent.parameters.amount` | Payment amount |
| `intent.parameters.currency` | Payment currency |
| `context.agent_id` | The requesting agent |
| `context.agent_trust_level` | Agent's trust level |
| `context.customer_ref` | Customer reference |
| `context.time_of_day` | Request time (hour) |

---

## Policy Configuration (PoC)

For the PoC, rules are defined in a JSON file:

**config/policy-rules.json:**

```json
{
  "version": "1.0.0",
  "rules": [
    {
      "rule_id": "rule_balance_allow",
      "name": "Allow Balance Check",
      "description": "Balance checks are low risk and always allowed",
      "priority": 100,
      "conditions": [
        {
          "field": "intent.intent_type",
          "operator": "eq",
          "value": "BALANCE_CHECK"
        }
      ],
      "outcome": "ALLOW",
      "obligations": [],
      "active": true
    },
    {
      "rule_id": "rule_transactions_veil",
      "name": "Transaction History with Sanitisation",
      "description": "Transactions require VEIL sanitisation before return",
      "priority": 100,
      "conditions": [
        {
          "field": "intent.intent_type",
          "operator": "eq",
          "value": "TRANSACTION_HISTORY"
        }
      ],
      "outcome": "ALLOW_WITH_OBLIGATIONS",
      "obligations": [
        {
          "type": "VEIL_REDACT_MERCHANT",
          "config": { "replacement": "[REDACTED]" }
        },
        {
          "type": "VEIL_REDACT_REFERENCE",
          "config": { "replacement": "[REDACTED]" }
        },
        {
          "type": "VEIL_REDACT_DESCRIPTION",
          "config": { "replacement": "[REDACTED]" }
        }
      ],
      "active": true
    },
    {
      "rule_id": "rule_payment_escalate",
      "name": "Payment Requires Approval",
      "description": "All payment initiations require human approval",
      "priority": 100,
      "conditions": [
        {
          "field": "intent.intent_type",
          "operator": "eq",
          "value": "PAYMENT_INITIATION"
        }
      ],
      "outcome": "ESCALATE",
      "obligations": [
        {
          "type": "REQUIRE_HUMAN_APPROVAL",
          "config": { "timeout_seconds": 300 }
        }
      ],
      "active": true
    },
    {
      "rule_id": "rule_unknown_deny",
      "name": "Deny Unknown Intents",
      "description": "Unknown or unclassified intents are denied",
      "priority": 1,
      "conditions": [
        {
          "field": "intent.intent_type",
          "operator": "eq",
          "value": "UNKNOWN"
        }
      ],
      "outcome": "DENY",
      "obligations": [],
      "active": true
    }
  ]
}
```

---

## Intent Classification Rules

Pattern matching for intent classification:

```json
{
  "classification_rules": [
    {
      "patterns": ["balance.get", "balance.check", "get_balance", "check_balance"],
      "intent_type": "BALANCE_CHECK"
    },
    {
      "patterns": ["transactions.list", "transactions.get", "get_transactions", "transaction_history"],
      "intent_type": "TRANSACTION_HISTORY"
    },
    {
      "patterns": ["payment.initiate", "payment.create", "transfer", "pay", "send_money"],
      "intent_type": "PAYMENT_INITIATION"
    }
  ],
  "default_intent": "UNKNOWN"
}
```

---

## Testing

### Unit Test Examples

```typescript
describe('PolicyEngine', () => {
  describe('evaluate', () => {
    it('should ALLOW balance check with no obligations', () => {
      const intent = {
        intent_type: 'BALANCE_CHECK',
        base_risk: 'LOW'
      }

      const decision = policyEngine.evaluate(intent, {})

      expect(decision.outcome).toBe('ALLOW')
      expect(decision.obligations).toHaveLength(0)
    })

    it('should ALLOW_WITH_OBLIGATIONS for transactions', () => {
      const intent = {
        intent_type: 'TRANSACTION_HISTORY',
        base_risk: 'MEDIUM'
      }

      const decision = policyEngine.evaluate(intent, {})

      expect(decision.outcome).toBe('ALLOW_WITH_OBLIGATIONS')
      expect(decision.obligations).toContainEqual(
        expect.objectContaining({ type: 'VEIL_REDACT_MERCHANT' })
      )
    })

    it('should ESCALATE payment initiation', () => {
      const intent = {
        intent_type: 'PAYMENT_INITIATION',
        base_risk: 'HIGH'
      }

      const decision = policyEngine.evaluate(intent, {})

      expect(decision.outcome).toBe('ESCALATE')
    })

    it('should DENY unknown intents', () => {
      const intent = {
        intent_type: 'UNKNOWN',
        base_risk: 'HIGH'
      }

      const decision = policyEngine.evaluate(intent, {})

      expect(decision.outcome).toBe('DENY')
    })
  })
})
```

---

## Production Considerations

### Policy Versioning
- Each policy update creates a new version
- Decisions reference the policy version used
- Rollback capability for bad policy changes

### Dynamic Rules
- Store rules in database, not config file
- Admin UI for rule management
- Validation before activation

### Advanced Conditions
- ML-based risk scoring (as input, not decision)
- Customer segment rules
- Time-based rules (business hours)
- Geographic rules

### Performance
- Cache compiled rules
- Precompute common evaluations
- Index rules by intent type

---

## Related Documents

- [Data Models](./06-data-models.md) — Decision and Obligation structures
- [VEIL-lite](./08-veil-lite.md) — Obligation implementation
- [Workflow Orchestrator](./09-workflow-orchestrator.md) — Decision handling
