"use client";

import { useState, useEffect } from "react";
import { useQuery } from "@tanstack/react-query";
import { truelayerStatus, getTrueLayerAuthUrl } from "@/lib/api";
import { getCustomerRef, setCustomerRef } from "@/lib/storage";
import { formatTimestamp } from "@/lib/utils";
import {
  Building2,
  ExternalLink,
  CheckCircle2,
  XCircle,
  RefreshCw,
  Loader2,
  Shield,
  Clock,
  Key,
} from "lucide-react";

export default function ConnectPage() {
  const [customerRef, setCustomerRefState] = useState("cust_demo_001");

  useEffect(() => {
    const stored = getCustomerRef();
    if (stored) {
      setCustomerRefState(stored);
    }
  }, []);

  const handleCustomerRefChange = (value: string) => {
    setCustomerRefState(value);
    setCustomerRef(value);
  };

  const { data, isLoading, isError, error, refetch, isRefetching } = useQuery({
    queryKey: ["truelayer-status", customerRef],
    queryFn: () => truelayerStatus(customerRef),
    enabled: !!customerRef,
    refetchInterval: 10000,
  });

  const isConnected = data?.status === "CONNECTED";

  const openTrueLayerAuth = () => {
    window.open(getTrueLayerAuthUrl(customerRef), "_blank");
  };

  return (
    <div className="space-y-4 sm:space-y-6 max-w-2xl">
      {/* Page Header */}
      <div>
        <h1 className="text-xl sm:text-2xl font-semibold text-foreground font-display">
          Bank Connection
        </h1>
        <p className="text-sm text-muted mt-1">
          Connect to TrueLayer sandbox for Open Banking data
        </p>
      </div>

      {/* TrueLayer Info */}
      <div className="card">
        <div className="card-header p-3 sm:p-5 sm:pb-4">
          <div className="flex items-center gap-3 sm:gap-4">
            <div className="h-10 sm:h-12 w-10 sm:w-12 rounded-xl sm:rounded-2xl bg-blue-500/10 dark:bg-blue-500/20 flex items-center justify-center flex-shrink-0">
              <Building2 className="h-5 sm:h-6 w-5 sm:w-6 text-blue-600 dark:text-blue-400" />
            </div>
            <div>
              <h2 className="card-title text-sm sm:text-base">TrueLayer Sandbox</h2>
              <p className="card-description text-xs sm:text-sm">
                Open Banking API for account data
              </p>
            </div>
          </div>
        </div>
        <div className="card-content p-3 sm:p-5 sm:pt-0">
          <div className="space-y-3 sm:space-y-4">
            <div className="flex items-center gap-3 sm:gap-4">
              <Shield className="h-4 sm:h-5 w-4 sm:w-5 text-muted flex-shrink-0" />
              <div>
                <p className="text-xs sm:text-sm font-medium text-foreground">Sandbox Environment</p>
                <p className="text-[10px] sm:text-xs text-muted">
                  Test data only—no real bank accounts
                </p>
              </div>
            </div>
            <div className="flex items-center gap-3 sm:gap-4">
              <Key className="h-4 sm:h-5 w-4 sm:w-5 text-muted flex-shrink-0" />
              <div>
                <p className="text-xs sm:text-sm font-medium text-foreground">Demo Credentials</p>
                <p className="text-[10px] sm:text-xs text-muted">
                  Use sandbox test credentials
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Customer Reference Input */}
      <div className="card">
        <div className="card-header p-3 sm:p-5 sm:pb-4">
          <h3 className="card-title text-sm sm:text-base">Customer Context</h3>
        </div>
        <div className="card-content p-3 sm:p-5 sm:pt-0">
          <div>
            <label className="label mb-2 block text-xs sm:text-sm">Customer Reference</label>
            <input
              type="text"
              value={customerRef}
              onChange={(e) => handleCustomerRefChange(e.target.value)}
              className="input text-sm"
              placeholder="cust_demo_001"
            />
            <p className="text-[10px] sm:text-xs text-muted mt-2">
              Links the bank connection to a customer
            </p>
          </div>
        </div>
      </div>

      {/* Connection Status */}
      <div className="card">
        <div className="card-header">
          <div className="flex items-center justify-between">
            <h3 className="card-title">Connection Status</h3>
            <button
              onClick={() => refetch()}
              disabled={isRefetching}
              className="btn-ghost btn-sm"
            >
              <RefreshCw
                className={`h-4 w-4 ${isRefetching ? "animate-spin" : ""}`}
              />
            </button>
          </div>
        </div>
        <div className="card-content">
          {isLoading ? (
            <div className="flex items-center justify-center py-12">
              <Loader2 className="h-6 w-6 animate-spin text-muted" />
            </div>
          ) : isError ? (
            <div className="bg-coral/10 border border-coral/20 rounded-xl p-4">
              <p className="text-sm text-coral font-medium">
                Failed to check status
              </p>
              <p className="text-sm text-coral/80">
                {error instanceof Error ? error.message : "Unknown error"}
              </p>
            </div>
          ) : isConnected ? (
            <div className="space-y-5">
              <div className="flex items-center gap-4 p-4 bg-teal/10 border border-teal/20 rounded-xl">
                <CheckCircle2 className="h-6 w-6 text-teal" />
                <div>
                  <p className="font-medium text-teal">Connected</p>
                  <p className="text-sm text-teal/80">
                    Bank account linked to {customerRef}
                  </p>
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4 text-sm">
                {data.connected_at && (
                  <div>
                    <p className="text-muted mb-1">Connected At</p>
                    <p className="font-medium text-foreground">
                      {formatTimestamp(data.connected_at)}
                    </p>
                  </div>
                )}
                {data.expires_at && (
                  <div>
                    <p className="text-muted mb-1">Expires At</p>
                    <p className="font-medium text-foreground flex items-center gap-1.5">
                      <Clock className="h-3.5 w-3.5" />
                      {formatTimestamp(data.expires_at)}
                    </p>
                  </div>
                )}
              </div>

              {data.scopes && data.scopes.length > 0 && (
                <div>
                  <p className="text-sm text-muted mb-2">Granted Scopes</p>
                  <div className="flex flex-wrap gap-2">
                    {data.scopes.map((scope) => (
                      <span
                        key={scope}
                        className="badge-secondary"
                      >
                        {scope}
                      </span>
                    ))}
                  </div>
                </div>
              )}

              <button
                onClick={openTrueLayerAuth}
                className="btn-outline w-full"
              >
                Reconnect
                <ExternalLink className="ml-2 h-4 w-4" />
              </button>
            </div>
          ) : (
            <div className="space-y-5">
              <div className="flex items-center gap-4 p-4 bg-surface-alt rounded-xl">
                <XCircle className="h-6 w-6 text-muted" />
                <div>
                  <p className="font-medium text-foreground">Not Connected</p>
                  <p className="text-sm text-muted">
                    Connect a sandbox bank account to enable demo
                  </p>
                </div>
              </div>

              <button
                onClick={openTrueLayerAuth}
                className="btn-primary w-full"
              >
                <Building2 className="mr-2 h-4 w-4" />
                Connect Bank Account
                <ExternalLink className="ml-2 h-4 w-4" />
              </button>
            </div>
          )}
        </div>
      </div>

      {/* Sandbox Notes */}
      <div className="bg-amber/10 dark:bg-amber/20 border border-amber/20 rounded-xl sm:rounded-2xl p-3 sm:p-5">
        <h4 className="font-medium text-amber mb-2 sm:mb-3 text-sm sm:text-base">Sandbox Test Flow</h4>
        <ol className="text-xs sm:text-sm text-amber/90 space-y-2">
          <li className="flex gap-2 sm:gap-3">
            <span className="flex-shrink-0 w-4 sm:w-5 h-4 sm:h-5 rounded-full bg-amber/30 text-amber text-[10px] sm:text-xs font-medium flex items-center justify-center">1</span>
            <span>Click &ldquo;Connect Bank&rdquo; to open TrueLayer</span>
          </li>
          <li className="flex gap-2 sm:gap-3">
            <span className="flex-shrink-0 w-4 sm:w-5 h-4 sm:h-5 rounded-full bg-amber/30 text-amber text-[10px] sm:text-xs font-medium flex items-center justify-center">2</span>
            <span>Select a sandbox bank</span>
          </li>
          <li className="flex gap-2 sm:gap-3">
            <span className="flex-shrink-0 w-4 sm:w-5 h-4 sm:h-5 rounded-full bg-amber/30 text-amber text-[10px] sm:text-xs font-medium flex items-center justify-center">3</span>
            <span>Credentials: <code className="bg-amber/20 px-1 py-0.5 rounded text-[10px] sm:text-xs">john</code> / <code className="bg-amber/20 px-1 py-0.5 rounded text-[10px] sm:text-xs">doe</code></span>
          </li>
          <li className="flex gap-2 sm:gap-3">
            <span className="flex-shrink-0 w-4 sm:w-5 h-4 sm:h-5 rounded-full bg-amber/30 text-amber text-[10px] sm:text-xs font-medium flex items-center justify-center">4</span>
            <span>Grant consent and return here</span>
          </li>
        </ol>
      </div>
    </div>
  );
}
