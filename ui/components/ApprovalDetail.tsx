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
  getProviderCategory,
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
        <Loader2 className="h-6 w-6 animate-spin text-muted" />
      </div>
    );
  }

  if (isError) {
    return (
      <div className="p-5 bg-coral/10 border border-coral/20 rounded-xl">
        <p className="text-sm text-coral font-medium">
          Failed to load details
        </p>
        <p className="text-sm text-coral/80 mt-1">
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
          <h3 className="text-xl font-semibold text-foreground font-display">{details.action}</h3>
          <span
            className={`badge border ${getRiskColor(details.risk_level)}`}
          >
            {details.risk_level} Risk
          </span>
        </div>
        <div className="flex items-center gap-2 text-sm text-muted">
          <code className="font-mono bg-surface-alt text-foreground px-3 py-1 rounded-lg text-xs">
            {truncateCorrelationId(correlationId)}
          </code>
          <button
            onClick={copyCorrelationId}
            className="p-1.5 hover:bg-surface-alt rounded-lg transition-colors"
          >
            <Copy className="h-4 w-4 text-muted" />
          </button>
          {copied && <span className="text-xs text-teal">Copied!</span>}
        </div>
      </div>

      {/* Request Details */}
      <div className="bg-surface-alt rounded-xl p-5 space-y-4">
        <div className="grid grid-cols-2 gap-5 text-sm">
          <div>
            <p className="text-muted mb-1">Agent</p>
            <p className="font-medium text-foreground">{details.agent_id}</p>
          </div>
          <div>
            <p className="text-muted mb-1">Customer</p>
            <p className="font-medium text-foreground">{details.customer_ref}</p>
          </div>
          <div>
            <p className="text-muted mb-1">Created</p>
            <p className="font-medium text-foreground">{formatTimestamp(details.created_at)}</p>
          </div>
          <div>
            <p className="text-muted mb-1">Expires</p>
            <p className="font-medium text-foreground flex items-center gap-1.5">
              <Clock className="h-3.5 w-3.5" />
              {details.expires_at
                ? formatTimestamp(details.expires_at)
                : "Never"}
            </p>
          </div>
        </div>
        {details.params && (
          <div className="border-t border-border pt-4">
            <p className="text-sm text-muted mb-2">Parameters</p>
            <div className="text-sm font-medium text-foreground space-y-1">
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
          <h4 className="text-sm font-medium text-foreground mb-3 flex items-center gap-2">
            <AlertTriangle className="h-4 w-4 text-amber" />
            Risk Factors
          </h4>
          <ul className="space-y-2">
            {details.risk_factors.map((factor, i) => (
              <li
                key={i}
                className="text-sm text-muted flex items-start gap-2"
              >
                <span className="text-amber mt-1">•</span>
                {factor}
              </li>
            ))}
          </ul>
        </div>
      )}

      {/* AI Effective Banner */}
      {details.ai_brief ? (
        <div className="flex items-center gap-3 px-4 py-3 rounded-xl bg-purple-500/5 border border-purple-500/20">
          <Cpu className="h-5 w-5 text-purple-500 flex-shrink-0" />
          <div className="flex-1">
            <div className="flex items-center gap-2 flex-wrap">
              <span className="text-sm font-semibold text-purple-600 dark:text-purple-400">
                AI Effective: ON
              </span>
              {details.ai_brief_meta && (
                <span className="text-xs text-purple-500/80">
                  {getProviderCategory(details.ai_brief_meta.provider)} · {details.ai_brief_meta.model} · {details.ai_brief_meta.latency_ms}ms
                </span>
              )}
            </div>
          </div>
        </div>
      ) : details.ai_brief_meta?.disabled_reason === "AI_DISABLED" ? (
        <div className="flex items-center gap-3 px-4 py-3 rounded-xl bg-surface-alt border border-border">
          <Cpu className="h-5 w-5 text-muted flex-shrink-0" />
          <div className="flex-1">
            <span className="text-sm font-semibold text-muted">
              AI Effective: OFF
            </span>
            <span className="text-xs text-muted ml-2">
              (Deterministic only)
            </span>
          </div>
        </div>
      ) : details.ai_brief_meta?.disabled_reason === "AI_ERROR" ? (
        <div className="flex items-center gap-3 px-4 py-3 rounded-xl bg-amber/5 border border-amber/20">
          <AlertTriangle className="h-5 w-5 text-amber flex-shrink-0" />
          <div className="flex-1">
            <span className="text-sm font-semibold text-amber">
              AI Effective: ON (Brief Unavailable)
            </span>
            <span className="text-xs text-amber/70 ml-2">
              Timeout or error
            </span>
          </div>
        </div>
      ) : null}

      {/* AI Brief (Advisory Only) */}
      {details.ai_brief && (
        <div className="border border-purple-500/20 bg-purple-500/5 dark:bg-purple-500/10 rounded-xl p-5">
          <div className="flex items-center justify-between mb-4">
            <h4 className="text-sm font-medium text-purple-700 dark:text-purple-400 flex items-center gap-2">
              <Cpu className="h-4 w-4" />
              AI Brief (Advisory Only)
            </h4>
            {details.ai_brief_meta && (
              <div className="text-xs text-purple-600 dark:text-purple-400">
                {getProviderLabel(details.ai_brief_meta.provider)} •{" "}
                {details.ai_brief_meta.model} •{" "}
                {details.ai_brief_meta.latency_ms}ms
              </div>
            )}
          </div>
          <p className="text-sm text-purple-800 dark:text-purple-300 whitespace-pre-wrap leading-relaxed">
            {details.ai_brief}
          </p>
          <p className="text-xs text-purple-500 mt-4 italic">
            This brief is for informational purposes only and does not affect
            the policy decision.
          </p>
        </div>
      )}

      {/* AI Brief Disabled Notice */}
      {!details.ai_brief && details.ai_brief_meta?.disabled_reason === "AI_DISABLED" && (
        <div className="border border-border bg-surface-alt rounded-xl p-5">
          <div className="flex items-start gap-3">
            <div className="w-8 h-8 rounded-lg bg-muted/20 flex items-center justify-center flex-shrink-0">
              <Cpu className="h-4 w-4 text-muted" />
            </div>
            <div>
              <p className="text-sm font-medium text-foreground">
                AI Assist is disabled for this request
              </p>
              <p className="text-xs text-muted mt-1">
                Policy remains deterministic; you can approve or reject normally.
              </p>
              <p className="text-[10px] text-muted/70 mt-2 italic">
                AI is advisory only. Policy decisions are deterministic and auditable.
              </p>
            </div>
          </div>
        </div>
      )}

      {/* AI Brief Error Notice */}
      {!details.ai_brief && details.ai_brief_meta?.disabled_reason === "AI_ERROR" && (
        <div className="border border-amber/20 bg-amber/5 dark:bg-amber/10 rounded-xl p-5">
          <div className="flex items-start gap-3">
            <div className="w-8 h-8 rounded-lg bg-amber/20 flex items-center justify-center flex-shrink-0">
              <AlertTriangle className="h-4 w-4 text-amber" />
            </div>
            <div>
              <p className="text-sm font-medium text-amber">
                AI Assist enabled, but brief unavailable
              </p>
              <p className="text-xs text-amber/70 mt-1">
                The AI service timed out or encountered an error. Decisions are unaffected.
              </p>
              <p className="text-[10px] text-muted/70 mt-2 italic">
                AI is advisory only. Policy decisions are deterministic and auditable.
              </p>
            </div>
          </div>
        </div>
      )}

      {/* Decision Form */}
      {isPending && !isDecided && (
        <div className="border-t border-border pt-6">
          <h4 className="text-sm font-medium text-foreground mb-4">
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
                className="flex-1 h-12 rounded-full bg-teal text-white font-medium hover:bg-teal/90 transition-colors flex items-center justify-center gap-2 disabled:opacity-50"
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
                className="flex-1 h-12 rounded-full bg-coral text-white font-medium hover:bg-coral/90 transition-colors flex items-center justify-center gap-2 disabled:opacity-50"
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
              ? "bg-teal/10 border border-teal/20"
              : "bg-coral/10 border border-coral/20"
          }`}
        >
          <div className="flex items-center gap-2 mb-2">
            {details.human_decision.decision === "APPROVE" ? (
              <CheckCircle2 className="h-5 w-5 text-teal" />
            ) : (
              <XCircle className="h-5 w-5 text-coral" />
            )}
            <span
              className={`font-medium ${
                details.human_decision.decision === "APPROVE"
                  ? "text-teal"
                  : "text-coral"
              }`}
            >
              {details.human_decision.decision === "APPROVE"
                ? "Approved"
                : "Rejected"}
            </span>
          </div>
          <p className="text-sm text-muted">
            By {details.human_decision.human_id} at{" "}
            {formatTimestamp(details.human_decision.timestamp)}
          </p>
          {details.human_decision.reason && (
            <p className="text-sm text-muted/80 mt-2">
              Reason: {details.human_decision.reason}
            </p>
          )}
        </div>
      )}

      {/* Result */}
      {details.result && (
        <div className="border-t border-border pt-5">
          <button
            onClick={() => setShowRawResult(!showRawResult)}
            className="text-sm font-medium text-foreground mb-3 flex items-center gap-2 hover:text-muted transition-colors"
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
      <div className="border-t border-border pt-5">
        <Link
          href={`/demo/audit?correlation_id=${correlationId}`}
          className="text-sm text-muted hover:text-foreground transition-colors"
        >
          View full audit trail →
        </Link>
      </div>

      {/* Mutation Error */}
      {mutation.isError && (
        <div className="bg-coral/10 border border-coral/20 rounded-xl p-4">
          <p className="text-sm text-coral font-medium">Decision failed</p>
          <p className="text-sm text-coral/80 mt-1">
            {mutation.error instanceof Error
              ? mutation.error.message
              : "Unknown error"}
          </p>
        </div>
      )}
    </div>
  );
}
