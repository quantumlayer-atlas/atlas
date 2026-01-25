"use client";

import { useState } from "react";
import { getAuditExportUrl } from "@/lib/api";
import { Download, FileJson, FileSpreadsheet, Loader2 } from "lucide-react";

interface ExportButtonsProps {
  correlationId: string | null;
}

export function ExportButtons({ correlationId }: ExportButtonsProps) {
  const [exporting, setExporting] = useState<"json" | "csv" | null>(null);

  const handleExport = async (format: "json" | "csv") => {
    if (!correlationId) return;

    setExporting(format);

    try {
      const url = getAuditExportUrl(format, correlationId);

      // Open in new tab to trigger download
      window.open(url, "_blank");
    } finally {
      // Small delay before resetting state to show feedback
      setTimeout(() => setExporting(null), 500);
    }
  };

  const disabled = !correlationId;

  return (
    <div className="flex items-center gap-2">
      <span className="text-sm text-neutral-500 mr-2">Export:</span>
      <button
        onClick={() => handleExport("json")}
        disabled={disabled || exporting !== null}
        className="btn-outline btn-sm flex items-center gap-2"
        title="Export as JSON"
      >
        {exporting === "json" ? (
          <Loader2 className="h-4 w-4 animate-spin" />
        ) : (
          <FileJson className="h-4 w-4" />
        )}
        JSON
      </button>
      <button
        onClick={() => handleExport("csv")}
        disabled={disabled || exporting !== null}
        className="btn-outline btn-sm flex items-center gap-2"
        title="Export as CSV"
      >
        {exporting === "csv" ? (
          <Loader2 className="h-4 w-4 animate-spin" />
        ) : (
          <FileSpreadsheet className="h-4 w-4" />
        )}
        CSV
      </button>
    </div>
  );
}
