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
    <div className="space-y-4 sm:space-y-6 max-w-6xl">
      {/* Page Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h1 className="text-xl sm:text-2xl font-semibold text-foreground font-display">
            Human Approvals
          </h1>
          <p className="text-sm text-muted mt-1 hidden sm:block">
            Review and approve HIGH risk actions requiring human-in-the-loop
          </p>
        </div>
        <div className="flex items-center gap-3">
          <span className="text-xs text-muted/70 hidden sm:inline">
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

      {/* Info Banner - hidden on mobile for space */}
      <div className="card p-4 sm:p-5 hidden sm:block">
        <div className="flex items-start gap-4">
          <div className="w-10 h-10 rounded-xl bg-amber/20 flex items-center justify-center flex-shrink-0">
            <UserCheck className="h-5 w-5 text-amber" />
          </div>
          <div>
            <p className="font-medium text-foreground">
              Human-in-the-Loop (HITL) Workflow
            </p>
            <p className="text-sm text-muted mt-1">
              HIGH risk actions like payment initiations require explicit human
              approval. Policy decisions are deterministic—AI is only used to
              generate advisory briefs.
            </p>
          </div>
        </div>
      </div>

      {/* Main Content */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4 sm:gap-6">
        {/* Approval List */}
        <div className="card">
          <div className="card-header border-b border-border p-3 sm:p-5 sm:pb-4">
            <div className="flex items-center justify-between">
              <h2 className="card-title text-sm sm:text-base">Pending Requests</h2>
              <span className="badge-amber text-xs">{pendingCount}</span>
            </div>
          </div>
          <div className="max-h-[300px] sm:max-h-[600px] overflow-y-auto">
            <ApprovalList selectedId={selectedId} onSelect={setSelectedId} />
          </div>
        </div>

        {/* Approval Detail */}
        <div className="card">
          <div className="card-header border-b border-border p-3 sm:p-5 sm:pb-4">
            <h2 className="card-title text-sm sm:text-base">Request Details</h2>
          </div>
          <div className="card-content p-3 sm:p-5 sm:pt-0 overflow-y-auto max-h-[400px] sm:max-h-[600px]">
            {selectedId ? (
              <ApprovalDetail
                correlationId={selectedId}
                onDecisionMade={handleDecisionMade}
              />
            ) : (
              <div className="empty-state py-8 sm:py-16">
                <UserCheck className="empty-state-icon h-8 sm:h-12 w-8 sm:w-12" />
                <p className="empty-state-title text-sm sm:text-base">
                  Select a request to view details
                </p>
                <p className="empty-state-description text-xs sm:text-sm">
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
