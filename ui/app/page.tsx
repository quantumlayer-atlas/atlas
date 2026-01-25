"use client";

import Link from "next/link";
import {
  Shield,
  ArrowRight,
  Zap,
  Eye,
  Users,
  FileCheck,
  Server,
  Cloud,
  CheckCircle2,
  ChevronDown,
} from "lucide-react";

function LandingNav() {
  return (
    <nav className="nav-glass fixed top-0 left-0 right-0 z-50">
      <div className="max-w-6xl mx-auto px-6 h-16 flex items-center justify-between">
        <div className="flex items-center gap-2">
          <Shield className="h-6 w-6 text-neutral-900" />
          <span className="font-semibold text-neutral-900 tracking-tight">ATLAS</span>
        </div>

        <div className="hidden md:flex items-center gap-8">
          <a href="#how" className="text-sm text-neutral-600 hover:text-neutral-900 transition-colors">
            How it works
          </a>
          <a href="#journeys" className="text-sm text-neutral-600 hover:text-neutral-900 transition-colors">
            Journeys
          </a>
          <a href="#modes" className="text-sm text-neutral-600 hover:text-neutral-900 transition-colors">
            Sovereign vs Commercial
          </a>
          <Link href="/demo" className="btn-primary btn-sm">
            Demo
          </Link>
        </div>

        <Link href="/demo" className="md:hidden btn-primary btn-sm">
          Demo
        </Link>
      </div>
    </nav>
  );
}

function HeroSection() {
  return (
    <section className="hero-gradient pt-32 pb-24 px-6">
      <div className="max-w-4xl mx-auto text-center">
        <h1 className="text-4xl md:text-5xl lg:text-6xl font-semibold text-neutral-900 leading-tight mb-6 animate-fade-in-up">
          ATLAS is the governance layer that makes agentic AI safe to deploy in banking.
        </h1>

        <p className="text-lg md:text-xl text-neutral-600 max-w-2xl mx-auto mb-10 animate-fade-in-up" style={{ animationDelay: "100ms" }}>
          Deterministic policy. Privacy-first data minimisation (VEIL). Human approvals for high-risk actions. Tamper-evident audit trails.
        </p>

        <div className="flex flex-col sm:flex-row items-center justify-center gap-4 mb-16 animate-fade-in-up" style={{ animationDelay: "200ms" }}>
          <Link href="/demo" className="btn-primary btn-lg group">
            Launch Live Demo
            <ArrowRight className="ml-2 h-4 w-4 group-hover:translate-x-1 transition-transform" />
          </Link>
          <a href="#how" className="btn-outline btn-lg">
            View Architecture
          </a>
        </div>

        {/* Trust badges */}
        <div className="flex flex-wrap items-center justify-center gap-4 text-xs text-neutral-500 animate-fade-in-up" style={{ animationDelay: "300ms" }}>
          <span className="badge-outline">TrueLayer Sandbox</span>
          <span className="badge-outline">Sovereign or Commercial LLM</span>
          <span className="badge-outline">OpenAPI Contract</span>
          <span className="badge-outline">Hash-Chained Audit</span>
        </div>

        <a href="#problem" className="inline-flex flex-col items-center mt-16 text-neutral-400 hover:text-neutral-600 transition-colors">
          <ChevronDown className="h-6 w-6 animate-bounce" />
        </a>
      </div>
    </section>
  );
}

function ProblemSection() {
  const problems = [
    "Disconnected bots increase exposure and reduce control.",
    "PII leakage risk grows with every agent integration.",
    "Regulators require accountability and traceability.",
    "Banks need one control point—not a new chatbot per team.",
  ];

  return (
    <section id="problem" className="section bg-neutral-50">
      <div className="max-w-3xl mx-auto">
        <h2 className="text-3xl md:text-4xl font-semibold text-neutral-900 text-center mb-12">
          AI sprawl creates systemic risk.
        </h2>

        <ul className="space-y-4">
          {problems.map((problem, i) => (
            <li
              key={i}
              className="flex items-start gap-4 p-6 bg-white rounded-2xl border border-neutral-200"
            >
              <span className="flex-shrink-0 w-6 h-6 rounded-full bg-neutral-900 text-white text-sm font-medium flex items-center justify-center">
                {i + 1}
              </span>
              <span className="text-neutral-700 text-lg">{problem}</span>
            </li>
          ))}
        </ul>
      </div>
    </section>
  );
}

