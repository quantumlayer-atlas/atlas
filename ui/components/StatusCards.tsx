"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { health, ready, truelayerStatus, getAIMode, setAIMode } from "@/lib/api";
import { getCustomerRef } from "@/lib/storage";
import { getProviderMode, getProviderLabel, getProviderCategory, formatModelName } from "@/lib/utils";
import {
  Activity,
  CheckCircle2,
  XCircle,
  AlertCircle,
  Loader2,
  Building2,
  Cpu,
} from "lucide-react";
import { useState, useEffect } from "react";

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
    <div className={`card p-3 sm:p-4 ${config.border} hover:shadow-md transition-shadow`}>
      <div className="flex items-start justify-between">
        <div className={`w-8 sm:w-9 h-8 sm:h-9 rounded-lg ${config.iconBg} flex items-center justify-center ${config.iconColor}`}>
          {icon}
        </div>
        {config.statusIcon}
      </div>
      <div className="mt-2 sm:mt-3">
        <h3 className="text-xs sm:text-sm font-medium text-foreground">{title}</h3>
        {detail && (
          <p className={`text-[10px] sm:text-xs mt-0.5 ${config.text} truncate`}>{detail}</p>
        )}
      </div>
    </div>
  );
}

interface AIToggleCardProps {
  onAIModeChange?: (enabled: boolean, provider?: string) => void;
}

