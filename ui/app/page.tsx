"use client";

import Link from "next/link";
import { useState, useEffect } from "react";
import {
  Shield,
  ArrowRight,
  Zap,
  Eye,
  FileCheck,
  Server,
  Cloud,
  CheckCircle2,
  Moon,
  Sun,
  ExternalLink,
  Lock,
  Fingerprint,
  Activity,
} from "lucide-react";

/* ═══════════════════════════════════════════════════════════════
   Theme Toggle
   ═══════════════════════════════════════════════════════════════ */

function ThemeToggle() {
  const [isDark, setIsDark] = useState(false);

  useEffect(() => {
    setIsDark(document.documentElement.classList.contains("dark"));
  }, []);

  const toggle = () => {
    const newTheme = !isDark;
    setIsDark(newTheme);
    document.documentElement.classList.toggle("dark", newTheme);
    localStorage.setItem("atlas-theme", newTheme ? "dark" : "light");
  };

  return (
    <button
      onClick={toggle}
      className="btn-ghost btn-icon"
      aria-label="Toggle theme"
    >
      {isDark ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
    </button>
  );
}

/* ═══════════════════════════════════════════════════════════════
   Navigation
   ═══════════════════════════════════════════════════════════════ */

function LandingNav() {
  const [scrolled, setScrolled] = useState(false);

  useEffect(() => {
    const handleScroll = () => setScrolled(window.scrollY > 20);
    window.addEventListener("scroll", handleScroll);
    return () => window.removeEventListener("scroll", handleScroll);
  }, []);

  return (
    <nav
      className={`nav-glass fixed top-0 left-0 right-0 z-50 transition-all duration-300 ${
        scrolled ? "shadow-sm" : ""
      }`}
    >
      <div className="max-w-6xl mx-auto px-6 h-16 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 rounded-lg bg-[hsl(var(--navy))] dark:bg-[hsl(var(--amber))] flex items-center justify-center">
            <Shield className="h-4 w-4 text-white dark:text-[hsl(220,50%,7%)]" />
          </div>
          <span className="font-semibold text-[hsl(var(--foreground))] tracking-tight">
            ATLAS
          </span>
        </div>

        <div className="hidden md:flex items-center gap-1">
          <a href="#how" className="btn-ghost btn-sm">
            How it works
          </a>
          <a href="#journeys" className="btn-ghost btn-sm">
            Journeys
          </a>
          <a href="#modes" className="btn-ghost btn-sm">
            Deployment
          </a>
        </div>

        <div className="flex items-center gap-2">
          <ThemeToggle />
          <Link href="/demo" className="btn-primary btn-sm">
            Launch Demo
            <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </div>
      </div>
    </nav>
  );
}

/* ═══════════════════════════════════════════════════════════════
   Hero Section
   ═══════════════════════════════════════════════════════════════ */

function HeroSection() {
  return (
    <section className="hero-gradient min-h-[90vh] flex items-center pt-16">
      <div className="max-w-5xl mx-auto px-6 py-20">
        <div className="text-center">
          {/* Eyebrow */}
          <div className="animate-fade-up opacity-0 delay-1 inline-flex items-center gap-2 px-4 py-2 rounded-full border border-[hsl(var(--border))] bg-[hsl(var(--card))] mb-8">
            <span className="status-ok" />
            <span className="text-sm text-[hsl(var(--foreground-muted))]">
              Governance for Autonomous Systems
            </span>
          </div>

          {/* Headline */}
          <h1 className="animate-fade-up opacity-0 delay-2 text-4xl md:text-5xl lg:text-6xl font-normal text-[hsl(var(--foreground))] leading-[1.1] mb-6 max-w-4xl mx-auto">
            The control plane that makes{" "}
            <span className="text-[hsl(var(--amber))]">agentic AI</span> safe to
            deploy in banking
          </h1>

          {/* Subheadline */}
          <p className="animate-fade-up opacity-0 delay-3 text-lg md:text-xl text-[hsl(var(--foreground-muted))] max-w-2xl mx-auto mb-10 leading-relaxed">
            Deterministic policy decisions. Privacy-first data minimisation.
            Human approvals for high-risk actions. Tamper-evident audit trails.
          </p>

          {/* CTAs */}
          <div className="animate-fade-up opacity-0 delay-4 flex flex-col sm:flex-row items-center justify-center gap-4 mb-16">
            <Link href="/demo" className="btn-primary btn-lg group">
              Launch Live Demo
              <ArrowRight className="h-4 w-4 group-hover:translate-x-0.5 transition-transform" />
            </Link>
            <a href="#how" className="btn-secondary btn-lg">
              View Architecture
            </a>
          </div>

          {/* Trust badges */}
          <div className="animate-fade-up opacity-0 delay-5 flex flex-wrap items-center justify-center gap-3">
            {[
              "TrueLayer Sandbox",
              "Sovereign or Commercial LLM",
              "OpenAPI Contract",
              "Hash-Chained Audit",
            ].map((badge) => (
              <span key={badge} className="badge-outline">
                {badge}
              </span>
            ))}
          </div>
        </div>

        {/* Governance Flow Visualization */}
        <div className="mt-20 hidden lg:block animate-fade-up opacity-0 delay-5">
          <div className="relative max-w-3xl mx-auto">
            <div className="flex items-center justify-between">
              {[
                { icon: Zap, label: "Intercept", color: "amber" },
                { icon: Shield, label: "Decide", color: "navy" },
                { icon: Eye, label: "Minimise", color: "teal" },
                { icon: FileCheck, label: "Prove", color: "amber" },
              ].map((step, i) => {
                const Icon = step.icon;
                return (
                  <div key={i} className="flex flex-col items-center gap-3">
                    <div className="governance-node active">
                      <Icon className="h-5 w-5 text-[hsl(var(--foreground))]" />
                    </div>
                    <span className="text-xs font-medium text-[hsl(var(--foreground-muted))]">
                      {step.label}
                    </span>
                  </div>
                );
              })}
            </div>
            {/* Connector lines */}
            <div className="absolute top-6 left-[60px] right-[60px] h-0.5">
              <div className="h-full bg-gradient-to-r from-[hsl(var(--amber))] via-[hsl(var(--teal))] to-[hsl(var(--amber))] opacity-30" />
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}

/* ═══════════════════════════════════════════════════════════════
   Problem Section
   ═══════════════════════════════════════════════════════════════ */

function ProblemSection() {
  const problems = [
    {
      icon: Activity,
      title: "Uncontrolled exposure",
      description: "Disconnected bots increase attack surface and reduce visibility",
    },
    {
      icon: Fingerprint,
      title: "PII leakage risk",
      description: "Sensitive data flows to agents without privacy controls",
    },
    {
      icon: FileCheck,
      title: "Regulatory pressure",
      description: "FCA Consumer Duty requires accountability and audit trails",
    },
    {
      icon: Lock,
      title: "Fragmented control",
      description: "Banks need one control point—not a new chatbot per team",
    },
  ];

  return (
    <section id="problem" className="section bg-[hsl(var(--background-subtle))]">
      <div className="max-w-5xl mx-auto">
        <div className="text-center mb-16">
          <h2 className="text-3xl md:text-4xl text-[hsl(var(--foreground))] mb-4">
            AI sprawl creates systemic risk
          </h2>
          <p className="text-[hsl(var(--foreground-muted))] max-w-xl mx-auto">
            Without governance, every new agent integration compounds your exposure
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {problems.map((problem, i) => {
            const Icon = problem.icon;
            return (
              <div
                key={i}
                className="card p-5 flex items-start gap-4 animate-fade-up opacity-0"
                style={{ animationDelay: `${i * 100}ms` }}
              >
                <div className="w-10 h-10 rounded-lg bg-[hsl(var(--coral-soft))] flex items-center justify-center flex-shrink-0">
                  <Icon className="h-5 w-5 text-[hsl(var(--coral))]" />
                </div>
                <div>
                  <h3 className="font-semibold text-[hsl(var(--foreground))] mb-1">
                    {problem.title}
                  </h3>
                  <p className="text-sm text-[hsl(var(--foreground-muted))]">
                    {problem.description}
                  </p>
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
}

/* ═══════════════════════════════════════════════════════════════
   How It Works Section
   ═══════════════════════════════════════════════════════════════ */

function HowItWorksSection() {
  const steps = [
    {
      icon: Zap,
      title: "Intercept",
      subtitle: "Agent Gateway",
      description:
        "All agent requests flow through a single control point with authentication, validation, and rate limiting.",
      color: "amber",
    },
    {
      icon: Shield,
      title: "Decide",
      subtitle: "Deterministic PDP",
      description:
        "Policy decisions are rule-based, auditable, and testable. No AI in the critical decision path.",
      color: "navy",
    },
    {
      icon: Eye,
      title: "Minimise",
      subtitle: "VEIL-lite Privacy",
      description:
        "Sensitive data is transformed before reaching agents. Redaction, masking, aggregation.",
      color: "teal",
    },
    {
      icon: FileCheck,
      title: "Prove",
      subtitle: "Audit Ledger",
      description:
        "Every action logged with cryptographic hash chain. Tamper-evident, exportable, compliant.",
      color: "amber",
    },
  ];

  return (
    <section id="how" className="section">
      <div className="max-w-5xl mx-auto">
        <div className="text-center mb-16">
          <h2 className="text-3xl md:text-4xl text-[hsl(var(--foreground))] mb-4">
            Four-step governance loop
          </h2>
          <p className="text-[hsl(var(--foreground-muted))] max-w-xl mx-auto">
            Every agent interaction is intercepted, evaluated, transformed, and logged
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          {steps.map((step, i) => {
            const Icon = step.icon;
            return (
              <div
                key={i}
                className="feature-card text-center animate-fade-up opacity-0"
                style={{ animationDelay: `${i * 100}ms` }}
              >
                <div className="inline-flex items-center justify-center w-12 h-12 rounded-xl bg-[hsl(var(--background-subtle))] mb-5">
                  <Icon className="h-6 w-6 text-[hsl(var(--foreground))]" />
                </div>
                <div className="text-xs font-medium text-[hsl(var(--amber))] uppercase tracking-wider mb-2">
                  Step {i + 1}
                </div>
                <h3 className="text-lg font-semibold text-[hsl(var(--foreground))] mb-1">
                  {step.title}
                </h3>
                <p className="text-sm font-medium text-[hsl(var(--foreground-muted))] mb-3">
                  {step.subtitle}
                </p>
                <p className="text-sm text-[hsl(var(--foreground-muted))] leading-relaxed">
                  {step.description}
                </p>
              </div>
            );
          })}
        </div>

        <div className="mt-12 text-center">
          <div className="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[hsl(var(--amber-soft))] border border-[hsl(var(--amber))/20]">
            <Shield className="h-4 w-4 text-[hsl(var(--amber))]" />
            <span className="text-sm font-medium text-[hsl(var(--amber))]">
              AI can assist humans—but never has authority
            </span>
          </div>
        </div>
      </div>
    </section>
  );
}

/* ═══════════════════════════════════════════════════════════════
   Journeys Section
   ═══════════════════════════════════════════════════════════════ */

function JourneysSection() {
  const journeys = [
    {
      title: "Balance Check",
      risk: "LOW",
      riskClass: "badge-low",
      outcome: "Auto-allow",
      description: "Read-only, non-sensitive. Real sandbox data returned immediately.",
      latency: "< 500ms",
    },
    {
      title: "Transactions",
      risk: "MEDIUM",
      riskClass: "badge-medium",
      outcome: "Allow with obligations",
      description: "VEIL sanitisation removes merchant names, descriptions, references.",
      latency: "< 1s",
    },
    {
      title: "Payment Initiation",
      risk: "HIGH",
      riskClass: "badge-high",
      outcome: "Requires HITL",
      description: "Human approval required. AI generates advisory brief for operator.",
      latency: "Approval wait",
    },
  ];

  return (
    <section id="journeys" className="section bg-[hsl(var(--background-subtle))]">
      <div className="max-w-5xl mx-auto">
        <div className="text-center mb-16">
          <h2 className="text-3xl md:text-4xl text-[hsl(var(--foreground))] mb-4">
            Live demo journeys
          </h2>
          <p className="text-[hsl(var(--foreground-muted))] max-w-xl mx-auto">
            Three risk profiles. Three different governance paths.
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-12">
          {journeys.map((journey, i) => (
            <div
              key={i}
              className="card p-6 animate-fade-up opacity-0"
              style={{ animationDelay: `${i * 100}ms` }}
            >
              <div className="flex items-center justify-between mb-4">
                <span className={journey.riskClass}>{journey.risk}</span>
                <span className="text-xs text-[hsl(var(--foreground-muted))] font-mono">
                  {journey.latency}
                </span>
              </div>
              <h3 className="text-lg font-semibold text-[hsl(var(--foreground))] mb-2">
                {journey.title}
              </h3>
              <p className="text-sm font-medium text-[hsl(var(--foreground))] mb-2">
                {journey.outcome}
              </p>
              <p className="text-sm text-[hsl(var(--foreground-muted))] leading-relaxed">
                {journey.description}
              </p>
            </div>
          ))}
        </div>

        <div className="text-center">
          <Link href="/demo" className="btn-primary btn-lg group">
            Try these journeys
            <ArrowRight className="h-4 w-4 group-hover:translate-x-0.5 transition-transform" />
          </Link>
        </div>
      </div>
    </section>
  );
}

/* ═══════════════════════════════════════════════════════════════
   Deployment Modes Section
   ═══════════════════════════════════════════════════════════════ */

function DeploymentSection() {
  return (
    <section id="modes" className="section">
      <div className="max-w-5xl mx-auto">
        <div className="text-center mb-16">
          <h2 className="text-3xl md:text-4xl text-[hsl(var(--foreground))] mb-4">
            Sovereign or Commercial AI
          </h2>
          <p className="text-[hsl(var(--foreground-muted))] max-w-xl mx-auto">
            Same governance. Different inference boundary.
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-8">
          {/* Sovereign */}
          <div className="card p-6 animate-fade-up opacity-0 delay-1">
            <div className="flex items-center gap-4 mb-6">
              <div className="w-12 h-12 rounded-xl bg-[hsl(168,60%,95%)] dark:bg-[hsl(168,60%,12%)] flex items-center justify-center">
                <Server className="h-6 w-6 text-[hsl(var(--teal))]" />
              </div>
              <div>
                <h3 className="font-semibold text-[hsl(var(--foreground))]">
                  Sovereign Mode
                </h3>
                <p className="text-sm text-[hsl(var(--foreground-muted))]">
                  On-premises inference
                </p>
              </div>
            </div>
            <ul className="space-y-3">
              {[
                "Data never leaves your infrastructure",
                "Ollama with local models (Llama, Mistral)",
                "Full regulatory compliance",
              ].map((item, i) => (
                <li
                  key={i}
                  className="flex items-start gap-3 text-sm text-[hsl(var(--foreground-muted))]"
                >
                  <CheckCircle2 className="h-4 w-4 text-[hsl(var(--teal))] mt-0.5 flex-shrink-0" />
                  {item}
                </li>
              ))}
            </ul>
          </div>

          {/* Commercial */}
          <div className="card p-6 animate-fade-up opacity-0 delay-2">
            <div className="flex items-center gap-4 mb-6">
              <div className="w-12 h-12 rounded-xl bg-[hsl(var(--amber-soft))] flex items-center justify-center">
                <Cloud className="h-6 w-6 text-[hsl(var(--amber))]" />
              </div>
              <div>
                <h3 className="font-semibold text-[hsl(var(--foreground))]">
                  Commercial Mode
                </h3>
                <p className="text-sm text-[hsl(var(--foreground-muted))]">
                  Cloud inference
                </p>
              </div>
            </div>
            <ul className="space-y-3">
              {[
                "OpenAI, Azure OpenAI, Anthropic",
                "No infrastructure to manage",
                "Enterprise SLAs available",
              ].map((item, i) => (
                <li
                  key={i}
                  className="flex items-start gap-3 text-sm text-[hsl(var(--foreground-muted))]"
                >
                  <CheckCircle2 className="h-4 w-4 text-[hsl(var(--amber))] mt-0.5 flex-shrink-0" />
                  {item}
                </li>
              ))}
            </ul>
          </div>
        </div>

        <div className="mt-8 text-center">
          <p className="text-sm text-[hsl(var(--foreground-muted))]">
            In both modes, AI only generates advisory briefs. Policy decisions
            remain deterministic.
          </p>
        </div>
      </div>
    </section>
  );
}

/* ═══════════════════════════════════════════════════════════════
   Footer
   ═══════════════════════════════════════════════════════════════ */

function Footer() {
  return (
    <footer className="border-t border-[hsl(var(--border))] py-12 px-6">
      <div className="max-w-5xl mx-auto flex flex-col md:flex-row items-center justify-between gap-6">
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 rounded-lg bg-[hsl(var(--navy))] dark:bg-[hsl(var(--amber))] flex items-center justify-center">
            <Shield className="h-4 w-4 text-white dark:text-[hsl(220,50%,7%)]" />
          </div>
          <span className="text-sm text-[hsl(var(--foreground-muted))]">
            QuantumLayer ATLAS
          </span>
        </div>

        <div className="flex items-center gap-6 text-sm">
          <Link
            href="/demo"
            className="text-[hsl(var(--foreground-muted))] hover:text-[hsl(var(--foreground))] transition-colors"
          >
            Open Demo
          </Link>
          <a
            href="http://localhost:8080/swagger"
            target="_blank"
            rel="noopener noreferrer"
            className="text-[hsl(var(--foreground-muted))] hover:text-[hsl(var(--foreground))] transition-colors inline-flex items-center gap-1"
          >
            API Docs
            <ExternalLink className="h-3 w-3" />
          </a>
        </div>

        <p className="text-xs text-[hsl(var(--foreground-muted))]">
          PoC uses TrueLayer sandbox data
        </p>
      </div>
    </footer>
  );
}

/* ═══════════════════════════════════════════════════════════════
   Main Page
   ═══════════════════════════════════════════════════════════════ */

export default function LandingPage() {
  return (
    <div className="min-h-screen">
      <LandingNav />
      <main>
        <HeroSection />
        <ProblemSection />
        <HowItWorksSection />
        <JourneysSection />
        <DeploymentSection />
      </main>
      <Footer />
    </div>
  );
}
