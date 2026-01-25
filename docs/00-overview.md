# QuantumLayer ATLAS Documentation

## Document Index

This repository contains the complete documentation for **QuantumLayer ATLAS** (Governance for Autonomous Systems) and the Banking PoC demonstration using TrueLayer Sandbox.

---

## What is ATLAS?

ATLAS is QuantumLayer's governance and control plane for autonomous systems. It sits between AI agents (voice assistants, chatbots, third-party automation) and sensitive backend systems, enforcing deterministic policy gates, privacy transformations, human-in-the-loop approval workflows, and complete audit trails.

**ATLAS does not make decisions. ATLAS governs decisions made by others.**

---

## Document Structure

### Strategic Packs

| Document | Purpose | Audience |
|----------|---------|----------|
| [01 - Pack 1: Grand Vision](./01-pack-1-grand-vision.md) | Why ATLAS exists, what problem it solves | Executives, Business Stakeholders |
| [02 - Pack 2: Reference Architecture](./02-pack-2-reference-architecture.md) | Technical architecture, trust boundaries, deployment models | Architects, Technical Leads |
| [03 - Pack 3: Banking PoC](./03-pack-3-banking-poc-truelayer.md) | Demo-scoped PoC specification using TrueLayer | Product, Engineering, Demo Team |

### Demo & Specification

| Document | Purpose |
|----------|---------|
| [04 - Demo Script](./04-demo-script.md) | Timed 10-minute walkthrough for live demonstration |
| [05 - API Specification](./05-api-spec.md) | Complete API endpoints with request/response examples |
| [06 - Data Models](./06-data-models.md) | Core data structures and schemas |

### Component Deep-Dives

| Document | Purpose |
|----------|---------|
| [07 - Policy Engine](./07-policy-engine.md) | Deterministic risk classification and policy rules |
| [08 - VEIL-lite](./08-veil-lite.md) | Privacy-first data sanitisation transformations |
| [09 - Workflow Orchestrator](./09-workflow-orchestrator.md) | State machine and workflow coordination |
| [10 - TrueLayer Auth Integration](./10-truelayer-auth-integration.md) | OAuth flow, token management, sandbox setup |

### Security & Operations

| Document | Purpose |
|----------|---------|
| [11 - Security Threat Model](./11-security-threat-model-lite.md) | Threats, attack vectors, mitigations |
| [12 - Audit Ledger & Export](./12-audit-ledger-and-export.md) | Append-only logging and compliance export |
| [13 - Observability](./13-observability.md) | Metrics, tracing, correlation IDs |

### Build & Delivery

| Document | Purpose |
|----------|---------|
| [14 - Build Plan](./14-build-plan-week-by-week.md) | Week-by-week delivery schedule |
| [15 - Runbook: Local Dev](./15-runbook-local-dev.md) | Setup, environment, running the demo |
| [16 - Acceptance Criteria](./16-acceptance-criteria.md) | Definition of "done" for PoC |
| [17 - Open Questions](./17-open-questions-and-assumptions.md) | Assumptions and items requiring clarification |

---

## Quick Links

- **I want to understand what ATLAS is** → [Pack 1: Grand Vision](./01-pack-1-grand-vision.md)
- **I want to understand how it works** → [Pack 2: Reference Architecture](./02-pack-2-reference-architecture.md)
- **I want to see the demo scope** → [Pack 3: Banking PoC](./03-pack-3-banking-poc-truelayer.md)
- **I want to run the demo** → [Demo Script](./04-demo-script.md) + [Runbook](./15-runbook-local-dev.md)
- **I want to build it** → [Build Plan](./14-build-plan-week-by-week.md)

---

## Key Terminology

| Term | Definition |
|------|------------|
| **ATLAS** | QuantumLayer's governance product for autonomous systems |
| **Agent Gateway** | Entry point that receives and validates agent requests |
| **Policy Decision Point (PDP)** | Deterministic engine that classifies risk and determines outcomes |
| **VEIL-lite** | Privacy transformation layer that sanitises sensitive data |
| **Human-in-the-loop (HITL)** | Workflow for human approval of high-risk actions |
| **Audit Ledger** | Append-only log of all governance decisions and actions |
| **Adapter** | Integration layer connecting ATLAS to external systems (e.g., TrueLayer) |

---

## PoC Demo Summary

The Banking PoC demonstrates ATLAS governing an external agent (simulating Siri/Alexa) attempting banking actions:

| Action | Risk Level | ATLAS Response |
|--------|------------|----------------|
| Check balance | LOW | Auto-allow, return balance |
| View transactions | MEDIUM | Allow with sanitised response (no merchant names, aggregated) |
| Initiate £50 payment | HIGH | Block until human approval, then execute via TrueLayer |

**Tech Stack:** TrueLayer Sandbox (real OAuth, no real money)

---

## Timeline

- **Target Demo:** March 2025
- **Build Duration:** ~6 weeks
- **Week 2 Checkpoint:** Working end-to-end demo

---

*Last updated: January 2025*
