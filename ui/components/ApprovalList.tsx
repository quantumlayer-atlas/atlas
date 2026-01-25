"use client";

import { useQuery } from "@tanstack/react-query";
import { listApprovals } from "@/lib/api";
import type { PendingRequestSummary } from "@/lib/types";
import {
  getRiskColor,
  formatRelativeTime,
  truncateCorrelationId,
} from "@/lib/utils";
import { Loader2, Inbox, Clock, AlertTriangle } from "lucide-react";

interface ApprovalListProps {
  selectedId: string | null;
  onSelect: (id: string) => void;
}

export function ApprovalList({ selectedId, onSelect }: ApprovalListProps) {
  const { data, isLoading, isError, error } = useQuery({
    queryKey: ["pending-approvals"],
    queryFn: listApprovals,
    refetchInterval: 2000,
  });

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-16">
        <Loader2 className="h-6 w-6 animate-spin text-muted" />
      </div>
    );
  }

  if (isError) {
    return (
      <div className="p-5 bg-coral/10 border border-coral/20 rounded-xl m-4">
        <p className="text-sm text-coral font-medium">Failed to load approvals</p>
        <p className="text-sm text-coral/80 mt-1">
          {error instanceof Error ? error.message : "Unknown error"}
        </p>
      </div>
    );
  }

  const requests = data?.requests || [];

  if (requests.length === 0) {
    return (
      <div className="empty-state">
        <Inbox className="empty-state-icon" />
        <p className="empty-state-title">No pending approvals</p>
        <p className="empty-state-description">
          Initiate a payment to create an approval request
        </p>
      </div>
    );
  }

  return (
    <div className="divide-y divide-border">
      {requests.map((request: PendingRequestSummary) => {
        const isSelected = selectedId === request.correlation_id;
        const isExpiringSoon =
          request.expires_at &&
          new Date(request.expires_at).getTime() - Date.now() < 60000;

        return (
          <button
            key={request.correlation_id}
            onClick={() => onSelect(request.correlation_id)}
            className={`w-full text-left p-5 hover:bg-surface-alt transition-colors ${
              isSelected ? "bg-surface-alt border-l-2 border-l-navy" : ""
            }`}
          >
            <div className="flex items-start justify-between gap-4">
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-2 mb-1.5">
                  <span className="font-medium text-sm text-foreground">
                    {request.input_type}
                  </span>
                  <span
                    className={`badge border text-xs ${getRiskColor(
                      request.risk_level
                    )}`}
                  >
                    {request.risk_level}
                  </span>
                </div>
                <p className="text-xs text-muted font-mono truncate">
                  {truncateCorrelationId(request.correlation_id)}
                </p>
                <div className="flex items-center gap-3 mt-2 text-xs text-muted/70">
                  <span>Agent: {request.agent_id}</span>
                  <span>•</span>
                  <span>Customer: {request.customer_ref}</span>
                </div>
              </div>
              <div className="text-right flex-shrink-0">
                <div className="flex items-center gap-1.5 text-xs text-muted">
                  <Clock className="h-3 w-3" />
                  {formatRelativeTime(request.created_at)}
                </div>
                {isExpiringSoon && (
                  <div className="flex items-center gap-1.5 text-xs text-amber mt-1.5">
                    <AlertTriangle className="h-3 w-3" />
                    Expiring soon
                  </div>
                )}
              </div>
            </div>
            {request.params && (
              <div className="mt-3 text-xs text-muted">
                {request.params.amount_gbp && (
                  <span className="font-medium text-foreground">
                    {request.params.currency || "GBP"} {request.params.amount_gbp}
                  </span>
                )}
                {request.params.to_account_hint && (
                  <span className="ml-2">to {request.params.to_account_hint}</span>
                )}
                {request.params.days && (
                  <span>Last {request.params.days} days</span>
                )}
              </div>
            )}
          </button>
        );
      })}
    </div>
  );
}
