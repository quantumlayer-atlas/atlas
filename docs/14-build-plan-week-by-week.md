# Build Plan: Week-by-Week

## ATLAS Banking PoC Delivery Schedule

---

## Overview

This document outlines the week-by-week build plan for the ATLAS Banking PoC. The plan is designed for a small team (1-2 developers) with a target of a working demo by Week 2 and a polished demo by Week 4.

**Total duration:** 6 weeks
**Target demo:** March 2025
**Key checkpoint:** Week 2 — working end-to-end demo

---

## Week 1: Foundation & Spine

### Goal

Establish project structure, core infrastructure, and TrueLayer OAuth flow.

### Deliverables

| Deliverable | Description | Priority |
|-------------|-------------|----------|
| Project scaffold | Node.js/TypeScript setup, folder structure | P0 |
| Database schema | SQLite with all tables created | P0 |
| TrueLayer OAuth | Complete auth flow working | P0 |
| Agent Gateway | Basic endpoint receiving requests | P1 |
| Health endpoints | /health and /ready | P1 |

### Tasks

#### Day 1-2: Project Setup

- [ ] Initialize Node.js project with TypeScript
- [ ] Configure ESLint, Prettier, Jest
- [ ] Create folder structure:
  ```
  src/
    api/           # Express routes
    services/      # Business logic
    adapters/      # External integrations
    db/            # Database access
    types/         # TypeScript interfaces
    config/        # Configuration
  ```
- [ ] Set up environment configuration
- [ ] Create SQLite database with schema
- [ ] Implement basic logger

#### Day 3-4: TrueLayer Integration

- [ ] Register TrueLayer sandbox application
- [ ] Implement `/v1/truelayer/auth/start` endpoint
- [ ] Implement state generation and storage
- [ ] Implement PKCE code verifier/challenge
- [ ] Implement `/v1/truelayer/auth/callback` endpoint
- [ ] Implement token exchange
- [ ] Store tokens in database
- [ ] Test with Mock UK Bank

#### Day 5: Gateway & Health

- [ ] Implement Agent Gateway skeleton
- [ ] Implement API key validation
- [ ] Implement correlation ID middleware
- [ ] Implement `/health` and `/ready` endpoints
- [ ] Write unit tests for auth flow

### Exit Criteria

- [x] Can complete TrueLayer OAuth and store tokens
- [x] Agent Gateway accepts requests (returns mock response)
- [x] Health endpoints respond correctly

---

## Week 2: Core Journeys

### Goal

Complete all three demo journeys end-to-end. "Working demo" checkpoint.

### Deliverables

| Deliverable | Description | Priority |
|-------------|-------------|----------|
| Balance check journey | LOW risk, auto-allow | P0 |
| Transaction history journey | MEDIUM risk, VEIL-lite | P0 |
| Payment initiation journey | HIGH risk, HITL | P0 |
| Risk Classifier | Pattern matching | P0 |
| Policy Engine | Basic rules | P0 |
| VEIL-lite | Transaction sanitisation | P0 |
| Workflow Orchestrator | State machine | P0 |
| HITL Manager | Approval queue | P0 |
| Audit Ledger | Append-only logging | P1 |

### Tasks

#### Day 1-2: Classification & Policy

- [ ] Implement Risk Classifier
  - [ ] Pattern matching for actions
  - [ ] Intent type extraction
  - [ ] Base risk assignment
- [ ] Implement Policy Engine
  - [ ] Rule loading from config
  - [ ] Rule evaluation
  - [ ] Decision generation
- [ ] Write policy configuration file

#### Day 3: TrueLayer Data Adapter

- [ ] Implement `getBalance()` function
- [ ] Implement `getTransactions()` function
- [ ] Implement `initiatePayment()` function
- [ ] Token refresh integration
- [ ] Error handling

#### Day 4: VEIL-lite & Workflow

- [ ] Implement VEIL-lite transformer
  - [ ] Merchant redaction
  - [ ] Reference redaction
  - [ ] Date truncation
- [ ] Implement Workflow Orchestrator
  - [ ] State machine
  - [ ] State persistence
  - [ ] Transition logic
- [ ] Implement HITL Manager
  - [ ] Approval queue
  - [ ] Decision capture

#### Day 5: Integration & Testing

- [ ] Integrate all components
- [ ] Implement `/v1/agent/request` endpoint
- [ ] Implement `/v1/human/requests/*` endpoints
- [ ] End-to-end test all three journeys
- [ ] Implement Audit Ledger

### Exit Criteria

- [x] Balance check returns real balance from TrueLayer
- [x] Transaction history returns sanitised transactions
- [x] Payment initiation queues for approval
- [x] Human approval triggers payment
- [x] All actions logged to audit ledger

**Week 2 Checkpoint: WORKING DEMO**

---

## Week 3: Dashboard UI

### Goal

Build the demo dashboard with agent simulator, timeline, and approval UI.

### Deliverables

| Deliverable | Description | Priority |
|-------------|-------------|----------|
| Dashboard skeleton | React app with routing | P0 |
| Agent Simulator panel | Buttons for actions | P0 |
| Timeline view | Real-time event stream | P0 |
| Approval queue UI | List and decision buttons | P0 |
| Audit export | JSON/CSV download | P1 |

### Tasks

#### Day 1-2: Dashboard Setup

- [ ] Initialize React app with Vite
- [ ] Set up Tailwind CSS
- [ ] Create layout components
- [ ] Implement API client

#### Day 3: Agent Simulator

- [ ] Create Agent Simulator panel
- [ ] Implement "Check Balance" button
- [ ] Implement "View Transactions" button
- [ ] Implement "Pay £50" button
- [ ] Display response/status

#### Day 4: Timeline & Approval

