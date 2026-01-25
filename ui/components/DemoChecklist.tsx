"use client";

import { useQuery } from "@tanstack/react-query";
import { health, truelayerStatus } from "@/lib/api";
import { getCustomerRef } from "@/lib/storage";
import type { AgentResponse } from "@/lib/types";
import { CheckCircle2, Circle, Loader2 } from "lucide-react";

interface ChecklistItemProps {
  label: string;
  status: "done" | "pending" | "loading";
  detail?: string;
}

function ChecklistItem({ label, status, detail }: ChecklistItemProps) {
  return (
    <div className="flex items-center gap-3 py-3">
      {status === "done" && (
        <CheckCircle2 className="h-5 w-5 text-green-600 flex-shrink-0" />
      )}
      {status === "pending" && (
        <Circle className="h-5 w-5 text-neutral-300 flex-shrink-0" />
      )}
      {status === "loading" && (
        <Loader2 className="h-5 w-5 text-neutral-400 animate-spin flex-shrink-0" />
      )}
      <div className="flex-1 min-w-0">
        <p
          className={`text-sm font-medium ${
            status === "done" ? "text-neutral-900" : "text-neutral-500"
          }`}
        >
          {label}
        </p>
        {detail && (
          <p className="text-xs text-neutral-400 truncate mt-0.5">{detail}</p>
        )}
      </div>
    </div>
  );
}

interface DemoChecklistProps {
  lastResponse: AgentResponse | null;
  aiProvider?: string;
}

export function DemoChecklist({ lastResponse, aiProvider }: DemoChecklistProps) {
  const customerRef = typeof window !== "undefined" ? getCustomerRef() : "cust_demo_001";

  const healthQuery = useQuery({
    queryKey: ["health"],
    queryFn: health,
    refetchInterval: 5000,
  });

  const truelayerQuery = useQuery({
    queryKey: ["truelayer-status", customerRef],
    queryFn: () => truelayerStatus(customerRef),
    refetchInterval: 10000,
  });

  const backendOk = healthQuery.data?.status === "ok";
  const truelayerConnected = truelayerQuery.data?.status === "CONNECTED";
  const lastRunSucceeded =
    lastResponse?.status === "COMPLETED" ||
    lastResponse?.status === "PENDING_HUMAN_APPROVAL";

  return (
    <div className="card">
      <div className="card-header pb-4">
        <h3 className="card-title">Demo Checklist</h3>
        <p className="card-description">Verify all systems before demo</p>
      </div>
      <div className="card-content">
        <div className="divide-y divide-neutral-100">
          <ChecklistItem
            label="Backend OK"
            status={
              healthQuery.isLoading
                ? "loading"
                : backendOk
                ? "done"
                : "pending"
            }
            detail={backendOk ? "Server healthy" : "Check backend"}
          />
          <ChecklistItem
            label="TrueLayer Connected"
            status={
              truelayerQuery.isLoading
                ? "loading"
                : truelayerConnected
                ? "done"
                : "pending"
            }
            detail={
              truelayerConnected
                ? "Bank account linked"
                : "Connect sandbox account"
            }
          />
          <ChecklistItem
            label="LLM Assist Active"
            status={aiProvider ? "done" : "pending"}
            detail={
              aiProvider
                ? `Provider: ${aiProvider}`
                : "Optional—can demo without"
            }
          />
          <ChecklistItem
            label="Last Run Succeeded"
            status={
              lastResponse
                ? lastRunSucceeded
                  ? "done"
                  : "pending"
                : "pending"
            }
            detail={
              lastResponse
                ? `Status: ${lastResponse.status}`
                : "Run an action to verify"
            }
          />
        </div>
      </div>
    </div>
  );
}
