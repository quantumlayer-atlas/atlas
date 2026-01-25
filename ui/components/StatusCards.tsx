"use client";

import { useQuery } from "@tanstack/react-query";
import { health, ready, truelayerStatus } from "@/lib/api";
import { getCustomerRef } from "@/lib/storage";
import { getProviderMode, getProviderLabel } from "@/lib/utils";
import {
  Activity,
  CheckCircle2,
  XCircle,
  AlertCircle,
  Loader2,
  Building2,
  Cpu,
} from "lucide-react";

interface StatusCardProps {
  title: string;
  status: "ok" | "error" | "loading" | "warning";
  detail?: string;
  icon: React.ReactNode;
}

function StatusCard({ title, status, detail, icon }: StatusCardProps) {
  const statusConfig = {
    ok: {
      bg: "bg-green-50",
      border: "border-green-100",
      iconBg: "bg-green-100",
      statusIcon: <CheckCircle2 className="h-4 w-4 text-green-600" />,
      text: "text-green-700",
    },
    error: {
      bg: "bg-red-50",
      border: "border-red-100",
      iconBg: "bg-red-100",
      statusIcon: <XCircle className="h-4 w-4 text-red-600" />,
      text: "text-red-700",
    },
    warning: {
      bg: "bg-amber-50",
      border: "border-amber-100",
      iconBg: "bg-amber-100",
      statusIcon: <AlertCircle className="h-4 w-4 text-amber-600" />,
      text: "text-amber-700",
    },
    loading: {
      bg: "bg-neutral-50",
      border: "border-neutral-100",
      iconBg: "bg-neutral-100",
      statusIcon: <Loader2 className="h-4 w-4 text-neutral-500 animate-spin" />,
      text: "text-neutral-600",
    },
  };

  const config = statusConfig[status];

  return (
    <div className={`rounded-2xl ${config.bg} ${config.border} border p-5`}>
      <div className="flex items-center justify-between mb-3">
        <div className={`w-10 h-10 rounded-xl ${config.iconBg} flex items-center justify-center`}>
          {icon}
        </div>
        {config.statusIcon}
      </div>
      <h3 className="text-sm font-medium text-neutral-900">{title}</h3>
      {detail && (
        <p className={`text-xs mt-1 ${config.text}`}>{detail}</p>
      )}
    </div>
  );
}

interface AIModeBadgeProps {
  provider?: string;
}

function AIModeBadge({ provider }: AIModeBadgeProps) {
  const mode = getProviderMode(provider);

  const modeConfig = {
    sovereign: {
      bg: "bg-purple-50",
      iconBg: "bg-purple-100",
      text: "text-purple-700",
      border: "border-purple-100",
      label: "Sovereign LLM",
      sublabel: provider ? getProviderLabel(provider) : "",
      badge: "On-Prem",
    },
    commercial: {
      bg: "bg-blue-50",
      iconBg: "bg-blue-100",
      text: "text-blue-700",
      border: "border-blue-100",
      label: "Commercial LLM",
      sublabel: provider ? getProviderLabel(provider) : "",
      badge: "Cloud",
    },
    disabled: {
      bg: "bg-neutral-50",
      iconBg: "bg-neutral-100",
      text: "text-neutral-600",
      border: "border-neutral-100",
      label: "AI Assist",
      sublabel: "Disabled",
      badge: "Off",
    },
  };

  const config = modeConfig[mode];

  return (
    <div className={`rounded-2xl ${config.bg} ${config.border} border p-5`}>
      <div className="flex items-center justify-between mb-3">
        <div className={`w-10 h-10 rounded-xl ${config.iconBg} flex items-center justify-center`}>
          <Cpu className="h-5 w-5 text-neutral-600" />
        </div>
        <span
          className={`inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium ${config.bg} ${config.text}`}
        >
          {config.badge}
        </span>
      </div>
      <h3 className="text-sm font-medium text-neutral-900">{config.label}</h3>
      <p className={`text-xs mt-1 ${config.text}`}>{config.sublabel}</p>
    </div>
  );
}

interface StatusCardsProps {
  aiProvider?: string;
}

export function StatusCards({ aiProvider }: StatusCardsProps) {
  const customerRef = typeof window !== "undefined" ? getCustomerRef() : "cust_demo_001";

  const healthQuery = useQuery({
    queryKey: ["health"],
    queryFn: health,
    refetchInterval: 5000,
  });

  const readyQuery = useQuery({
    queryKey: ["ready"],
    queryFn: ready,
    refetchInterval: 5000,
  });

  const truelayerQuery = useQuery({
    queryKey: ["truelayer-status", customerRef],
    queryFn: () => truelayerStatus(customerRef),
    refetchInterval: 10000,
  });

  const getHealthStatus = () => {
    if (healthQuery.isLoading) return { status: "loading" as const, detail: "Checking..." };
    if (healthQuery.isError) return { status: "error" as const, detail: "Unreachable" };
    return { status: "ok" as const, detail: "Healthy" };
  };

  const getReadyStatus = () => {
    if (readyQuery.isLoading) return { status: "loading" as const, detail: "Checking..." };
    if (readyQuery.isError) return { status: "error" as const, detail: "Not ready" };
    const checks = readyQuery.data?.checks || {};
    const allOk = Object.values(checks).every((v) => v === "ok");
    return allOk
      ? { status: "ok" as const, detail: "All systems ready" }
      : { status: "warning" as const, detail: "Some checks failing" };
  };

  const getTrueLayerStatus = () => {
    if (truelayerQuery.isLoading) return { status: "loading" as const, detail: "Checking..." };
    if (truelayerQuery.isError) return { status: "warning" as const, detail: "Check failed" };
    const connected = truelayerQuery.data?.status === "CONNECTED";
    return connected
      ? { status: "ok" as const, detail: "Bank connected" }
      : { status: "warning" as const, detail: "Not connected" };
  };

  const healthStatus = getHealthStatus();
  const readyStatus = getReadyStatus();
  const trueLayerStatus = getTrueLayerStatus();

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <StatusCard
        title="Backend"
        status={healthStatus.status}
        detail={healthStatus.detail}
        icon={<Activity className="h-5 w-5 text-neutral-600" />}
      />
      <StatusCard
        title="Ready"
        status={readyStatus.status}
        detail={readyStatus.detail}
        icon={<CheckCircle2 className="h-5 w-5 text-neutral-600" />}
      />
      <StatusCard
        title="TrueLayer"
        status={trueLayerStatus.status}
        detail={trueLayerStatus.detail}
        icon={<Building2 className="h-5 w-5 text-neutral-600" />}
      />
      <AIModeBadge provider={aiProvider} />
    </div>
  );
}
