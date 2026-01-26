"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { useState, useEffect } from "react";
import {
  LayoutDashboard,
  UserCheck,
  FileText,
  Link2,
  Shield,
  ArrowLeft,
  Sun,
  Moon,
  ChevronDown,
  Activity,
  Menu,
  X,
} from "lucide-react";
import { cn, getProviderMode, getProviderLabel } from "@/lib/utils";
import { health, truelayerStatus, getAIMode } from "@/lib/api";
import { getCustomerRef } from "@/lib/storage";

// Get API base URL for display (client-side only)
const getApiBaseUrl = () => {
  if (typeof window === "undefined") return "Loading...";
  return process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080";
};

// Get current hostname for display
const getUiHost = () => {
  if (typeof window === "undefined") return "Loading...";
  return window.location.origin;
};

const navItems = [
  { href: "/demo", label: "Overview", icon: LayoutDashboard, exact: true },
  { href: "/demo/connect", label: "Connect", icon: Link2 },
  { href: "/demo/approvals", label: "Approvals", icon: UserCheck },
  { href: "/demo/audit", label: "Audit", icon: FileText },
];

function ThemeToggle() {
  const [theme, setTheme] = useState<"light" | "dark">("light");
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
    const stored = localStorage.getItem("atlas-theme");
    const prefersDark = window.matchMedia("(prefers-color-scheme: dark)").matches;
    const initial = (stored as "light" | "dark") || (prefersDark ? "dark" : "light");
    setTheme(initial);
    document.documentElement.classList.toggle("dark", initial === "dark");
  }, []);

  const toggle = () => {
    const next = theme === "light" ? "dark" : "light";
    setTheme(next);
    localStorage.setItem("atlas-theme", next);
    document.documentElement.classList.toggle("dark", next === "dark");
  };

  if (!mounted) return null;

  return (
    <button
      onClick={toggle}
      className="w-9 h-9 rounded-lg flex items-center justify-center hover:bg-surface-alt transition-colors border border-transparent hover:border-border"
      aria-label="Toggle theme"
    >
      {theme === "light" ? (
        <Moon className="h-4 w-4 text-muted" />
      ) : (
        <Sun className="h-4 w-4 text-amber" />
      )}
    </button>
  );
}

