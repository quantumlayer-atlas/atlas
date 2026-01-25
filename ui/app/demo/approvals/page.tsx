"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ApprovalList } from "@/components/ApprovalList";
import { ApprovalDetail } from "@/components/ApprovalDetail";
import { listApprovals } from "@/lib/api";
import { UserCheck, RefreshCw } from "lucide-react";

export default function ApprovalsPage() {
  const [selectedId, setSelectedId] = useState<string | null>(null);

  const { data, refetch, isRefetching } = useQuery({
    queryKey: ["pending-approvals"],
    queryFn: listApprovals,
    refetchInterval: 2000,
  });

  const handleDecisionMade = () => {
    // Clear selection after decision
    setSelectedId(null);
  };

  const pendingCount = data?.total || 0;

  return (
    <div className="space-y-6 max-w-6xl">
      {/* Page Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-neutral-900">
            Human Approvals
          </h1>
          <p className="text-neutral-500 mt-1">
            Review and approve HIGH risk actions requiring human-in-the-loop
          </p>
        </div>
        <div className="flex items-center gap-3">
          <span className="text-xs text-neutral-400">
            Auto-refresh: 2s
          </span>
          <button
            onClick={() => refetch()}
            disabled={isRefetching}
            className="btn-outline btn-sm"
          >
            <RefreshCw
              className={`h-4 w-4 ${isRefetching ? "animate-spin" : ""}`}
            />
          </button>
        </div>
      </div>

      {/* Info Banner */}
      <div className="bg-white border border-neutral-200 rounded-2xl p-5">
        <div className="flex items-start gap-4">
          <div className="w-10 h-10 rounded-xl bg-amber-100 flex items-center justify-center flex-shrink-0">
            <UserCheck className="h-5 w-5 text-amber-700" />
          </div>
          <div>
            <p className="font-medium text-neutral-900">
              Human-in-the-Loop (HITL) Workflow
            </p>
            <p className="text-sm text-neutral-500 mt-1">
              HIGH risk actions like payment initiations require explicit human
              approval. Policy decisions are deterministic—AI is only used to
              generate advisory briefs.
            </p>
          </div>
        </div>
      </div>

      {/* Main Content */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Approval List */}
        <div className="card">
          <div className="card-header border-b border-neutral-100">
            <div className="flex items-center justify-between">
              <h2 className="card-title">Pending Requests</h2>
              <span className="badge-primary">{pendingCount}</span>
            </div>
          </div>
          <div className="max-h-[600px] overflow-y-auto">
            <ApprovalList selectedId={selectedId} onSelect={setSelectedId} />
          </div>
        </div>

        {/* Approval Detail */}
        <div className="card">
          <div className="card-header border-b border-neutral-100">
            <h2 className="card-title">Request Details</h2>
          </div>
          <div className="card-content overflow-y-auto max-h-[600px]">
            {selectedId ? (
              <ApprovalDetail
                correlationId={selectedId}
                onDecisionMade={handleDecisionMade}
              />
            ) : (
              <div className="empty-state">
                <UserCheck className="empty-state-icon" />
                <p className="empty-state-title">
                  Select a request to view details
                </p>
                <p className="empty-state-description">
                  Click on a pending request from the list
                </p>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