function HowItWorksSection() {
  const steps = [
    {
      icon: Zap,
      title: "Intercept",
      subtitle: "Agent Gateway",
      description: "All agent requests flow through a single control point.",
    },
    {
      icon: Shield,
      title: "Decide",
      subtitle: "Deterministic PDP",
      description: "Policy decisions are rule-based, auditable, and testable.",
    },
    {
      icon: Eye,
      title: "Minimise",
      subtitle: "VEIL-lite",
      description: "Sensitive data is transformed before reaching agents.",
    },
    {
      icon: FileCheck,
      title: "Prove",
      subtitle: "Audit Ledger",
      description: "Every action is logged with cryptographic hash chain.",
    },
  ];

  return (
    <section id="how" className="section">
      <div className="max-w-5xl mx-auto">
        <h2 className="text-3xl md:text-4xl font-semibold text-neutral-900 text-center mb-4">
          How it works
        </h2>
        <p className="text-neutral-500 text-center mb-16 max-w-xl mx-auto">
          A four-step governance loop that wraps every agent interaction.
        </p>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          {steps.map((step, i) => {
            const Icon = step.icon;
            return (
              <div key={i} className="feature-card text-center">
                <div className="inline-flex items-center justify-center w-12 h-12 rounded-2xl bg-neutral-100 mb-6">
                  <Icon className="h-6 w-6 text-neutral-700" />
                </div>
                <div className="text-xs text-neutral-400 uppercase tracking-wider mb-1">
                  Step {i + 1}
                </div>
                <h3 className="text-xl font-semibold text-neutral-900 mb-1">
                  {step.title}
                </h3>
                <p className="text-sm text-neutral-500 mb-3">{step.subtitle}</p>
                <p className="text-sm text-neutral-600">{step.description}</p>
              </div>
            );
          })}
        </div>

        <p className="text-center text-sm text-neutral-500 mt-12 border-t border-neutral-200 pt-8">
          AI can assist humans—but never has authority.
        </p>
      </div>
    </section>
  );
}

function JourneysSection() {
  const journeys = [
    {
      title: "Balance Check",
      risk: "LOW",
      riskColor: "bg-green-100 text-green-700",
      outcome: "Auto-allow",
      description: "Real sandbox data returned immediately.",
    },
    {
      title: "Transactions",
      risk: "MEDIUM",
      riskColor: "bg-amber-100 text-amber-700",
      outcome: "Allowed with obligations",
      description: "VEIL sanitisation removes merchant names and references.",
    },
    {
      title: "Payment Initiation",
      risk: "HIGH",
      riskColor: "bg-red-100 text-red-700",
      outcome: "Requires HITL",
      description: "Human approval required. AI generates advisory brief.",
    },
  ];

  return (
    <section id="journeys" className="section bg-neutral-50">
      <div className="max-w-5xl mx-auto">
        <h2 className="text-3xl md:text-4xl font-semibold text-neutral-900 text-center mb-4">
          Live Demo Journeys
        </h2>
        <p className="text-neutral-500 text-center mb-16 max-w-xl mx-auto">
          Three risk profiles. Three different governance paths.
        </p>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-12">
          {journeys.map((journey, i) => (
            <div key={i} className="feature-card">
              <span className={`badge ${journey.riskColor} mb-4`}>
                {journey.risk}
              </span>
              <h3 className="text-xl font-semibold text-neutral-900 mb-2">
                {journey.title}
              </h3>
              <p className="text-sm font-medium text-neutral-700 mb-2">
                {journey.outcome}
              </p>
              <p className="text-sm text-neutral-500">{journey.description}</p>
            </div>
          ))}
        </div>

        <div className="text-center">
          <Link href="/demo" className="btn-primary btn-lg group">
            Try these journeys
            <ArrowRight className="ml-2 h-4 w-4 group-hover:translate-x-1 transition-transform" />
          </Link>
        </div>
      </div>
    </section>
  );
}

