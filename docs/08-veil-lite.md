# VEIL-lite

## Privacy-First Data Transformation

---

## Overview

VEIL-lite is ATLAS's privacy transformation layer. It sanitises sensitive data before it leaves the governance boundary, ensuring that untrusted agents receive only the information they need while protecting customer privacy.

**Key principle:** Privacy-before-intelligence. Data is transformed before it reaches the agent, not after.

---

## Design Philosophy

### What VEIL-lite Is

- A set of deterministic data transformations
- Applied based on policy obligations
- Configured per data type and context
- Auditable and reversible (for authorised users)

### What VEIL-lite Is NOT

- Encryption (data is not encrypted, it's redacted/transformed)
- Anonymisation (customer identity is known, just protected)
- Differential privacy (no noise injection)
- Machine learning (all transformations are rule-based)

---

## Transformation Types

### 1. Redaction

Replace sensitive values with a placeholder.

```typescript
interface RedactionConfig {
  replacement: string;  // Default: "[REDACTED]"
}
```

**Before:**
```json
{ "merchant_name": "Costa Coffee" }
```

**After:**
```json
{ "merchant_name": "[REDACTED]" }
```

---

### 2. Masking

Partially hide a value, showing only a portion.

```typescript
interface MaskingConfig {
  show_first: number;   // Characters to show at start
  show_last: number;    // Characters to show at end
  mask_char: string;    // Default: "*"
}
```

**Before:**
```json
{ "account_number": "12345678" }
```

**After (show_last: 4):**
```json
{ "account_number": "****5678" }
```

---

### 3. Date Truncation

Remove time component, keeping only the date.

```typescript
interface DateTruncationConfig {
  granularity: 'DAY' | 'MONTH' | 'YEAR';
}
```

**Before:**
```json
{ "timestamp": "2025-02-15T14:32:15Z" }
```

**After (granularity: DAY):**
```json
{ "date": "2025-02-15" }
```

---

### 4. Aggregation

Group transactions by category and sum amounts.

```typescript
interface AggregationConfig {
  group_by: string;     // Field to group by
  aggregate: string;    // Field to sum
  period: 'DAY' | 'WEEK' | 'MONTH';
}
```

**Before (array of transactions):**
```json
[
  { "category": "EATING_OUT", "amount": -12.50 },
  { "category": "EATING_OUT", "amount": -25.00 },
  { "category": "GROCERIES", "amount": -45.00 }
]
```

**After:**
```json
{
  "summary": [
    { "category": "EATING_OUT", "total": -37.50, "count": 2 },
    { "category": "GROCERIES", "total": -45.00, "count": 1 }
  ]
}
```

---

### 5. Bucketing

Replace numeric values with ranges.

```typescript
interface BucketingConfig {
  buckets: { min: number; max: number; label: string }[];
}
```

**Before:**
```json
{ "balance": 1234.56 }
```

**After:**
```json
{ "balance_range": "£1,000 - £2,000" }
```

---

## Obligation Types

| Obligation | Transformation | Applied To |
|------------|----------------|------------|
| `VEIL_REDACT_MERCHANT` | Redaction | `merchant_name` field |
| `VEIL_REDACT_REFERENCE` | Redaction | `reference` field |
| `VEIL_REDACT_DESCRIPTION` | Redaction | `description` field |
| `VEIL_MASK_ACCOUNT` | Masking | Account numbers |
| `VEIL_MASK_DATES` | Date truncation | Timestamp fields |
| `VEIL_AGGREGATE_AMOUNTS` | Aggregation | Transaction lists |
| `VEIL_BUCKET_BALANCE` | Bucketing | Balance amounts |

---

## Transaction Sanitisation (PoC Scope)

For the Banking PoC, VEIL-lite transforms transaction data as follows:

### Input: Raw Transaction from TrueLayer

```json
{
  "transaction_id": "truelayer_txn_abc123",
  "account_id": "acc_123",
  "timestamp": "2025-02-10T14:32:15.000Z",
  "amount": -42.50,
  "currency": "GBP",
  "transaction_type": "DEBIT",
  "merchant_name": "COSTA COFFEE LONDON BRIDGE",
  "description": "COSTA LONDON BR CD 1234",
  "category": "EATING_OUT",
  "reference": "POS 98765432"
}
```

### Output: Sanitised Transaction to Agent

```json
{
  "transaction_id": "truelayer_txn_abc123",
  "date": "2025-02-10",
  "amount": -42.50,
  "currency": "GBP",
  "transaction_type": "DEBIT",
  "merchant_name": "[REDACTED]",
  "description": "[REDACTED]",
  "category": "EATING_OUT",
  "reference": "[REDACTED]"
}
```

### Field-by-Field Transformation

| Field | Original | Transformed | Rule |
|-------|----------|-------------|------|
| `transaction_id` | Preserved | Preserved | Needed for reference |
| `account_id` | Present | Removed | Not needed by agent |
| `timestamp` | Full ISO | Date only | `VEIL_MASK_DATES` |
| `amount` | Preserved | Preserved | Needed for usefulness |
| `currency` | Preserved | Preserved | Needed for context |
| `transaction_type` | Preserved | Preserved | Needed for context |
| `merchant_name` | Full name | `[REDACTED]` | `VEIL_REDACT_MERCHANT` |
| `description` | Full text | `[REDACTED]` | `VEIL_REDACT_DESCRIPTION` |
| `category` | Preserved | Preserved | Allows categorised queries |
| `reference` | Full ref | `[REDACTED]` | `VEIL_REDACT_REFERENCE` |

---

## Implementation

### TypeScript Interface

```typescript
interface VeilTransformer {
  transform(
    data: unknown,
    obligations: Obligation[]
  ): TransformResult;
}

interface TransformResult {
  data: unknown;
  transformations_applied: TransformationLog[];
}

interface TransformationLog {
  field: string;
  obligation_type: string;
  original_type: string;
  result_type: string;
}
```

### Core Implementation

```typescript
class VeilLiteTransformer implements VeilTransformer {
  transform(data: unknown, obligations: Obligation[]): TransformResult {
    const logs: TransformationLog[] = [];
    let result = structuredClone(data);

    for (const obligation of obligations) {
      switch (obligation.type) {
        case 'VEIL_REDACT_MERCHANT':
          result = this.applyRedaction(result, 'merchant_name', obligation.config, logs);
          break;
        case 'VEIL_REDACT_REFERENCE':
          result = this.applyRedaction(result, 'reference', obligation.config, logs);
          break;
        case 'VEIL_REDACT_DESCRIPTION':
          result = this.applyRedaction(result, 'description', obligation.config, logs);
          break;
        case 'VEIL_MASK_DATES':
          result = this.applyDateMasking(result, 'timestamp', obligation.config, logs);
          break;
        case 'VEIL_AGGREGATE_AMOUNTS':
          result = this.applyAggregation(result, obligation.config, logs);
          break;
      }
    }

    return { data: result, transformations_applied: logs };
  }

  private applyRedaction(
    data: unknown,
    field: string,
    config: RedactionConfig,
    logs: TransformationLog[]
  ): unknown {
    const replacement = config.replacement || '[REDACTED]';

    if (Array.isArray(data)) {
      return data.map(item => this.applyRedaction(item, field, config, logs));
    }

    if (typeof data === 'object' && data !== null) {
      const obj = data as Record<string, unknown>;
      if (field in obj && obj[field] !== null) {
        logs.push({
          field,
          obligation_type: 'REDACTION',
          original_type: typeof obj[field],
          result_type: 'string'
        });
        return { ...obj, [field]: replacement };
      }
    }

    return data;
  }

  private applyDateMasking(
    data: unknown,
    field: string,
    config: DateTruncationConfig,
    logs: TransformationLog[]
  ): unknown {
    if (Array.isArray(data)) {
      return data.map(item => this.applyDateMasking(item, field, config, logs));
    }

    if (typeof data === 'object' && data !== null) {
      const obj = data as Record<string, unknown>;
      if (field in obj && typeof obj[field] === 'string') {
        const dateOnly = obj[field].toString().split('T')[0];
        logs.push({
          field,
          obligation_type: 'DATE_TRUNCATION',
          original_type: 'datetime',
          result_type: 'date'
        });
        // Rename field from timestamp to date
        const { [field]: _, ...rest } = obj;
        return { ...rest, date: dateOnly };
      }
    }

    return data;
  }

  private applyAggregation(
    data: unknown,
    config: AggregationConfig,
    logs: TransformationLog[]
  ): unknown {
    if (!Array.isArray(data)) return data;

    const groups = new Map<string, { total: number; count: number }>();

    for (const item of data) {
      const key = (item as Record<string, unknown>)[config.group_by] as string;
      const amount = (item as Record<string, unknown>)[config.aggregate] as number;

      if (!groups.has(key)) {
        groups.set(key, { total: 0, count: 0 });
      }
      const group = groups.get(key)!;
      group.total += amount;
      group.count += 1;
    }

    logs.push({
      field: 'transactions',
      obligation_type: 'AGGREGATION',
      original_type: 'array',
      result_type: 'summary'
    });

    return {
      summary: Array.from(groups.entries()).map(([category, stats]) => ({
        category,
        total: Math.round(stats.total * 100) / 100,
        count: stats.count
      }))
    };
  }
}
```

---

## Audit Integration

Every VEIL transformation is logged to the Audit Ledger:

```json
{
  "event_id": "evt_veil_001",
  "correlation_id": "corr_abc123",
  "event_type": "VEIL_TRANSFORMATION_APPLIED",
  "timestamp": "2025-02-15T10:30:00.200Z",
  "data": {
    "obligations_applied": [
      "VEIL_REDACT_MERCHANT",
      "VEIL_REDACT_REFERENCE",
      "VEIL_REDACT_DESCRIPTION"
    ],
    "fields_transformed": [
      { "field": "merchant_name", "transformation": "REDACTION" },
      { "field": "reference", "transformation": "REDACTION" },
      { "field": "description", "transformation": "REDACTION" },
      { "field": "timestamp", "transformation": "DATE_TRUNCATION" }
    ],
    "records_processed": 15
  }
}
```

---

## Configuration

### Default VEIL Configuration (PoC)

```json
{
  "veil_config": {
    "redaction": {
      "default_replacement": "[REDACTED]"
    },
    "date_truncation": {
      "default_granularity": "DAY"
    },
    "aggregation": {
      "default_group_by": "category",
      "default_aggregate": "amount"
    }
  }
}
```

---

## Testing

### Unit Tests

```typescript
describe('VeilLiteTransformer', () => {
  const transformer = new VeilLiteTransformer();

  describe('redaction', () => {
    it('should redact merchant_name', () => {
      const input = { merchant_name: 'Costa Coffee' };
      const obligations = [{ type: 'VEIL_REDACT_MERCHANT', config: {} }];

      const result = transformer.transform(input, obligations);

      expect(result.data).toEqual({ merchant_name: '[REDACTED]' });
    });

    it('should handle arrays of transactions', () => {
      const input = [
        { merchant_name: 'Costa', amount: -5 },
        { merchant_name: 'Tesco', amount: -20 }
      ];
      const obligations = [{ type: 'VEIL_REDACT_MERCHANT', config: {} }];

      const result = transformer.transform(input, obligations);

      expect(result.data).toEqual([
        { merchant_name: '[REDACTED]', amount: -5 },
        { merchant_name: '[REDACTED]', amount: -20 }
      ]);
    });
  });

  describe('date truncation', () => {
    it('should truncate timestamp to date', () => {
      const input = { timestamp: '2025-02-15T14:32:15Z' };
      const obligations = [{ type: 'VEIL_MASK_DATES', config: { granularity: 'DAY' } }];

      const result = transformer.transform(input, obligations);

      expect(result.data).toEqual({ date: '2025-02-15' });
    });
  });

  describe('aggregation', () => {
    it('should aggregate by category', () => {
      const input = [
        { category: 'FOOD', amount: -10 },
        { category: 'FOOD', amount: -20 },
        { category: 'TRANSPORT', amount: -5 }
      ];
      const obligations = [{
        type: 'VEIL_AGGREGATE_AMOUNTS',
        config: { group_by: 'category', aggregate: 'amount' }
      }];

      const result = transformer.transform(input, obligations);

      expect(result.data).toEqual({
        summary: [
          { category: 'FOOD', total: -30, count: 2 },
          { category: 'TRANSPORT', total: -5, count: 1 }
        ]
      });
    });
  });
});
```

---

## Production Considerations

### Additional Transformations

- **Tokenisation:** Replace sensitive values with tokens, allow reverse lookup for authorised users
- **Noise injection:** Add statistical noise for aggregate queries
- **K-anonymity:** Ensure groups contain minimum number of records
- **Differential privacy:** Formal privacy guarantees

### Performance

- Cache transformation rules
- Stream processing for large datasets
- Parallel transformation for independent fields

### Audit and Compliance

- Log all transformations with before/after hashes (not values)
- Configurable retention for transformation logs
- Compliance reporting (GDPR, PCI-DSS)

---

## Related Documents

- [Policy Engine](./07-policy-engine.md) — Obligation definition
- [Data Models](./06-data-models.md) — Transaction structures
- [Audit Ledger](./12-audit-ledger-and-export.md) — Transformation logging