- [ ] Implement Server-Sent Events endpoint
- [ ] Create Timeline component
- [ ] Real-time event updates
- [ ] Create Approval Queue component
- [ ] Implement approve/deny buttons

#### Day 5: Export & Polish

- [ ] Implement audit export endpoint
- [ ] Add export buttons to UI
- [ ] Visual polish
- [ ] Responsive layout

### Exit Criteria

- [x] Dashboard shows all components
- [x] Agent simulator triggers real actions
- [x] Timeline updates in real-time
- [x] Approval flow works through UI
- [x] Export produces valid JSON/CSV

---

## Week 4: Polish & Hardening

### Goal

Improve reliability, handle edge cases, polish demo experience.

### Deliverables

| Deliverable | Description | Priority |
|-------------|-------------|----------|
| Error handling | Graceful failures | P0 |
| Timeout handling | Approval expiry | P0 |
| Rate limiting | Basic throttling | P1 |
| Loading states | UI feedback | P1 |
| Demo reset | Clear state for demo | P1 |

### Tasks

#### Day 1-2: Error Handling

- [ ] Graceful TrueLayer error handling
- [ ] Retry logic for transient failures
- [ ] User-friendly error messages
- [ ] Error states in UI

#### Day 3: Timeout & Edge Cases

- [ ] Implement approval timeout processing
- [ ] Handle expired tokens
- [ ] Handle missing customer connections
- [ ] Handle duplicate requests

#### Day 4: Rate Limiting & Security

- [ ] Implement basic rate limiting
- [ ] Validate all inputs
- [ ] Sanitise all outputs
- [ ] Security review of auth flows

#### Day 5: Demo Experience

- [ ] Implement demo reset endpoint
- [ ] Add loading states to UI
- [ ] Polish animations
- [ ] Test demo flow 5+ times

### Exit Criteria

- [x] No uncaught errors during demo
- [x] Approval timeout works correctly
- [x] Rate limiting prevents abuse
- [x] Demo can be reset and run repeatedly

---

## Week 5: Documentation & Testing

### Goal

Complete documentation, write comprehensive tests, prepare for handoff.

### Deliverables

| Deliverable | Description | Priority |
|-------------|-------------|----------|
| Unit tests | 80%+ coverage on core | P0 |
| Integration tests | End-to-end flows | P0 |
| API documentation | OpenAPI spec | P1 |
| Runbook | Local dev guide | P0 |
| Demo script | Timed walkthrough | P0 |

### Tasks

#### Day 1-2: Test Coverage

- [ ] Unit tests for Policy Engine
- [ ] Unit tests for VEIL-lite
- [ ] Unit tests for Workflow Orchestrator
- [ ] Integration tests for each journey

#### Day 3: Documentation

- [ ] Review and update all docs
- [ ] Create OpenAPI specification
- [ ] Document environment variables
- [ ] Write troubleshooting guide

#### Day 4: Demo Preparation

- [ ] Rehearse demo 3+ times
- [ ] Record backup video
- [ ] Prepare Q&A talking points
- [ ] Test on demo laptop

#### Day 5: Handoff

- [ ] Code review
- [ ] Clean up TODOs
- [ ] Tag release
- [ ] Knowledge transfer

### Exit Criteria

- [x] All tests pass
- [x] Documentation is complete
- [x] Demo rehearsed successfully
- [x] Code ready for handoff

---

## Week 6: Buffer & Production Prep

### Goal

Buffer for overruns, begin production planning.

### Deliverables

| Deliverable | Description | Priority |
|-------------|-------------|----------|
| Production roadmap | Next steps document | P1 |
| Security review | Threat model validation | P1 |
| Architecture review | Scalability considerations | P2 |
| Backlog grooming | Future work items | P2 |

### Tasks

#### Day 1-2: Buffer

- [ ] Complete any overrun tasks
- [ ] Fix critical bugs
- [ ] Final polish

#### Day 3-4: Production Planning

- [ ] Document production requirements
- [ ] Estimate production effort
- [ ] Identify gaps (encryption, auth, etc.)
- [ ] Create production backlog

#### Day 5: Wrap-up

- [ ] Final demo rehearsal
- [ ] Create demo environment
- [ ] Brief stakeholders
- [ ] Celebrate

### Exit Criteria

- [x] PoC complete and demo-ready
- [x] Production roadmap documented
- [x] Team aligned on next steps

---

## Risk Mitigation

| Risk | Mitigation | Owner |
|------|------------|-------|
| TrueLayer sandbox issues | Have recorded backup | Dev |
| Scope creep | Strict scope freeze after Week 1 | PM |
| Integration complexity | Early integration in Week 2 | Dev |
| Demo laptop issues | Test on multiple machines | Dev |
| Illness/absence | Documentation enables handoff | Team |

---

## Checkpoints

| Week | Checkpoint | Stakeholders |
|------|------------|--------------|
| 2 | Working demo walkthrough | Tech lead, PM |
| 4 | Polished demo review | Full team |
| 5 | Documentation review | Tech lead |
| 6 | Final demo rehearsal | All stakeholders |

---

## Dependencies

| Dependency | Owner | Status |
|------------|-------|--------|
| TrueLayer sandbox credentials | Dev | Required Week 1 |
| Demo laptop | IT | Required Week 4 |
| Stakeholder availability for review | PM | Schedule in advance |

---

## Related Documents

- [Pack 3: Banking PoC](./03-pack-3-banking-poc-truelayer.md) — Scope definition
- [Acceptance Criteria](./16-acceptance-criteria.md) — Definition of done
- [Runbook](./15-runbook-local-dev.md) — Development setup
- [Demo Script](./04-demo-script.md) — Timed walkthrough
