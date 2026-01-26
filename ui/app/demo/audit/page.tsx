"use client";

import { useState, useEffect, Suspense } from "react";
import { useSearchParams } from "next/navigation";
import { AuditTimeline } from "@/components/AuditTimeline";
import { ExportButtons } from "@/components/ExportButtons";
import { getLastCorrelationId, setLastCorrelationId } from "@/lib/storage";
import { FileText, Search, Shield } from "lucide-react";

function AuditPageContent() {
  const searchParams = useSearchParams();
  const [correlationId, setCorrelationId] = useState<string>("");

  // Initialize from URL param or localStorage
  useEffect(() => {
    const urlCorrelationId = searchParams.get("correlation_id");
    if (urlCorrelationId) {
      setCorrelationId(urlCorrelationId);
      setLastCorrelationId(urlCorrelationId);
    } else {
      const stored = getLastCorrelationId();
      if (stored) {
        setCorrelationId(stored);
      }
    }
  }, [searchParams]);

  const handleCorrelationIdChange = (value: string) => {
    setCorrelationId(value);
    if (value) {
      setLastCorrelationId(value);
    }
  };

  return (
    <div className="space-y-4 sm:space-y-6 max-w-4xl">
      {/* Page Header */}
      <div>
        <h1 className="text-xl sm:text-2xl font-semibold text-foreground font-display">Audit Trail</h1>
        <p className="text-sm text-muted mt-1 hidden sm:block">
          View complete event timeline with tamper-evident hash chain
        </p>
      </div>

      {/* Info Banner - hidden on mobile */}
      <div className="card p-4 sm:p-5 hidden sm:block">
        <div className="flex items-start gap-4">
          <div className="w-10 h-10 rounded-xl bg-navy/10 dark:bg-navy/30 flex items-center justify-center flex-shrink-0">
            <Shield className="h-5 w-5 text-navy dark:text-white/80" />
          </div>
          <div>
            <p className="font-medium text-foreground">Immutable Audit Log</p>
            <p className="text-sm text-muted mt-1">
              Every action is logged with a cryptographic hash chain. Events
              cannot be modified or deleted without detection.
            </p>
          </div>
        </div>
      </div>

      {/* Search and Export */}
      <div className="card">
        <div className="card-content p-3 sm:p-5">
          <div className="flex flex-col gap-3 sm:gap-4">
            <div className="flex-1 w-full">
              <label className="label mb-2 block text-xs sm:text-sm">Correlation ID</label>
              <div className="relative">
                <Search className="absolute left-3 sm:left-4 top-1/2 -translate-y-1/2 h-4 w-4 text-muted" />
                <input
                  type="text"
                  value={correlationId}
                  onChange={(e) => handleCorrelationIdChange(e.target.value)}
                  className="input pl-9 sm:pl-11 text-sm"
                  placeholder="corr_19bf5dbf..."
                />
              </div>
            </div>
            <div className="flex justify-end">
              <ExportButtons correlationId={correlationId || null} />
            </div>
          </div>
        </div>
      </div>

      {/* Timeline */}
      <div className="card">
        <div className="card-header border-b border-border p-3 sm:p-5 sm:pb-4">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
            <h2 className="card-title text-sm sm:text-base">Event Timeline</h2>
            {correlationId && (
              <code className="text-[10px] sm:text-xs font-mono bg-surface-alt text-muted px-2 sm:px-3 py-1 sm:py-1.5 rounded-lg truncate max-w-[200px] sm:max-w-none">
                {correlationId.length > 20
                  ? `${correlationId.slice(0, 12)}...${correlationId.slice(-8)}`
                  : correlationId}
              </code>
            )}
          </div>
        </div>
        <div className="card-content p-3 sm:p-5 sm:pt-0">
          <AuditTimeline correlationId={correlationId || null} />
        </div>
      </div>
    </div>
  );
}

export default function AuditPage() {
  return (
    <Suspense fallback={<div className="skeleton h-96 w-full" />}>
      <AuditPageContent />
    </Suspense>
  );
}
