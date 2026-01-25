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
      border: "border-teal/30 dark:border-teal/20",
      iconBg: "bg-teal/10",
      iconColor: "text-teal",
      statusIcon: <CheckCircle2 className="h-3.5 w-3.5 text-teal" />,
      text: "text-teal",
    },
    error: {
      border: "border-coral/30 dark:border-coral/20",
      iconBg: "bg-coral/10",
      iconColor: "text-coral",
      statusIcon: <XCircle className="h-3.5 w-3.5 text-coral" />,
      text: "text-coral",
    },
    warning: {
      border: "border-amber/30 dark:border-amber/20",
      iconBg: "bg-amber/10",
      iconColor: "text-amber",
      statusIcon: <AlertCircle className="h-3.5 w-3.5 text-amber" />,
      text: "text-amber",
    },
    loading: {
      border: "border-border",
      iconBg: "bg-surface-alt",
      iconColor: "text-muted",
      statusIcon: <Loader2 className="h-3.5 w-3.5 text-muted animate-spin" />,
      text: "text-muted",
    },
  };

  const config = statusConfig[status];

  return (
    <div className={`card p-4 ${config.border} hover:shadow-md transition-shadow`}>
      <div className="flex items-start justify-between">
        <div className={`w-9 h-9 rounded-lg ${config.iconBg} flex items-center justify-center ${config.iconColor}`}>
          {icon}
        </div>
        {config.statusIcon}
      </div>
      <div className="mt-3">
        <h3 className="text-sm font-medium text-foreground">{title}</h3>
        {detail && (
          <p className={`text-xs mt-0.5 ${config.text}`}>{detail}</p>
        )}
      </div>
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
      border: "border-purple-500/30 dark:border-purple-500/20",
      iconBg: "bg-purple-500/10",
      text: "text-purple-600 dark:text-purple-400",
      label: "Sovereign LLM",
      sublabel: provider ? getProviderLabel(provider) : "",
      badge: "On-Prem",
      badgeClass: "bg-purple-500/10 text-purple-600 dark:text-purple-400",
    },
    commercial: {
      border: "border-blue-500/30 dark:border-blue-500/20",
      iconBg: "bg-blue-500/10",
      text: "text-blue-600 dark:text-blue-400",
      label: "Commercial LLM",
      sublabel: provider ? getProviderLabel(provider) : "",
      badge: "Cloud",
      badgeClass: "bg-blue-500/10 text-blue-600 dark:text-blue-400",
    },
    disabled: {
      border: "border-border",
      iconBg: "bg-surface-alt",
      text: "text-muted",
      label: "AI Assist",
      sublabel: "Disabled",
      badge: "Off",
      badgeClass: "bg-surface-alt text-muted",
    },
  };

  const config = modeConfig[mode];

  return (
    <div className={`card p-4 ${config.border} hover:shadow-md transition-shadow`}>
      <div className="flex items-start justify-between">
        <div className={`w-9 h-9 rounded-lg ${config.iconBg} flex items-center justify-center`}>
          <Cpu className="h-4 w-4 text-muted" />
        </div>
        <span
          className={`inline-flex items-center px-2 py-0.5 rounded text-[10px] font-medium ${config.badgeClass}`}
        >
          {config.badge}
        </span>
      </div>
      <div className="mt-3">
        <h3 className="text-sm font-medium text-foreground">{config.label}</h3>
        <p className={`text-xs mt-0.5 ${config.text}`}>{config.sublabel}</p>
      </div>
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
    <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <StatusCard
        title="Backend"
        status={healthStatus.status}
        detail={healthStatus.detail}
        icon={<Activity className="h-4 w-4" />}
      />
      <StatusCard
        title="Ready"
        status={readyStatus.status}
        detail={readyStatus.detail}
        icon={<CheckCircle2 className="h-4 w-4" />}
      />
      <StatusCard
        title="TrueLayer"
        status={trueLayerStatus.status}
        detail={trueLayerStatus.detail}
        icon={<Building2 className="h-4 w-4" />}
      />
      <AIModeBadge provider={aiProvider} />
    </div>
  );
}