function SystemStatus() {
  const [open, setOpen] = useState(false);
  const [showEnv, setShowEnv] = useState(false);
  const customerRef = typeof window !== "undefined" ? getCustomerRef() : "cust_demo_001";

  const healthQuery = useQuery({
    queryKey: ["health"],
    queryFn: health,
    refetchInterval: 10000,
  });

  const truelayerQuery = useQuery({
    queryKey: ["truelayer-status", customerRef],
    queryFn: () => truelayerStatus(customerRef),
    refetchInterval: 15000,
  });

  const aiModeQuery = useQuery({
    queryKey: ["ai-mode"],
    queryFn: getAIMode,
    refetchInterval: 10000,
  });

  const backendOk = !healthQuery.isLoading && !healthQuery.isError;
  const tlConnected = truelayerQuery.data?.status === "CONNECTED";
  const useTrueLayer = truelayerQuery.data?.use_truelayer ?? false;
  const bankModeLabel = truelayerQuery.data?.mode_label ?? "Loading...";
  const bankMode = truelayerQuery.data?.mode ?? "mock";

  const aiEnabled = aiModeQuery.data?.enabled ?? false;
  const aiProvider = aiModeQuery.data?.provider ?? "";
  const aiModeLabel = aiModeQuery.data?.mode_label ?? "Loading...";
  const aiMode = aiEnabled ? getProviderMode(aiProvider) : "disabled";

  // Overall status - when using TrueLayer, connection is required
  const allOk = backendOk && (!useTrueLayer || tlConnected);
  const hasWarning = backendOk && useTrueLayer && !tlConnected;

  return (
    <div className="relative">
      <button
        onClick={() => setOpen(!open)}
        className={cn(
          "flex items-center gap-2 px-3 py-1.5 rounded-lg text-xs font-medium transition-all border",
          allOk
            ? "bg-teal/10 text-teal border-teal/20"
            : hasWarning
            ? "bg-amber/10 text-amber border-amber/20"
            : "bg-coral/10 text-coral border-coral/20"
        )}
      >
        <span className={cn(
          "w-2 h-2 rounded-full",
          allOk ? "bg-teal" : hasWarning ? "bg-amber" : "bg-coral"
        )} />
        {allOk ? "All Systems" : hasWarning ? "Partial" : "Offline"}
        <ChevronDown className={cn("h-3 w-3 transition-transform", open && "rotate-180")} />
      </button>

      {open && (
        <>
          <div className="fixed inset-0 z-40" onClick={() => setOpen(false)} />
          <div className="absolute right-0 top-full mt-2 w-80 bg-surface border border-border rounded-xl shadow-lg z-50 overflow-hidden animate-fadeIn">
            <div className="p-3 border-b border-border flex items-center justify-between">
              <p className="text-xs font-medium text-muted uppercase tracking-wider">System Status</p>
              <button
                onClick={() => setShowEnv(!showEnv)}
                className="text-[10px] text-muted hover:text-foreground transition-colors"
              >
                {showEnv ? "Hide Env" : "Show Env"}
              </button>
            </div>
            <div className="p-2">
              <StatusRow
                label="Backend"
                status={healthQuery.isLoading ? "loading" : backendOk ? "ok" : "error"}
                detail={backendOk ? "Healthy" : "Unreachable"}
              />
              <StatusRow
                label="Bank Data"
                status={truelayerQuery.isLoading ? "loading" : bankMode === "real" ? "ok" : "warning"}
                detail={bankModeLabel}
              />
              {useTrueLayer && (
                <StatusRow
                  label="Connection"
                  status={truelayerQuery.isLoading ? "loading" : tlConnected ? "ok" : "warning"}
                  detail={tlConnected ? "Bank Linked" : "Not Connected"}
                />
              )}
              <StatusRow
                label="AI Assist"
                status={aiMode === "disabled" ? "off" : "ok"}
                detail={aiModeLabel}
              />
            </div>

            {/* Environment Details Panel */}
            {showEnv && (
              <div className="border-t border-border p-3 space-y-2 bg-surface-alt/50">
                <p className="text-[10px] font-medium text-muted uppercase tracking-wider mb-2">Environment</p>
                <EnvRow label="UI Host" value={getUiHost()} />
                <EnvRow label="API URL" value={getApiBaseUrl()} />
                <EnvRow label="TrueLayer" value={useTrueLayer ? "Enabled (Sandbox)" : "Mock Mode"} />
                <EnvRow label="AI Provider" value={aiProvider || "none"} />
                <EnvRow label="AI Model" value={aiModeQuery.data?.model || "none"} />
              </div>
            )}
          </div>
        </>
      )}
    </div>
  );
}