function AIToggleCard({ onAIModeChange }: AIToggleCardProps) {
  const queryClient = useQueryClient();
  const [isToggling, setIsToggling] = useState(false);

  const aiModeQuery = useQuery({
    queryKey: ["ai-mode"],
    queryFn: getAIMode,
    refetchInterval: 10000,
  });

  const aiModeMutation = useMutation({
    mutationFn: setAIMode,
    onMutate: async (enabled) => {
      setIsToggling(true);
      // Cancel outgoing refetches
      await queryClient.cancelQueries({ queryKey: ["ai-mode"] });
      // Snapshot the previous value
      const previousMode = queryClient.getQueryData(["ai-mode"]);
      // Optimistically update
      queryClient.setQueryData(["ai-mode"], (old: any) => ({
        ...old,
        enabled,
        mode_label: enabled ? old?.mode_label || "Enabled" : "Disabled",
      }));
      return { previousMode };
    },
    onError: (err, enabled, context) => {
      // Rollback on error
      queryClient.setQueryData(["ai-mode"], context?.previousMode);
      setIsToggling(false);
    },
    onSuccess: (data) => {
      queryClient.setQueryData(["ai-mode"], data);
      onAIModeChange?.(data.enabled, data.provider);
      setIsToggling(false);
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ["ai-mode"] });
    },
  });

  // Notify parent of initial state
  useEffect(() => {
    if (aiModeQuery.data) {
      onAIModeChange?.(aiModeQuery.data.enabled, aiModeQuery.data.provider);
    }
  }, [aiModeQuery.data, onAIModeChange]);

  const enabled = aiModeQuery.data?.enabled ?? false;
  const provider = aiModeQuery.data?.provider ?? "";
  const model = aiModeQuery.data?.model ?? "";
  const modeLabel = aiModeQuery.data?.mode_label ?? "Disabled";
  const instanceId = aiModeQuery.data?.instance_id ?? "";
  const isLoading = aiModeQuery.isLoading;

  const mode = enabled ? getProviderMode(provider) : "disabled";

  const category = getProviderCategory(provider);
  const shortModel = formatModelName(model);

  const modeConfig = {
    sovereign: {
      border: "border-purple-500/30 dark:border-purple-500/20",
      iconBg: "bg-purple-500/10",
      iconColor: "text-purple-500",
      text: "text-purple-600 dark:text-purple-400",
      label: "AI Assist (Global)",
      sublabel: `${category} · ${shortModel}`,
      badge: "ON",
      badgeClass: "bg-purple-500/10 text-purple-600 dark:text-purple-400 border border-purple-500/20",
    },
    commercial: {
      border: "border-blue-500/30 dark:border-blue-500/20",
      iconBg: "bg-blue-500/10",
      iconColor: "text-blue-500",
      text: "text-blue-600 dark:text-blue-400",
      label: "AI Assist (Global)",
      sublabel: `${category} · ${shortModel}`,
      badge: "ON",
      badgeClass: "bg-blue-500/10 text-blue-600 dark:text-blue-400 border border-blue-500/20",
    },
    disabled: {
      border: "border-border",
      iconBg: "bg-surface-alt",
      iconColor: "text-muted",
      text: "text-muted",
      label: "AI Assist (Global)",
      sublabel: "Deterministic only",
      badge: "OFF",
      badgeClass: "bg-surface-alt text-muted border border-border",
    },
  };

  const config = modeConfig[mode];

  const handleToggle = () => {
    if (!isToggling && !isLoading) {
      aiModeMutation.mutate(!enabled);
    }
  };

  return (
    <div className={`card p-3 sm:p-4 ${config.border} hover:shadow-md transition-shadow`}>
      <div className="flex items-start justify-between gap-2">
        <div className={`w-8 sm:w-9 h-8 sm:h-9 rounded-lg ${config.iconBg} flex items-center justify-center flex-shrink-0`}>
          <Cpu className={`h-3.5 sm:h-4 w-3.5 sm:w-4 ${config.iconColor}`} />
        </div>
        <div className="flex items-center gap-1.5 sm:gap-2">
          <span
            className={`inline-flex items-center px-1.5 sm:px-2 py-0.5 rounded text-[9px] sm:text-[10px] font-semibold ${config.badgeClass}`}
          >
            {config.badge}
          </span>
          {/* Toggle Switch */}
          <button
            onClick={handleToggle}
            disabled={isLoading || isToggling}
            className={`relative inline-flex h-5 sm:h-6 w-9 sm:w-11 items-center rounded-full transition-colors focus:outline-none focus:ring-2 focus:ring-teal/50 focus:ring-offset-1 ${
              enabled ? "bg-teal" : "bg-muted/30 border-2 border-muted/40"
            } ${(isLoading || isToggling) ? "opacity-50 cursor-not-allowed" : "cursor-pointer hover:opacity-90"}`}
            role="switch"
            aria-checked={enabled}
            aria-label="Toggle AI Assist"
          >
            <span
              className={`inline-block h-3 sm:h-4 w-3 sm:w-4 transform rounded-full shadow-md transition-transform ${
                enabled ? "translate-x-[18px] sm:translate-x-[22px] bg-white" : "translate-x-[3px] bg-muted"
              }`}
            />
          </button>
        </div>
      </div>
      <div className="mt-2 sm:mt-3">
        <h3 className="text-xs sm:text-sm font-medium text-foreground">AI Assist</h3>
        <p className={`text-[10px] sm:text-xs mt-0.5 ${config.text} truncate`}>
          {isLoading ? "Loading..." : config.sublabel}
        </p>
        {instanceId && (
          <p className="text-[9px] sm:text-[10px] text-muted/50 mt-1 font-mono truncate" title={`Instance: ${instanceId}`}>
            {instanceId}
          </p>
        )}
      </div>
    </div>
  );
}

interface StatusCardsProps {
  aiProvider?: string;
  onAIModeChange?: (enabled: boolean, provider?: string) => void;
}

export function StatusCards({ onAIModeChange }: StatusCardsProps) {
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
    <div className="grid grid-cols-2 md:grid-cols-4 gap-2 sm:gap-4">
      <StatusCard
        title="Backend"
        status={healthStatus.status}
        detail={healthStatus.detail}
        icon={<Activity className="h-3.5 sm:h-4 w-3.5 sm:w-4" />}
      />
      <StatusCard
        title="Ready"
        status={readyStatus.status}
        detail={readyStatus.detail}
        icon={<CheckCircle2 className="h-3.5 sm:h-4 w-3.5 sm:w-4" />}
      />
      <StatusCard
        title="TrueLayer"
        status={trueLayerStatus.status}
        detail={trueLayerStatus.detail}
        icon={<Building2 className="h-3.5 sm:h-4 w-3.5 sm:w-4" />}
      />
      <AIToggleCard onAIModeChange={onAIModeChange} />
    </div>
  );
}
