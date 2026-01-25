"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import {
  LayoutDashboard,
  UserCheck,
  FileText,
  Link2,
  Shield,
  ArrowLeft,
  CheckCircle2,
  AlertCircle,
  Loader2,
} from "lucide-react";
import { cn, getProviderMode, getProviderLabel } from "@/lib/utils";
import { health, truelayerStatus } from "@/lib/api";
import { getCustomerRef } from "@/lib/storage";

const navItems = [
  { href: "/demo", label: "Overview", icon: LayoutDashboard, exact: true },
  { href: "/demo/connect", label: "Connect", icon: Link2 },
  { href: "/demo/approvals", label: "Approvals", icon: UserCheck },
  { href: "/demo/audit", label: "Audit", icon: FileText },
];

function DemoNav() {
  const pathname = usePathname();

  return (
    <nav className="w-56 bg-white border-r border-neutral-200 min-h-screen flex flex-col">
      <div className="p-5 border-b border-neutral-100">
        <div className="flex items-center gap-2.5">
          <Shield className="h-6 w-6 text-neutral-900" />
          <div>
            <h1 className="text-sm font-semibold tracking-tight text-neutral-900">
              ATLAS
            </h1>
            <p className="text-[10px] text-neutral-500 uppercase tracking-wider">
              Demo Console
            </p>
          </div>
        </div>
      </div>

      <div className="flex-1 py-4">
        <ul className="space-y-0.5 px-2">
          {navItems.map((item) => {
            const isActive = item.exact
              ? pathname === item.href
              : pathname.startsWith(item.href);
            const Icon = item.icon;
            return (
              <li key={item.href}>
                <Link
                  href={item.href}
                  className={cn(
                    "flex items-center gap-2.5 px-3 py-2 rounded-lg text-sm font-medium transition-colors",
                    isActive
                      ? "bg-neutral-100 text-neutral-900"
                      : "text-neutral-600 hover:bg-neutral-50 hover:text-neutral-900"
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

      <div className="p-4 border-t border-neutral-100">
        <Link
          href="/"
          className="flex items-center gap-2 text-xs text-neutral-500 hover:text-neutral-700 transition-colors"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Back to Landing
        </Link>
      </div>
    </nav>
  );
}

function StatusPill({
  label,
  status,
  detail,
}: {
  label: string;
  status: "ok" | "error" | "loading" | "warning";
  detail?: string;
}) {
  const config = {
    ok: { dot: "bg-green-500", text: "text-green-700", bg: "bg-green-50" },
    error: { dot: "bg-red-500", text: "text-red-700", bg: "bg-red-50" },
    warning: { dot: "bg-amber-500", text: "text-amber-700", bg: "bg-amber-50" },
    loading: { dot: "bg-neutral-400 animate-pulse", text: "text-neutral-600", bg: "bg-neutral-50" },
  };

  const c = config[status];

  return (
    <div className={`flex items-center gap-2 px-3 py-1.5 rounded-full text-xs ${c.bg}`}>
      <span className={`w-1.5 h-1.5 rounded-full ${c.dot}`} />
      <span className={c.text}>{label}</span>
      {detail && <span className="text-neutral-500">· {detail}</span>}
    </div>
  );
}

function DemoHeader() {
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

  const backendStatus = healthQuery.isLoading
    ? "loading"
    : healthQuery.isError
    ? "error"
    : "ok";

  const tlStatus = truelayerQuery.isLoading
    ? "loading"
    : truelayerQuery.isError
    ? "warning"
    : truelayerQuery.data?.status === "CONNECTED"
    ? "ok"
    : "warning";

  // Get AI mode from localStorage
  const aiProvider =
    typeof window !== "undefined"
      ? localStorage.getItem("atlas_ai_provider") || undefined
      : undefined;
  const aiMode = getProviderMode(aiProvider);
  const aiLabel = aiProvider ? getProviderLabel(aiProvider) : "Disabled";

  return (
    <header className="h-14 bg-white border-b border-neutral-200 px-6 flex items-center justify-between">
      <div className="flex items-center gap-4">
        <h1 className="text-sm font-medium text-neutral-900">
          QuantumLayer ATLAS
        </h1>
        <span className="badge-secondary text-[10px] uppercase tracking-wider">
          Demo
        </span>
      </div>

      <div className="flex items-center gap-3">
        <StatusPill
          label="Backend"
          status={backendStatus}
          detail={backendStatus === "ok" ? "Healthy" : undefined}
        />
        <StatusPill
          label="TrueLayer"
          status={tlStatus}
          detail={tlStatus === "ok" ? "Connected" : "Not connected"}
        />
        <StatusPill
          label="AI"
          status={aiMode === "disabled" ? "warning" : "ok"}
          detail={aiLabel}
        />
      </div>
    </header>
  );
}

export default function DemoLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="flex min-h-screen bg-neutral-50">
      <DemoNav />
      <div className="flex-1 flex flex-col">
        <DemoHeader />
        <main className="flex-1 p-8">
          <div className="animate-fade-in">{children}</div>
        </main>
      </div>
    </div>
  );
}