function EnvRow({ label, value }: { label: string; value: string }) {
  const isUrl = value.startsWith("http");
  const displayValue = isUrl && value.length > 35
    ? value.replace(/^https?:\/\//, "").slice(0, 32) + "..."
    : value;

  return (
    <div className="flex items-start justify-between gap-2">
      <span className="text-[10px] text-muted whitespace-nowrap">{label}:</span>
      <span
        className="text-[10px] text-foreground font-mono text-right break-all"
        title={value}
      >
        {displayValue}
      </span>
    </div>
  );
}

function StatusRow({
  label,
  status,
  detail
}: {
  label: string;
  status: "ok" | "warning" | "error" | "loading" | "off";
  detail: string;
}) {
  return (
    <div className="flex items-center justify-between px-3 py-2 rounded-lg hover:bg-surface-alt">
      <div className="flex items-center gap-2">
        <span className={cn(
          "w-1.5 h-1.5 rounded-full",
          status === "ok" && "bg-teal",
          status === "warning" && "bg-amber",
          status === "error" && "bg-coral",
          status === "loading" && "bg-muted animate-pulse",
          status === "off" && "bg-muted/50"
        )} />
        <span className="text-sm text-foreground">{label}</span>
      </div>
      <span className="text-xs text-muted">{detail}</span>
    </div>
  );
}

function DemoNav({ onClose }: { onClose?: () => void }) {
  const pathname = usePathname();

  return (
    <nav className="w-56 bg-surface border-r border-border min-h-screen flex flex-col">
      {/* Logo */}
      <Link href="/" className="block p-4 border-b border-border hover:bg-surface-alt transition-colors" onClick={onClose}>
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 rounded-lg bg-navy flex items-center justify-center">
            <Shield className="h-4 w-4 text-white" />
          </div>
          <div>
            <h1 className="text-sm font-semibold tracking-tight text-foreground">
              ATLAS
            </h1>
            <p className="text-[10px] text-muted uppercase tracking-widest">
              Demo Console
            </p>
          </div>
        </div>
      </Link>

      {/* Navigation */}
      <div className="flex-1 py-4 px-2">
        <ul className="space-y-1">
          {navItems.map((item) => {
            const isActive = item.exact
              ? pathname === item.href
              : pathname.startsWith(item.href);
            const Icon = item.icon;
            return (
              <li key={item.href}>
                <Link
                  href={item.href}
                  onClick={onClose}
                  className={cn(
                    "flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all",
                    isActive
                      ? "bg-navy text-white"
                      : "text-muted hover:bg-surface-alt hover:text-foreground"
                  )}
                >
                  <Icon className="h-4 w-4" />
                  {item.label}
                </Link>
              </li>
            );
          })}
        </ul>
      </div>

      {/* Footer */}
      <div className="p-3 border-t border-border">
        <Link
          href="/"
          onClick={onClose}
          className="flex items-center gap-2 text-xs text-muted hover:text-foreground transition-colors group px-2 py-1.5"
        >
          <ArrowLeft className="h-3.5 w-3.5 group-hover:-translate-x-0.5 transition-transform" />
          Back to Home
        </Link>
      </div>
    </nav>
  );
}

function MobileNav({ isOpen, onClose }: { isOpen: boolean; onClose: () => void }) {
  // Prevent scroll when mobile nav is open
  useEffect(() => {
    if (isOpen) {
      document.body.style.overflow = 'hidden';
    } else {
      document.body.style.overflow = '';
    }
    return () => {
      document.body.style.overflow = '';
    };
  }, [isOpen]);

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 lg:hidden">
      {/* Backdrop */}
      <div
        className="fixed inset-0 bg-navy/60 backdrop-blur-sm animate-fadeIn"
        onClick={onClose}
      />
      {/* Drawer */}
      <div className="fixed inset-y-0 left-0 w-64 animate-slideLeft">
        <DemoNav onClose={onClose} />
      </div>
    </div>
  );
}

function DemoHeader({ onMenuClick }: { onMenuClick: () => void }) {
  return (
    <header className="h-14 bg-surface border-b border-border px-3 sm:px-6 flex items-center justify-between">
      <div className="flex items-center gap-2 sm:gap-3">
        {/* Mobile menu button */}
        <button
          onClick={onMenuClick}
          className="lg:hidden w-9 h-9 rounded-lg flex items-center justify-center hover:bg-surface-alt transition-colors border border-transparent hover:border-border"
          aria-label="Open menu"
        >
          <Menu className="h-5 w-5 text-muted" />
        </button>

        <h1 className="text-sm font-medium text-foreground hidden sm:block">
          QuantumLayer ATLAS
        </h1>
        <h1 className="text-sm font-medium text-foreground sm:hidden">
          ATLAS
        </h1>
        <span className="text-[10px] px-2 py-0.5 rounded bg-amber/10 text-amber font-medium uppercase tracking-wider">
          Demo
        </span>
      </div>

      <div className="flex items-center gap-1 sm:gap-2">
        <SystemStatus />
        <ThemeToggle />
      </div>
    </header>
  );
}

export default function DemoLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const [mobileNavOpen, setMobileNavOpen] = useState(false);

  return (
    <div className="flex min-h-screen bg-background">
      {/* Desktop Nav - hidden on mobile */}
      <div className="hidden lg:block">
        <DemoNav />
      </div>

      {/* Mobile Nav Drawer */}
      <MobileNav isOpen={mobileNavOpen} onClose={() => setMobileNavOpen(false)} />

      <div className="flex-1 flex flex-col min-w-0">
        <DemoHeader onMenuClick={() => setMobileNavOpen(true)} />
        <main className="flex-1 p-3 sm:p-4 md:p-6 overflow-auto">
          <div className="animate-fadeIn max-w-6xl">{children}</div>
        </main>
      </div>
    </div>
  );
}
