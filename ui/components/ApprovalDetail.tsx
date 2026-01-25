"use client";

import { useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { getApproval, decideApproval } from "@/lib/api";
import { getHumanId, setHumanId } from "@/lib/storage";
import type { HumanApprovalDetails } from "@/lib/types";
import {
  getRiskColor,
  formatTimestamp,
  getProviderLabel,
  truncateCorrelationId,
} from "@/lib/utils";
import {
  Loader2,
  CheckCircle2,
  XCircle,
  Clock,
  AlertTriangle,
  Cpu,
  Copy,
  ChevronDown,
  ChevronUp,
} from "lucide-react";
import Link from "next/link";

interface ApprovalDetailProps {
  correlationId: string;
  onDecisionMade?: () => void;
}

export function ApprovalDetail({
  correlationId,
  onDecisionMade,
}: ApprovalDetailProps) {
  const queryClient = useQueryClient();
  const [humanId, setHumanIdState] = useState(() =>
    typeof window !== "undefined" ? getHumanId() : "rm_demo_01"
  );
  const [reason, setReason] = useState("");
  const [copied, setCopied] = useState(false);
  const [showRawResult, setShowRawResult] = useState(false);

  const handleHumanIdChange = (value: string) => {
    setHumanIdState(value);
    setHumanId(value);
  };

  const { data: details, isLoading, isError, error } = useQuery({
    queryKey: ["approval-detail", correlationId],
    queryFn: () => getApproval(correlationId),
    refetchInterval: 2000,
  });

  const mutation = useMutation({
    mutationFn: (decision: "APPROVE" | "REJECT") =>
      decideApproval(correlationId, {
        decision,
        human_id: humanId,
        reason: reason || undefined,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["pending-approvals"] });
      queryClient.invalidateQueries({
        queryKey: ["approval-detail", correlationId],
      });
      onDecisionMade?.();
    },
  });

  const copyCorrelationId = async () => {
    await navigator.clipboard.writeText(correlationId);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-16">
        <Loader2 className="h-6 w-6 animate-spin text-neutral-400" />
      </div>
    );
  }

  if (isError) {
    return (
      <div className="p-5 bg-red-50 border border-red-200 rounded-xl">
        <p className="text-sm text-red-700 font-medium">
          Failed to load details
        </p>
        <p className="text-sm text-red-600 mt-1">
          {error instanceof Error ? error.message : "Unknown error"}
        </p>
      </div>
    );
  }

  if (!details) return null;

  const isPending = details.status === "PENDING_APPROVAL";
  const isDecided = !!details.human_decision;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <div className="flex items-center gap-3 mb-3">
          <h3 className="text-xl font-semibold text-neutral-900">{details.action}</h3>
          <span
            className={`badge border ${getRiskColor(details.risk_level)}`}
          >
            {details.risk_level} Risk
          </span>
        </div>
        <div className="flex items-center gap-2 text-sm text-neutral-500">
          <code className="font-mono bg-neutral-100 text-neutral-700 px-3 py-1 rounded-lg text-xs">
            {truncateCorrelationId(correlationId)}
          </code>
          <button
            onClick={copyCorrelationId}
            className="p-1.5 hover:bg-neutral-100 rounded-lg transition-colors"
          >
            <Copy className="h-4 w-4 text-neutral-400" />
          </button>
          {copied && <span className="text-xs text-green-600">Copied!</span>}
        </div>
      </div>

      {/* Request Details */}
      <div className="bg-neutral-50 rounded-xl p-5 space-y-4">
        <div className="grid grid-cols-2 gap-5 text-sm">
          <div>
            <p className="text-neutral-500 mb-1">Agent</p>
            <p className="font-medium text-neutral-900">{details.agent_id}</p>
          </div>
          <div>
            <p className="text-neutral-500 mb-1">Customer</p>
            <p className="font-medium text-neutral-900">{details.customer_ref}</p>
          </div>
          <div>
            <p className="text-neutral-500 mb-1">Created</p>
            <p className="font-medium text-neutral-900">{formatTimestamp(details.created_at)}</p>
          </div>
          <div>
            <p className="text-neutral-500 mb-1">Expires</p>
            <p className="font-medium text-neutral-900 flex items-center gap-1.5">
              <Clock className="h-3.5 w-3.5" />
              {details.expires_at
                ? formatTimestamp(details.expires_at)
                : "Never"}
            </p>
          </div>
        </div>
        {details.params && (
          <div className="border-t border-neutral-200 pt-4">
            <p className="text-sm text-neutral-500 mb-2">Parameters</p>
            <div className="text-sm font-medium text-neutral-900 space-y-1">
              {details.params.amount_gbp && (
                <p>
                  Amount: {details.params.currency || "GBP"}{" "}
                  {details.params.amount_gbp}
                </p>
              )}
              {details.params.to_account_hint && (
                <p>Payee: {details.params.to_account_hint}</p>
              )}
              {details.params.days && <p>Period: {details.params.days} days</p>}
            </div>
          </div>
        )}
      </div>

      {/* Risk Factors */}
      {details.risk_factors && details.risk_factors.length > 0 && (
        <div>
          <h4 className="text-sm font-medium text-neutral-700 mb-3 flex items-center gap-2">
            <AlertTriangle className="h-4 w-4 text-amber-500" />
            Risk Factors
          </h4>
          <ul className="space-y-2">
            {details.risk_factors.map((factor, i) => (
              <li
                key={i}
                className="text-sm text-neutral-600 flex items-start gap-2"
              >
                <span className="text-amber-500 mt-1">•</span>
                {factor}
              </li>
            ))}
          </ul>
        </div>
      )}

      {/* AI Brief (Advisory Only) */}
      {details.ai_brief && (
        <div className="border border-purple-200 bg-purple-50 rounded-xl p-5">
          <div className="flex items-center justify-between mb-4">
            <h4 className="text-sm font-medium text-purple-900 flex items-center gap-2">
              <Cpu className="h-4 w-4" />
              AI Brief (Advisory Only)
            </h4>
            {details.ai_brief_meta && (
              <div className="text-xs text-purple-600">
                {getProviderLabel(details.ai_brief_meta.provider)} •{" "}
                {details.ai_brief_meta.model} •{" "}
                {details.ai_brief_meta.latency_ms}ms
              </div>
            )}
          </div>
          <p className="text-sm text-purple-800 whitespace-pre-wrap leading-relaxed">
            {details.ai_brief}
          </p>
          <p className="text-xs text-purple-500 mt-4 italic">
            This brief is for informational purposes only and does not affect
            the policy decision.
          </p>
        </div>
      )}

      {/* Decision Form */}
      {isPending && !isDecided && (
        <div className="border-t border-neutral-100 pt-6">
          <h4 className="text-sm font-medium text-neutral-700 mb-4">
            Make Decision
          </h4>
          <div className="space-y-4">
            <div>
              <label className="label mb-2 block">Operator ID</label>
              <input
                type="text"
                value={humanId}
                onChange={(e) => handleHumanIdChange(e.target.value)}
                className="input"
                placeholder="rm_demo_01"
              />
            </div>
            <div>
              <label className="label mb-2 block">
                Reason (optional)
              </label>
              <textarea
                value={reason}
                onChange={(e) => setReason(e.target.value)}
                className="input min-h-[80px] resize-none"
                placeholder="Enter reason for decision..."
              />
            </div>
            <div className="flex gap-3">
              <button
                onClick={() => mutation.mutate("APPROVE")}
                disabled={mutation.isPending || !humanId}
                className="flex-1 h-12 rounded-full bg-green-600 text-white font-medium hover:bg-green-700 transition-colors flex items-center justify-center gap-2 disabled:opacity-50"
              >
                {mutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <CheckCircle2 className="h-4 w-4" />
                )}
                Approve
              </button>
              <button
                onClick={() => mutation.mutate("REJECT")}
                disabled={mutation.isPending || !humanId}
                className="flex-1 h-12 rounded-full bg-red-600 text-white font-medium hover:bg-red-700 transition-colors flex items-center justify-center gap-2 disabled:opacity-50"
              >
                {mutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <XCircle className="h-4 w-4" />
                )}
                Reject
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Decision Result */}
      {details.human_decision && (
        <div
          className={`rounded-xl p-5 ${
            details.human_decision.decision === "APPROVE"
              ? "bg-green-50 border border-green-200"
              : "bg-red-50 border border-red-200"
          }`}
        >
          <div className="flex items-center gap-2 mb-2">
            {details.human_decision.decision === "APPROVE" ? (
              <CheckCircle2 className="h-5 w-5 text-green-600" />
            ) : (
              <XCircle className="h-5 w-5 text-red-600" />
            )}
            <span
              className={`font-medium ${
                details.human_decision.decision === "APPROVE"
                  ? "text-green-700"
                  : "text-red-700"
              }`}
            >
              {details.human_decision.decision === "APPROVE"
                ? "Approved"
                : "Rejected"}
            </span>
          </div>
          <p className="text-sm text-neutral-600">
            By {details.human_decision.human_id} at{" "}
            {formatTimestamp(details.human_decision.timestamp)}
          </p>
          {details.human_decision.reason && (
            <p className="text-sm text-neutral-500 mt-2">
              Reason: {details.human_decision.reason}
            </p>
          )}
        </div>
      )}

      {/* Result */}
      {details.result && (
        <div className="border-t border-neutral-100 pt-5">
          <button
            onClick={() => setShowRawResult(!showRawResult)}
            className="text-sm font-medium text-neutral-700 mb-3 flex items-center gap-2 hover:text-neutral-900 transition-colors"
          >
            Result
            {showRawResult ? (
              <ChevronUp className="h-4 w-4" />
            ) : (
              <ChevronDown className="h-4 w-4" />
            )}
          </button>
          {showRawResult && (
            <pre className="json-viewer max-h-48">
              {JSON.stringify(details.result.data, null, 2)}
            </pre>
          )}
        </div>
      )}

      {/* View Audit Link */}
      <div className="border-t border-neutral-100 pt-5">
        <Link
          href={`/demo/audit?correlation_id=${correlationId}`}
          className="text-sm text-neutral-600 hover:text-neutral-900 transition-colors"
        >
          View full audit trail →
        </Link>
      </div>

      {/* Mutation Error */}
      {mutation.isError && (
        <div className="bg-red-50 border border-red-200 rounded-xl p-4">
          <p className="text-sm text-red-700 font-medium">Decision failed</p>
          <p className="text-sm text-red-600 mt-1">
            {mutation.error instanceof Error
              ? mutation.error.message
              : "Unknown error"}
          </p>
        </div>
      )}
    </div>
  );
}
