"use client";

import { useState, useEffect, Suspense } from "react";
import { useSearchParams } from "next/navigation";
import { AuditTimeline } from "@/components/AuditTimeline";
import { ExportButtons } from "@/components/ExportButtons";
import { getLastCorrelationId, setLastCorrelationId } from "@/lib/storage";
import { FileText, Search } from "lucide-react";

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
    <div className="space-y-6 max-w-4xl">
      {/* Page Header */}
      <div>
        <h1 className="text-2xl font-semibold text-neutral-900">Audit Trail</h1>
        <p className="text-neutral-500 mt-1">
          View complete event timeline with tamper-evident hash chain
        </p>
      </div>

      {/* Info Banner */}
      <div className="bg-white border border-neutral-200 rounded-2xl p-5">
        <div className="flex items-start gap-4">
          <div className="w-10 h-10 rounded-xl bg-neutral-100 flex items-center justify-center flex-shrink-0">
            <FileText className="h-5 w-5 text-neutral-700" />
          </div>
          <div>
            <p className="font-medium text-neutral-900">Immutable Audit Log</p>
            <p className="text-sm text-neutral-500 mt-1">
              Every action is logged with a cryptographic hash chain. Events
              cannot be modified or deleted without detection.
            </p>
          </div>
        </div>
      </div>

      {/* Search and Export */}
      <div className="card">
        <div className="card-content p-5">
          <div className="flex flex-col sm:flex-row gap-4 items-start sm:items-end justify-between">
            <div className="flex-1 w-full sm:max-w-md">
              <label className="label mb-2 block">Correlation ID</label>
              <div className="relative">
                <Search className="absolute left-4 top-1/2 -translate-y-1/2 h-4 w-4 text-neutral-400" />
                <input
                  type="text"
                  value={correlationId}
                  onChange={(e) => handleCorrelationIdChange(e.target.value)}
                  className="input pl-11"
                  placeholder="corr_19bf5dbf035_e23b964fd9ca"
                />
              </div>
            </div>
            <ExportButtons correlationId={correlationId || null} />
          </div>
        </div>
      </div>

      {/* Timeline */}
      <div className="card">
        <div className="card-header border-b border-neutral-100">
          <div className="flex items-center justify-between">
            <h2 className="card-title">Event Timeline</h2>
            {correlationId && (
              <code className="text-xs font-mono bg-neutral-100 text-neutral-600 px-3 py-1.5 rounded-lg">
                {correlationId.length > 30
                  ? `${correlationId.slice(0, 15)}...${correlationId.slice(-10)}`
                  : correlationId}
              </code>
            )}
          </div>
        </div>
        <div className="card-content">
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