function SovereignSection() {
  return (
    <section id="modes" className="section">
      <div className="max-w-5xl mx-auto">
        <h2 className="text-3xl md:text-4xl font-semibold text-neutral-900 text-center mb-4">
          Sovereign vs Commercial AI
        </h2>
        <p className="text-neutral-500 text-center mb-16 max-w-xl mx-auto">
          Same governance. Different inference boundary.
        </p>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-8">
          {/* Sovereign */}
          <div className="feature-card">
            <div className="flex items-center gap-3 mb-6">
              <div className="w-10 h-10 rounded-xl bg-purple-100 flex items-center justify-center">
                <Server className="h-5 w-5 text-purple-700" />
              </div>
              <div>
                <h3 className="font-semibold text-neutral-900">Sovereign Mode</h3>
                <p className="text-xs text-neutral-500">On-premises inference</p>
              </div>
            </div>
            <ul className="space-y-3">
              <li className="flex items-start gap-2 text-sm text-neutral-600">
                <CheckCircle2 className="h-4 w-4 text-purple-600 mt-0.5 flex-shrink-0" />
                Data never leaves your infrastructure
              </li>
              <li className="flex items-start gap-2 text-sm text-neutral-600">
                <CheckCircle2 className="h-4 w-4 text-purple-600 mt-0.5 flex-shrink-0" />
                Ollama with local models (Llama, Mistral)
              </li>
              <li className="flex items-start gap-2 text-sm text-neutral-600">
                <CheckCircle2 className="h-4 w-4 text-purple-600 mt-0.5 flex-shrink-0" />
                Full regulatory compliance
              </li>
            </ul>
          </div>

          {/* Commercial */}
          <div className="feature-card">
            <div className="flex items-center gap-3 mb-6">
              <div className="w-10 h-10 rounded-xl bg-blue-100 flex items-center justify-center">
                <Cloud className="h-5 w-5 text-blue-700" />
              </div>
              <div>
                <h3 className="font-semibold text-neutral-900">Commercial Mode</h3>
                <p className="text-xs text-neutral-500">Cloud inference</p>
              </div>
            </div>
            <ul className="space-y-3">
              <li className="flex items-start gap-2 text-sm text-neutral-600">
                <CheckCircle2 className="h-4 w-4 text-blue-600 mt-0.5 flex-shrink-0" />
                OpenAI, Azure OpenAI, Anthropic
              </li>
              <li className="flex items-start gap-2 text-sm text-neutral-600">
                <CheckCircle2 className="h-4 w-4 text-blue-600 mt-0.5 flex-shrink-0" />
                No infrastructure to manage
              </li>
              <li className="flex items-start gap-2 text-sm text-neutral-600">
                <CheckCircle2 className="h-4 w-4 text-blue-600 mt-0.5 flex-shrink-0" />
                Enterprise SLAs available
              </li>
            </ul>
          </div>
        </div>

        <p className="text-center text-sm text-neutral-500 mt-12 max-w-lg mx-auto">
          In both modes, AI only generates advisory briefs. Policy decisions remain deterministic.
        </p>
      </div>
    </section>
  );
}

function Footer() {
  return (
    <footer className="border-t border-neutral-200 py-12 px-6">
      <div className="max-w-5xl mx-auto flex flex-col md:flex-row items-center justify-between gap-6">
        <div className="flex items-center gap-2">
          <Shield className="h-5 w-5 text-neutral-400" />
          <span className="text-sm text-neutral-500">QuantumLayer ATLAS</span>
        </div>

        <div className="flex items-center gap-6 text-sm">
          <Link href="/demo" className="text-neutral-600 hover:text-neutral-900 transition-colors">
            Open Demo
          </Link>
          <a
            href="http://localhost:8080/swagger"
            target="_blank"
            rel="noopener noreferrer"
            className="text-neutral-600 hover:text-neutral-900 transition-colors"
          >
            Docs (OpenAPI)
          </a>
        </div>

        <p className="text-xs text-neutral-400">
          PoC uses TrueLayer sandbox data
        </p>
      </div>
    </footer>
  );
}

export default function LandingPage() {
  return (
    <div className="min-h-screen">
      <LandingNav />
      <main>
        <HeroSection />
        <ProblemSection />
        <HowItWorksSection />
        <JourneysSection />
        <SovereignSection />
      </main>
      <Footer />
    </div>
  );
}
