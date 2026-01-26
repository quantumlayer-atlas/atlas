"use client";

import { useState, useEffect } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { agentRequest, getTrueLayerAuthUrl, truelayerStatus, getAIMode, type AIOverride } from "@/lib/api";
import { getCustomerRef, setCustomerRef, setLastCorrelationId } from "@/lib/storage";
import type { AgentRequest, AgentResponse } from "@/lib/types";
import {
  getRiskColor,
  getOutcomeColor,
  getStatusColor,
  truncateCorrelationId,
  getProviderCategory,
  formatModelName,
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
  Check,
  Database,
  Link2Off,
  Cpu,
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
  const [aiOverride, setAiOverride] = useState<AIOverride>("inherit");
  const [lastAiEffective, setLastAiEffective] = useState<boolean | null>(null);
  const [lastAiSource, setLastAiSource] = useState<"global" | "header" | null>(null);

  // Check TrueLayer status
  const statusQuery = useQuery({
    queryKey: ["truelayer-status", customerRef],
    queryFn: () => truelayerStatus(customerRef),
    refetchInterval: 15000,
  });

  // Get global AI mode status
  const aiModeQuery = useQuery({
    queryKey: ["ai-mode"],
    queryFn: getAIMode,
    refetchInterval: 10000,
  });

  const globalAiEnabled = aiModeQuery.data?.enabled ?? false;
  const globalAiProvider = aiModeQuery.data?.provider ?? "";
  const globalAiModel = aiModeQuery.data?.model ?? "";

  const useTrueLayer = statusQuery.data?.use_truelayer ?? false;
  const isConnected = statusQuery.data?.status === "CONNECTED";
  const requiresConnection = useTrueLayer && !isConnected;
  const bankModeLabel = statusQuery.data?.mode_label ?? "Loading...";

  const handleCustomerRefChange = (value: string) => {
    setCustomerRefState(value);
    setCustomerRef(value);
  };

  const mutation = useMutation({
    mutationFn: (request: AgentRequest) => agentRequest(request, aiOverride),
    onSuccess: (response) => {
      setLastResponse(response);
      setLastCorrelationId(response.correlation_id);
      // Compute effective AI for display
      const effective = aiOverride === "on" ? true : aiOverride === "off" ? false : globalAiEnabled;
      const source = aiOverride === "inherit" ? "global" : "header";
      setLastAiEffective(effective);
      setLastAiSource(source);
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

  // Compute what AI effective will be for the next action
  const nextAiEffective = aiOverride === "on" ? true : aiOverride === "off" ? false : globalAiEnabled;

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
        <div className="flex items-baseline gap-2">
          <span className="text-2xl font-semibold text-foreground">
            {data.currency as string} {(data.available as number)?.toFixed(2)}
          </span>
          <span className="text-sm text-muted">available</span>
        </div>
      );
    }

    if (response.result.type === "TRANSACTIONS_SUMMARY") {
      return (
        <div className="space-y-2">
          <div className="flex items-baseline gap-2">
            <span className="text-2xl font-semibold text-foreground">{data.total_count as number}</span>
            <span className="text-sm text-muted">transactions</span>
          </div>
          {(data.categories as string[])?.length > 0 && (
            <div className="flex flex-wrap gap-1.5">
              {(data.categories as string[]).slice(0, 4).map((cat) => (
                <span key={cat} className="badge-secondary text-xs">
                  {cat}
                </span>
              ))}
              {(data.categories as string[]).length > 4 && (
                <span className="text-xs text-muted">
                  +{(data.categories as string[]).length - 4}
                </span>
              )}
            </div>
          )}
          {(data.veil_applied as boolean) && (
            <p className="text-xs text-amber flex items-center gap-1.5">
              <AlertTriangle className="h-3 w-3" />
              VEIL applied
            </p>
          )}
        </div>
      );
    }

    return (
      <pre className="json-viewer max-h-24 text-xs">
        {JSON.stringify(data, null, 2)}
      </pre>
    );
  };

  return (
    <div className="space-y-4">
      {/* Customer Context */}
      <div className="card">
        <div className="p-3 sm:p-4 border-b border-border">
          <h3 className="text-sm font-medium text-foreground">Customer Context</h3>
        </div>
        <div className="p-3 sm:p-4">
          <div className="flex flex-col sm:flex-row gap-3">
            <div className="flex-1">
              <label className="text-xs text-muted mb-1.5 block">Customer Reference</label>
              <input
                type="text"
                value={customerRef}
                onChange={(e) => handleCustomerRefChange(e.target.value)}
                className="input h-9 text-sm"
                placeholder="cust_demo_001"
              />
            </div>
            <div className="flex items-end">
              <button
                onClick={openTrueLayerAuth}
                className="btn-outline h-9 text-sm w-full sm:w-auto"
              >
                <Building2 className="h-3.5 w-3.5 mr-1.5" />
                Connect Bank
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Connection Required Banner */}
      {requiresConnection && (
        <div className="bg-amber/10 border border-amber/30 rounded-xl p-4 flex items-start gap-3 animate-fadeIn">
          <Link2Off className="h-5 w-5 text-amber flex-shrink-0 mt-0.5" />
          <div className="flex-1">
            <p className="text-sm font-medium text-amber">Bank Connection Required</p>
            <p className="text-xs text-amber/80 mt-1">
              TrueLayer mode is active. Connect your bank account to run actions with real Open Banking data.
            </p>
          </div>
          <button
            onClick={openTrueLayerAuth}
            className="btn-primary h-8 text-xs flex-shrink-0"
          >
            <Building2 className="h-3.5 w-3.5 mr-1.5" />
            Connect Bank
          </button>
        </div>
      )}

      {/* Agent Actions */}
      <div className="card">
        <div className="p-4 border-b border-border">
          <div className="flex items-center justify-between">
            <div>
              <h3 className="text-sm font-medium text-foreground">Agent Actions</h3>
              <p className="text-xs text-muted mt-0.5">
                Simulate requests with different risk levels
              </p>
            </div>
            {!statusQuery.isLoading && (
              <div className="flex items-center gap-1.5 text-xs">
                <Database className="h-3.5 w-3.5 text-muted" />
                <span className={useTrueLayer ? "text-teal" : "text-muted"}>
                  {bankModeLabel}
                </span>
              </div>
            )}
          </div>

          {/* AI Override Selector */}
          <div className="mt-3 pt-3 border-t border-border">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Cpu className="h-3.5 w-3.5 text-muted" />
                <span className="text-xs text-muted">AI for next action:</span>
              </div>
              <select
                value={aiOverride}
                onChange={(e) => setAiOverride(e.target.value as AIOverride)}
                className="text-xs bg-surface-alt border border-border rounded-lg px-2 py-1.5 text-foreground focus:outline-none focus:ring-1 focus:ring-teal/50"
              >
                <option value="inherit">Inherit Global</option>
                <option value="on">Force ON</option>
                <option value="off">Force OFF</option>
              </select>
            </div>
            {/* Effective Preview */}
            <div className={`mt-2 px-3 py-2 rounded-lg text-xs ${
              nextAiEffective
                ? "bg-purple-500/5 border border-purple-500/20"
                : "bg-surface-alt border border-border"
            }`}>
              <div className="flex items-center justify-between">
                <span className="text-muted">Effective:</span>
                <span className={`font-semibold ${nextAiEffective ? "text-purple-600 dark:text-purple-400" : "text-muted"}`}>
                  {nextAiEffective ? "ON" : "OFF"}
                  <span className="font-normal text-muted ml-1">
                    ({aiOverride === "inherit" ? "Inherited from Global" : "Forced for this request"})
                  </span>
                </span>
              </div>
              {nextAiEffective && globalAiProvider && (
                <div className="mt-1 text-muted">
                  {getProviderCategory(globalAiProvider)} · {formatModelName(globalAiModel)}
                </div>
              )}
              {!nextAiEffective && (
                <div className="mt-1 text-muted">
                  Deterministic only (no LLM used)
                </div>
              )}
            </div>
          </div>
        </div>
        <div className="p-3 sm:p-4">
          <div className="grid grid-cols-3 gap-2 sm:gap-3">
            <button
              onClick={() => runAction("BALANCE_CHECK")}
              disabled={mutation.isPending || requiresConnection}
              className={`group flex flex-col items-center p-2 sm:p-4 rounded-xl border transition-all ${
                requiresConnection
                  ? "border-border/50 bg-surface-alt/50 cursor-not-allowed opacity-60"
                  : "border-border hover:border-teal/40 hover:bg-teal/5"
              }`}
            >
              {mutation.isPending ? (
                <Loader2 className="h-4 sm:h-5 w-4 sm:w-5 animate-spin text-muted" />
              ) : (
                <Wallet className={`h-4 sm:h-5 w-4 sm:w-5 ${requiresConnection ? "text-muted/50" : "text-muted group-hover:text-teal"} transition-colors`} />
              )}
              <span className={`text-xs sm:text-sm font-medium mt-1.5 sm:mt-2 ${requiresConnection ? "text-muted" : "text-foreground"}`}>Balance</span>
              <span className="badge-low text-[9px] sm:text-[10px] mt-1 sm:mt-1.5">LOW</span>
            </button>

            <button
              onClick={() => runAction("TRANSACTIONS", { days: 30 })}
              disabled={mutation.isPending || requiresConnection}
              className={`group flex flex-col items-center p-2 sm:p-4 rounded-xl border transition-all ${
                requiresConnection
                  ? "border-border/50 bg-surface-alt/50 cursor-not-allowed opacity-60"
                  : "border-border hover:border-amber/40 hover:bg-amber/5"
              }`}
            >
              {mutation.isPending ? (
                <Loader2 className="h-4 sm:h-5 w-4 sm:w-5 animate-spin text-muted" />
              ) : (
                <Receipt className={`h-4 sm:h-5 w-4 sm:w-5 ${requiresConnection ? "text-muted/50" : "text-muted group-hover:text-amber"} transition-colors`} />
              )}
              <span className={`text-xs sm:text-sm font-medium mt-1.5 sm:mt-2 ${requiresConnection ? "text-muted" : "text-foreground"}`}>History</span>
              <span className="badge-medium text-[9px] sm:text-[10px] mt-1 sm:mt-1.5">MED</span>
            </button>

            <button
              onClick={() =>
                runAction("PAYMENT_INIT", {
                  amount_gbp: 50.0,
                  currency: "GBP",
                  to_account_hint: "Demo Payee",
                })
              }
              disabled={mutation.isPending || requiresConnection}
              className={`group flex flex-col items-center p-2 sm:p-4 rounded-xl border transition-all ${
                requiresConnection
                  ? "border-border/50 bg-surface-alt/50 cursor-not-allowed opacity-60"
                  : "border-coral/30 bg-coral/5 hover:border-coral/50 hover:bg-coral/10"
              }`}
            >
              {mutation.isPending ? (
                <Loader2 className="h-4 sm:h-5 w-4 sm:w-5 animate-spin text-coral/60" />
              ) : (
                <Send className={`h-4 sm:h-5 w-4 sm:w-5 ${requiresConnection ? "text-muted/50" : "text-coral group-hover:text-coral/80"} transition-colors`} />
              )}
              <span className={`text-xs sm:text-sm font-medium mt-1.5 sm:mt-2 ${requiresConnection ? "text-muted" : "text-coral"}`}>Pay</span>
              <span className="badge-high text-[9px] sm:text-[10px] mt-1 sm:mt-1.5">HIGH</span>
            </button>
          </div>
        </div>
      </div>

      {/* Last Response */}
      {lastResponse && (
        <div className="card animate-fadeIn">
          <div className="p-4 border-b border-border flex items-center justify-between">
            <h3 className="text-sm font-medium text-foreground">Response</h3>
            <span className={`badge text-xs ${getStatusColor(lastResponse.status)}`}>
              {lastResponse.status.replace(/_/g, " ")}
            </span>
          </div>
          <div className="p-4 space-y-4">
            {/* Correlation ID */}
            <div className="flex items-center gap-2 text-xs">
              <span className="text-muted">ID:</span>
              <code className="font-mono bg-surface-alt text-foreground px-2 py-0.5 rounded">
                {truncateCorrelationId(lastResponse.correlation_id)}
              </code>
              <button
                onClick={copyCorrelationId}
                className="p-1 hover:bg-surface-alt rounded transition-colors"
              >
                {copied ? (
                  <Check className="h-3 w-3 text-teal" />
                ) : (
                  <Copy className="h-3 w-3 text-muted" />
                )}
              </button>
              <Link
                href={`/demo/audit?correlation_id=${lastResponse.correlation_id}`}
                className="text-muted hover:text-foreground ml-auto"
              >
                View Audit →
              </Link>
            </div>

            {/* Decision Summary */}
            {lastResponse.decision && (
              <div className="flex flex-wrap items-center gap-2">
                <span className={`badge border text-xs ${getRiskColor(lastResponse.decision.risk)}`}>
                  {lastResponse.decision.risk}
                </span>
                <span className={`badge-secondary text-xs ${getOutcomeColor(lastResponse.decision.policy_outcome)}`}>
                  {lastResponse.decision.policy_outcome}
                </span>
                {lastResponse.decision.obligations?.map((ob) => (
                  <span key={ob} className="badge-amber text-xs">
                    {ob}
                  </span>
                ))}
              </div>
            )}

            {/* AI Effective Section */}
            {lastAiEffective !== null && (
              <div className={`flex items-center gap-3 px-3 py-2 rounded-lg ${
                lastAiEffective
                  ? "bg-purple-500/5 border border-purple-500/20"
                  : "bg-surface-alt border border-border"
              }`}>
                <Cpu className={`h-4 w-4 flex-shrink-0 ${lastAiEffective ? "text-purple-500" : "text-muted"}`} />
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2">
                    <span className={`text-xs font-semibold ${lastAiEffective ? "text-purple-600 dark:text-purple-400" : "text-muted"}`}>
                      AI Effective: {lastAiEffective ? "ON" : "OFF"}
                    </span>
                    {lastAiSource && (
                      <span className="text-[10px] text-muted">
                        ({lastAiSource === "global" ? "Inherited" : "Per-Request"})
                      </span>
                    )}
                  </div>
                  <p className="text-[10px] text-muted mt-0.5">
                    {lastAiEffective
                      ? `${getProviderCategory(globalAiProvider)} · ${formatModelName(globalAiModel)}`
                      : "Deterministic only (no LLM used)"}
                  </p>
                </div>
              </div>
            )}

            {/* Result */}
            {lastResponse.result && (
              <div className="pt-3 border-t border-border space-y-2">
                {formatResult(lastResponse)}
                {/* Data Source Label */}
                {lastResponse.data_source && (
                  <div className="flex items-center gap-1.5 text-xs pt-2">
                    <Database className="h-3 w-3 text-muted" />
                    <span className="text-muted">Source:</span>
                    <span className={lastResponse.data_source.provider === "truelayer" ? "text-teal font-medium" : "text-muted"}>
                      {lastResponse.data_source.label}
                    </span>
                  </div>
                )}
              </div>
            )}

            {/* Pending Approval */}
            {lastResponse.status === "PENDING_HUMAN_APPROVAL" && (
              <Link
                href="/demo/approvals"
                className="btn-primary w-full h-9 text-sm"
              >
                Go to Approvals
                <ExternalLink className="ml-1.5 h-3.5 w-3.5" />
              </Link>
            )}

            {/* Toggle Raw */}
            <button
              onClick={() => setShowRawResponse(!showRawResponse)}
              className="text-xs text-muted hover:text-foreground flex items-center gap-1"
            >
              {showRawResponse ? <ChevronUp className="h-3 w-3" /> : <ChevronDown className="h-3 w-3" />}
              {showRawResponse ? "Hide" : "Show"} raw
            </button>

            {showRawResponse && (
              <pre className="json-viewer max-h-40 text-xs">
                {JSON.stringify(lastResponse, null, 2)}
              </pre>
            )}

            {/* Error */}
            {lastResponse.error && (
              <div className="bg-coral/10 border border-coral/20 rounded-lg p-3">
                <p className="text-xs text-coral font-medium">{lastResponse.error.code}</p>
                <p className="text-xs text-coral/80">{lastResponse.error.message}</p>
              </div>
            )}
          </div>
        </div>
      )}

      {/* Mutation Error */}
      {mutation.isError && (
        <div className="bg-coral/10 border border-coral/20 rounded-xl p-4">
          <p className="text-sm text-coral font-medium">Request Failed</p>
          <p className="text-xs text-coral/80 mt-1">
            {mutation.error instanceof Error ? mutation.error.message : "An error occurred"}
          </p>
        </div>
      )}
    </div>
  );
}
