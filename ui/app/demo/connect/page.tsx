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
    <div className="space-y-6 max-w-2xl">
      {/* Page Header */}
      <div>
        <h1 className="text-2xl font-semibold text-neutral-900">
          Bank Connection
        </h1>
        <p className="text-neutral-500 mt-1">
          Connect to TrueLayer sandbox for Open Banking data
        </p>
      </div>

      {/* TrueLayer Info */}
      <div className="card">
        <div className="card-header">
          <div className="flex items-center gap-4">
            <div className="h-12 w-12 rounded-2xl bg-blue-100 flex items-center justify-center">
              <Building2 className="h-6 w-6 text-blue-700" />
            </div>
            <div>
              <h2 className="card-title">TrueLayer Sandbox</h2>
              <p className="card-description">
                Open Banking API for account data and payments
              </p>
            </div>
          </div>
        </div>
        <div className="card-content">
          <div className="space-y-4">
            <div className="flex items-center gap-4">
              <Shield className="h-5 w-5 text-neutral-400" />
              <div>
                <p className="text-sm font-medium text-neutral-900">Sandbox Environment</p>
                <p className="text-xs text-neutral-500">
                  Test data only—no real bank accounts connected
                </p>
              </div>
            </div>
            <div className="flex items-center gap-4">
              <Key className="h-5 w-5 text-neutral-400" />
              <div>
                <p className="text-sm font-medium text-neutral-900">Demo Credentials</p>
                <p className="text-xs text-neutral-500">
                  Use sandbox test credentials during OAuth flow
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Customer Reference Input */}
      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Customer Context</h3>
        </div>
        <div className="card-content">
          <div>
            <label className="label mb-2 block">Customer Reference</label>
            <input
              type="text"
              value={customerRef}
              onChange={(e) => handleCustomerRefChange(e.target.value)}
              className="input"
              placeholder="cust_demo_001"
            />
            <p className="text-xs text-neutral-500 mt-2">
              This identifier links the bank connection to a customer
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
              <Loader2 className="h-6 w-6 animate-spin text-neutral-400" />
            </div>
          ) : isError ? (
            <div className="bg-red-50 border border-red-200 rounded-xl p-4">
              <p className="text-sm text-red-700 font-medium">
                Failed to check status
              </p>
              <p className="text-sm text-red-600">
                {error instanceof Error ? error.message : "Unknown error"}
              </p>
            </div>
          ) : isConnected ? (
            <div className="space-y-5">
              <div className="flex items-center gap-4 p-4 bg-green-50 border border-green-200 rounded-xl">
                <CheckCircle2 className="h-6 w-6 text-green-600" />
                <div>
                  <p className="font-medium text-green-900">Connected</p>
                  <p className="text-sm text-green-700">
                    Bank account linked to {customerRef}
                  </p>
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4 text-sm">
                {data.connected_at && (
                  <div>
                    <p className="text-neutral-500 mb-1">Connected At</p>
                    <p className="font-medium text-neutral-900">
                      {formatTimestamp(data.connected_at)}
                    </p>
                  </div>
                )}
                {data.expires_at && (
                  <div>
                    <p className="text-neutral-500 mb-1">Expires At</p>
                    <p className="font-medium text-neutral-900 flex items-center gap-1.5">
                      <Clock className="h-3.5 w-3.5" />
                      {formatTimestamp(data.expires_at)}
                    </p>
                  </div>
                )}
              </div>

              {data.scopes && data.scopes.length > 0 && (
                <div>
                  <p className="text-sm text-neutral-500 mb-2">Granted Scopes</p>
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
              <div className="flex items-center gap-4 p-4 bg-neutral-100 rounded-xl">
                <XCircle className="h-6 w-6 text-neutral-400" />
                <div>
                  <p className="font-medium text-neutral-900">Not Connected</p>
                  <p className="text-sm text-neutral-600">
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
      <div className="bg-amber-50 border border-amber-200 rounded-2xl p-5">
        <h4 className="font-medium text-amber-900 mb-3">Sandbox Test Flow</h4>
        <ol className="text-sm text-amber-800 space-y-2">
          <li className="flex gap-3">
            <span className="flex-shrink-0 w-5 h-5 rounded-full bg-amber-200 text-amber-800 text-xs font-medium flex items-center justify-center">1</span>
            <span>Click &ldquo;Connect Bank Account&rdquo; to open TrueLayer</span>
          </li>
          <li className="flex gap-3">
            <span className="flex-shrink-0 w-5 h-5 rounded-full bg-amber-200 text-amber-800 text-xs font-medium flex items-center justify-center">2</span>
            <span>Select a sandbox bank (e.g., &ldquo;Mock UK Bank&rdquo;)</span>
          </li>
          <li className="flex gap-3">
            <span className="flex-shrink-0 w-5 h-5 rounded-full bg-amber-200 text-amber-800 text-xs font-medium flex items-center justify-center">3</span>
            <span>Use test credentials: username <code className="bg-amber-100 px-1.5 py-0.5 rounded">john</code>, password <code className="bg-amber-100 px-1.5 py-0.5 rounded">doe</code></span>
          </li>
          <li className="flex gap-3">
            <span className="flex-shrink-0 w-5 h-5 rounded-full bg-amber-200 text-amber-800 text-xs font-medium flex items-center justify-center">4</span>
            <span>Grant consent for accounts, balance, and transactions</span>
          </li>
          <li className="flex gap-3">
            <span className="flex-shrink-0 w-5 h-5 rounded-full bg-amber-200 text-amber-800 text-xs font-medium flex items-center justify-center">5</span>
            <span>Return here and check status (auto-refreshes)</span>
          </li>
        </ol>
      </div>
    </div>
  );
}
