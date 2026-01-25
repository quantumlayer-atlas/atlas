"use client";

import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { agentRequest, getTrueLayerAuthUrl } from "@/lib/api";
import { getCustomerRef, setCustomerRef, setLastCorrelationId } from "@/lib/storage";
import type { AgentRequest, AgentResponse } from "@/lib/types";
import {
  getRiskColor,
  getOutcomeColor,
  getStatusColor,
  truncateCorrelationId,
} from "@/lib/utils";
import {
  Wallet,
  Receipt,
  Send,
  Building2,
  Loader2,
  Copy,
  ExternalLink,
  AlertTriangle,
  ChevronDown,
  ChevronUp,
} from "lucide-react";
import Link from "next/link";

interface AgentActionsProps {
  onResponse: (response: AgentResponse) => void;
}

export function AgentActions({ onResponse }: AgentActionsProps) {
  const [customerRef, setCustomerRefState] = useState(() =>
    typeof window !== "undefined" ? getCustomerRef() : "cust_demo_001"
  );
  const [lastResponse, setLastResponse] = useState<AgentResponse | null>(null);
  const [copied, setCopied] = useState(false);
  const [showRawResponse, setShowRawResponse] = useState(false);

  const handleCustomerRefChange = (value: string) => {
    setCustomerRefState(value);
    setCustomerRef(value);
  };

  const mutation = useMutation({
    mutationFn: (request: AgentRequest) => agentRequest(request),
    onSuccess: (response) => {
      setLastResponse(response);
      setLastCorrelationId(response.correlation_id);
      onResponse(response);
    },
  });

  const runAction = (
    type: "BALANCE_CHECK" | "TRANSACTIONS" | "PAYMENT_INIT",
    params?: Record<string, unknown>
  ) => {
    mutation.mutate({
      agent_id: "demo_ui_agent",
      customer_ref: customerRef,
      input: {
        type,
        params: params as AgentRequest["input"]["params"],
      },
    });
  };

  const copyCorrelationId = async () => {
    if (lastResponse?.correlation_id) {
      await navigator.clipboard.writeText(lastResponse.correlation_id);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  const openTrueLayerAuth = () => {
    window.open(getTrueLayerAuthUrl(customerRef), "_blank");
  };

  const formatResult = (response: AgentResponse) => {
    if (!response.result?.data) return null;

    const data = response.result.data;

    if (response.result.type === "BALANCE") {
      return (
        <div className="space-y-1">
          <p className="text-3xl font-semibold text-neutral-900">
            {data.currency as string} {(data.available as number)?.toFixed(2)}
          </p>
          <p className="text-sm text-neutral-500">Available Balance</p>
          {data.current !== data.available && (
            <p className="text-xs text-neutral-400">
              Current: {data.currency as string} {(data.current as number)?.toFixed(2)}
            </p>
          )}
        </div>
      );
    }

    if (response.result.type === "TRANSACTIONS_SUMMARY") {
      return (
        <div className="space-y-3">
          <div className="grid grid-cols-2 gap-6">
            <div>
              <p className="text-3xl font-semibold text-neutral-900">{data.total_count as number}</p>
              <p className="text-sm text-neutral-500">Transactions</p>
            </div>
            <div>
              <p className="text-xl font-medium text-neutral-700">
                {(data.categories as string[])?.length || 0} categories
              </p>
              <p className="text-sm text-neutral-500">Identified</p>
            </div>
          </div>
          {(data.categories as string[])?.length > 0 && (
            <div className="flex flex-wrap gap-2 mt-3">
              {(data.categories as string[]).slice(0, 5).map((cat) => (
                <span
                  key={cat}
                  className="badge-secondary"
                >
                  {cat}
                </span>
              ))}
              {(data.categories as string[]).length > 5 && (
                <span className="text-xs text-neutral-400">
                  +{(data.categories as string[]).length - 5} more
                </span>
              )}
            </div>
          )}
          {(data.veil_applied as boolean) && (
            <p className="text-xs text-amber-600 flex items-center gap-1.5 mt-2">
              <AlertTriangle className="h-3.5 w-3.5" />
              VEIL sanitisation applied
            </p>
          )}
        </div>
      );
    }

    return (
      <pre className="json-viewer max-h-32">
        {JSON.stringify(data, null, 2)}
      </pre>
    );
  };

  return (
    <div className="space-y-6">
      {/* Customer Reference Input */}
      <div className="card">
        <div className="card-header pb-4">
          <h3 className="card-title">Customer Context</h3>
        </div>
        <div className="card-content">
          <div className="flex gap-4">
            <div className="flex-1">
              <label className="label mb-2 block">Customer Reference</label>
              <input
                type="text"
                value={customerRef}
                onChange={(e) => handleCustomerRefChange(e.target.value)}
                className="input"
                placeholder="cust_demo_001"
              />
            </div>
            <div className="flex items-end">
              <button
                onClick={openTrueLayerAuth}
                className="btn-outline"
              >
                <Building2 className="mr-2 h-4 w-4" />
                Connect Bank
                <ExternalLink className="ml-2 h-3 w-3" />
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Action Buttons */}
      <div className="card">
        <div className="card-header pb-4">
          <h3 className="card-title">Agent Actions</h3>
          <p className="card-description">
            Simulate agent requests with different risk levels
          </p>
        </div>
        <div className="card-content">
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <button
              onClick={() => runAction("BALANCE_CHECK")}
              disabled={mutation.isPending}
              className="group relative bg-white border border-neutral-200 rounded-2xl p-6 hover:border-neutral-300 hover:shadow-md transition-all text-center"
            >
              {mutation.isPending ? (
                <Loader2 className="h-6 w-6 animate-spin mx-auto text-neutral-400" />
              ) : (
                <Wallet className="h-6 w-6 mx-auto text-neutral-600 group-hover:text-neutral-900 transition-colors" />
              )}
              <p className="font-medium text-neutral-900 mt-3">Balance Check</p>
              <span className="badge-success mt-2">LOW</span>
            </button>

            <button
              onClick={() => runAction("TRANSACTIONS", { days: 30 })}
              disabled={mutation.isPending}
              className="group relative bg-white border border-neutral-200 rounded-2xl p-6 hover:border-neutral-300 hover:shadow-md transition-all text-center"
            >
              {mutation.isPending ? (
                <Loader2 className="h-6 w-6 animate-spin mx-auto text-neutral-400" />
              ) : (
                <Receipt className="h-6 w-6 mx-auto text-neutral-600 group-hover:text-neutral-900 transition-colors" />
              )}
              <p className="font-medium text-neutral-900 mt-3">Transactions</p>
              <span className="badge-warning mt-2">MEDIUM</span>
            </button>

            <button
              onClick={() =>
                runAction("PAYMENT_INIT", {
                  amount_gbp: 50.0,
                  currency: "GBP",
                  to_account_hint: "Demo Payee",
                })
              }
              disabled={mutation.isPending}
              className="group relative bg-amber-50 border border-amber-200 rounded-2xl p-6 hover:border-amber-300 hover:shadow-md transition-all text-center"
            >
              {mutation.isPending ? (
                <Loader2 className="h-6 w-6 animate-spin mx-auto text-amber-400" />
              ) : (
                <Send className="h-6 w-6 mx-auto text-amber-600 group-hover:text-amber-700 transition-colors" />
              )}
              <p className="font-medium text-amber-900 mt-3">Initiate Payment</p>
              <span className="badge-destructive mt-2">HIGH • HITL</span>
            </button>
          </div>
        </div>
      </div>

      {/* Last Response */}
      {lastResponse && (
        <div className="card animate-fade-in">
          <div className="card-header pb-4">
            <div className="flex items-center justify-between">
              <h3 className="card-title">Last Response</h3>
              <span
                className={`badge ${getStatusColor(lastResponse.status)}`}
              >
                {lastResponse.status}
              </span>
            </div>
          </div>
          <div className="card-content space-y-5">
            {/* Correlation ID */}
            <div className="flex items-center gap-3">
              <span className="text-sm text-neutral-500">Correlation ID:</span>
              <code className="text-sm font-mono bg-neutral-100 text-neutral-700 px-3 py-1 rounded-lg">
                {truncateCorrelationId(lastResponse.correlation_id)}
              </code>
              <button
                onClick={copyCorrelationId}
                className="p-1.5 hover:bg-neutral-100 rounded-lg transition-colors"
                title="Copy full ID"
              >
                <Copy className="h-4 w-4 text-neutral-400" />
              </button>
              {copied && (
                <span className="text-xs text-green-600">Copied!</span>
              )}
              <Link
                href={`/demo/audit?correlation_id=${lastResponse.correlation_id}`}
                className="text-xs text-neutral-600 hover:text-neutral-900 ml-2 transition-colors"
              >
                View Audit →
              </Link>
            </div>

            {/* Decision Summary */}
            {lastResponse.decision && (
              <div className="flex flex-wrap gap-3">
                <div
                  className={`badge border ${getRiskColor(
                    lastResponse.decision.risk
                  )}`}
                >
                  {lastResponse.decision.risk} Risk
                </div>
                <div
                  className={`badge-secondary ${getOutcomeColor(
                    lastResponse.decision.policy_outcome
                  )}`}
                >
                  {lastResponse.decision.policy_outcome}
                </div>
                {lastResponse.decision.obligations?.map((ob) => (
                  <div key={ob} className="badge-warning">
                    {ob}
                  </div>
                ))}
              </div>
            )}

            {/* Reason */}
            {lastResponse.decision?.reason && (
              <p className="text-sm text-neutral-600 bg-neutral-50 p-4 rounded-xl">
                {lastResponse.decision.reason}
              </p>
            )}

            {/* Result */}
            {lastResponse.result && (
              <div className="border-t border-neutral-100 pt-5">
                <p className="text-xs font-medium text-neutral-500 mb-3 uppercase tracking-wider">
                  Result
                </p>
                {formatResult(lastResponse)}
              </div>
            )}

            {/* Pending Approval Link */}
            {lastResponse.status === "PENDING_HUMAN_APPROVAL" &&
              lastResponse.next?.human_approval_url && (
                <div className="border-t border-neutral-100 pt-5">
                  <Link
                    href="/demo/approvals"
                    className="btn-primary w-full group"
                  >
                    Go to Approvals
                    <ExternalLink className="ml-2 h-4 w-4 group-hover:translate-x-1 transition-transform" />
                  </Link>
                </div>
              )}

            {/* Raw Response Toggle */}
            <button
              onClick={() => setShowRawResponse(!showRawResponse)}
              className="text-xs text-neutral-500 hover:text-neutral-700 flex items-center gap-1 transition-colors"
            >
              {showRawResponse ? (
                <>
                  <ChevronUp className="h-3 w-3" />
                  Hide raw response
                </>
              ) : (
                <>
                  <ChevronDown className="h-3 w-3" />
                  Show raw response
                </>
              )}
            </button>

            {showRawResponse && (
              <pre className="json-viewer max-h-48 text-xs">
                {JSON.stringify(lastResponse, null, 2)}
              </pre>
            )}

            {/* Error */}
            {lastResponse.error && (
              <div className="bg-red-50 border border-red-200 rounded-xl p-4">
                <p className="text-sm text-red-700 font-medium">
                  {lastResponse.error.code}
                </p>
                <p className="text-sm text-red-600">
                  {lastResponse.error.message}
                </p>
              </div>
            )}
          </div>
        </div>
      )}

      {/* Mutation Error */}
      {mutation.isError && (
        <div className="bg-red-50 border border-red-200 rounded-2xl p-5 animate-fade-in">
          <p className="text-sm text-red-700 font-medium">Request Failed</p>
          <p className="text-sm text-red-600 mt-1">
            {mutation.error instanceof Error
              ? mutation.error.message
              : "An error occurred"}
          </p>
        </div>
      )}
    </div>
  );
}
