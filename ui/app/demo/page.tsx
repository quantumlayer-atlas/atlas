"use client";

import { useState, useEffect } from "react";
import { useQuery } from "@tanstack/react-query";
import { StatusCards } from "@/components/StatusCards";
import { DemoChecklist } from "@/components/DemoChecklist";
import { AgentActions } from "@/components/AgentActions";
import { listApprovals } from "@/lib/api";
import { ArrowRight } from "lucide-react";
import Link from "next/link";
import type { AgentResponse } from "@/lib/types";

export default function DemoDashboardPage() {
  const [lastResponse, setLastResponse] = useState<AgentResponse | null>(null);
  const [aiProvider, setAiProvider] = useState<string | undefined>(undefined);

  // Query for pending approvals
  const { data: approvalsData } = useQuery({
    queryKey: ["pending-approvals"],
    queryFn: listApprovals,
    refetchInterval: 5000,
  });

  // Try to detect AI provider from localStorage
  useEffect(() => {
    const stored = localStorage.getItem("atlas_ai_provider");
    if (stored) {
      setAiProvider(stored);
    }
  }, []);

  const handleResponse = (response: AgentResponse) => {
    setLastResponse(response);
  };

  const pendingCount = approvalsData?.total || 0;

  return (
    <div className="space-y-8 max-w-6xl">
      {/* Page Header */}
      <div>
        <h1 className="text-2xl font-semibold text-neutral-900">Overview</h1>
        <p className="text-neutral-500 mt-1">
          Monitor system status and execute agent actions
        </p>
      </div>

      {/* Status Cards */}
      <StatusCards aiProvider={aiProvider} />

      {/* Pending Approvals Alert */}
      {pendingCount > 0 && (
        <div className="bg-white border border-neutral-200 rounded-2xl p-5 flex items-center justify-between">
          <div className="flex items-center gap-4">
            <span className="flex h-10 w-10 items-center justify-center rounded-full bg-neutral-900 text-white text-sm font-medium">
              {pendingCount}
            </span>
            <div>
              <p className="font-medium text-neutral-900">
                Pending Approval{pendingCount > 1 ? "s" : ""}
              </p>
              <p className="text-sm text-neutral-500">
                Human review required for HIGH risk actions
              </p>
            </div>
          </div>
          <Link
            href="/demo/approvals"
            className="btn-primary group"
          >
            Review Now
            <ArrowRight className="ml-2 h-4 w-4 group-hover:translate-x-1 transition-transform" />
          </Link>
        </div>
      )}

      {/* Main Content Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Agent Actions - takes 2 columns */}
        <div className="lg:col-span-2">
          <AgentActions onResponse={handleResponse} />
        </div>

        {/* Demo Checklist - takes 1 column */}
        <div>
          <DemoChecklist lastResponse={lastResponse} aiProvider={aiProvider} />
        </div>
      </div>
    </div>
  );
}
