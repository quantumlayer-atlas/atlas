"use client";

import { useState, useEffect, useCallback } from "react";
import { useQuery } from "@tanstack/react-query";
import { StatusCards } from "@/components/StatusCards";
import { DemoChecklist } from "@/components/DemoChecklist";
import { AgentActions } from "@/components/AgentActions";
import { listApprovals } from "@/lib/api";
import { ArrowRight, AlertCircle } from "lucide-react";
import Link from "next/link";
import type { AgentResponse } from "@/lib/types";

export default function DemoDashboardPage() {
  const [lastResponse, setLastResponse] = useState<AgentResponse | null>(null);
  const [aiProvider, setAiProvider] = useState<string | undefined>(undefined);
  const [aiEnabled, setAiEnabled] = useState<boolean>(false);

  const { data: approvalsData } = useQuery({
    queryKey: ["pending-approvals"],
    queryFn: listApprovals,
    refetchInterval: 5000,
  });

  useEffect(() => {
    const stored = localStorage.getItem("atlas_ai_provider");
    if (stored) {
      setAiProvider(stored);
    }
  }, []);

  const handleResponse = (response: AgentResponse) => {
    setLastResponse(response);
  };

  const handleAIModeChange = useCallback((enabled: boolean, provider?: string) => {
    setAiEnabled(enabled);
    if (provider) {
      setAiProvider(enabled ? provider : undefined);
      localStorage.setItem("atlas_ai_provider", enabled ? provider : "");
    }
  }, []);

  const pendingCount = approvalsData?.total || 0;

  return (
    <div className="space-y-4 sm:space-y-6">
      {/* Page Header */}
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-3">
        <div>
          <h1 className="text-lg sm:text-xl font-semibold text-foreground">Overview</h1>
          <p className="text-xs sm:text-sm text-muted mt-0.5">
            Monitor system status and execute agent actions
          </p>
        </div>

        {/* Pending Approvals Alert - Inline */}
        {pendingCount > 0 && (
          <Link
            href="/demo/approvals"
            className="flex items-center gap-2 sm:gap-3 px-3 sm:px-4 py-2 rounded-lg bg-amber/10 border border-amber/20 hover:bg-amber/15 transition-colors group self-start sm:self-auto"
          >
            <div className="flex items-center gap-2">
              <AlertCircle className="h-4 w-4 text-amber" />
              <span className="text-xs sm:text-sm font-medium text-amber">
                {pendingCount} pending
              </span>
            </div>
            <ArrowRight className="h-4 w-4 text-amber group-hover:translate-x-0.5 transition-transform" />
          </Link>
        )}
      </div>

      {/* Status Cards */}
      <StatusCards aiProvider={aiProvider} onAIModeChange={handleAIModeChange} />

      {/* Main Content Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4 sm:gap-6">
        {/* Agent Actions - takes 2 columns on large screens */}
        <div className="lg:col-span-2 order-1">
          <AgentActions onResponse={handleResponse} />
        </div>

        {/* Demo Checklist - takes 1 column, shows after actions on mobile */}
        <div className="order-2">
          <DemoChecklist lastResponse={lastResponse} aiProvider={aiProvider} />
        </div>
      </div>
    </div>
  );
}
