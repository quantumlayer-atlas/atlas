"use client";

import { useQuery } from "@tanstack/react-query";
import { auditEvents } from "@/lib/api";
import type { AuditEvent } from "@/lib/types";
import { formatTimestamp, getAISourceLabel } from "@/lib/utils";
import {
  Loader2,
  FileText,
  CheckCircle2,
  AlertTriangle,
  UserCheck,
  Cpu,
  Send,
  XCircle,
  ChevronDown,
  ChevronRight,
  Building2,
} from "lucide-react";
import { useState } from "react";

const eventIcons: Record<string, React.ReactNode> = {
  REQUEST_RECEIVED: <FileText className="h-4 w-4 text-blue-500" />,
  INTENT_CLASSIFIED: <CheckCircle2 className="h-4 w-4 text-teal" />,
  DECISION_MADE: <AlertTriangle className="h-4 w-4 text-amber" />,
  HUMAN_APPROVAL_REQUESTED: <UserCheck className="h-4 w-4 text-purple-500" />,
  HUMAN_DECISION_RECEIVED: <UserCheck className="h-4 w-4 text-teal" />,
  VEIL_TRANSFORMATION_APPLIED: <AlertTriangle className="h-4 w-4 text-amber" />,
  ACTION_EXECUTED: <Send className="h-4 w-4 text-teal" />,
  ACTION_FAILED: <XCircle className="h-4 w-4 text-coral" />,
  RESPONSE_SENT: <Send className="h-4 w-4 text-blue-500" />,
  TRUELAYER_CONNECTED: <Building2 className="h-4 w-4 text-teal" />,
  AIASSIST_APPROVAL_BRIEF_CREATED: <Cpu className="h-4 w-4 text-purple-500" />,
};

const eventLabels: Record<string, string> = {
  REQUEST_RECEIVED: "Request Received",
  INTENT_CLASSIFIED: "Intent Classified",
  DECISION_MADE: "Policy Decision",
  HUMAN_APPROVAL_REQUESTED: "Human Approval Requested",
  HUMAN_DECISION_RECEIVED: "Human Decision Received",
  VEIL_TRANSFORMATION_APPLIED: "VEIL Applied",
  ACTION_EXECUTED: "Action Executed",
  ACTION_FAILED: "Action Failed",
  RESPONSE_SENT: "Response Sent",
  TRUELAYER_CONNECTED: "TrueLayer Connected",
  AIASSIST_APPROVAL_BRIEF_CREATED: "AI Brief Created",
};

interface TimelineItemProps {
  event: AuditEvent;
  isLast: boolean;
}

function TimelineItem({ event, isLast }: TimelineItemProps) {
  const [expanded, setExpanded] = useState(false);

  const icon = eventIcons[event.event_type] || (
    <FileText className="h-4 w-4 text-muted" />
  );
  const label = eventLabels[event.event_type] || event.event_type;

  // Extract AI info from payload
  const aiEffective = event.payload?.ai_effective_enabled;
  const aiSource = event.payload?.ai_effective_source;
  const hasAiInfo = aiEffective !== undefined;

  return (
    <div className="relative flex gap-4">
      {/* Timeline line */}
      {!isLast && (
        <div className="absolute left-[17px] top-10 bottom-0 w-px bg-border" />
      )}

      {/* Icon */}
      <div className="flex-shrink-0 w-9 h-9 rounded-full bg-surface border-2 border-border flex items-center justify-center z-10">
        {icon}
      </div>

      {/* Content */}
      <div className="flex-1 pb-6">
        <div className="flex items-start justify-between gap-2">
          <div className="flex-1">
            <div className="flex items-center gap-2">
              <p className="font-medium text-sm text-foreground">{label}</p>
              {/* AI Badge */}
              {hasAiInfo && (
                <span
                  className={`inline-flex items-center gap-1 px-1.5 py-0.5 rounded text-[10px] font-medium ${
                    aiEffective
                      ? "bg-purple-500/10 text-purple-600 dark:text-purple-400 border border-purple-500/20"
                      : "bg-surface-alt text-muted border border-border"
                  }`}
                  title={aiSource ? `Source: ${getAISourceLabel(aiSource)}` : undefined}
                >
                  <Cpu className="h-2.5 w-2.5" />
                  {aiEffective ? "AI ON" : "AI OFF"}
                </span>
              )}
            </div>
            <p className="text-xs text-muted mt-0.5">
              {formatTimestamp(event.timestamp)}
              {aiSource && hasAiInfo && (
                <span className="ml-2 text-[10px]">
                  (source: {aiSource})
                </span>
              )}
            </p>
          </div>
          {event.payload && Object.keys(event.payload).length > 0 && (
            <button
              onClick={() => setExpanded(!expanded)}
              className="p-1.5 hover:bg-surface-alt rounded-lg text-muted transition-colors"
            >
              {expanded ? (
                <ChevronDown className="h-4 w-4" />
              ) : (
                <ChevronRight className="h-4 w-4" />
              )}
            </button>
          )}
        </div>

        {/* Quick info */}
        <div className="flex flex-wrap gap-2 mt-2">
          {event.agent_id && (
            <span className="badge-secondary text-xs">
              Agent: {event.agent_id}
            </span>
          )}
          {event.human_id && (
            <span className="badge text-xs bg-purple-500/10 text-purple-600 dark:text-purple-400">
              Human: {event.human_id}
            </span>
          )}
          {event.hash && (
            <span className="badge text-xs bg-teal/10 text-teal font-mono">
              #{event.hash.slice(0, 8)}
            </span>
          )}
        </div>

        {/* Expanded payload */}
        {expanded && event.payload && (
          <div className="mt-3">
            <pre className="json-viewer max-h-60">
              {JSON.stringify(event.payload, null, 2)}
            </pre>
          </div>
        )}
      </div>
    </div>
  );
}

interface AuditTimelineProps {
  correlationId: string | null;
}

export function AuditTimeline({ correlationId }: AuditTimelineProps) {
  const { data, isLoading, isError, error } = useQuery({
    queryKey: ["audit-events", correlationId],
    queryFn: () => auditEvents(correlationId || undefined),
    enabled: !!correlationId,
    refetchInterval: 5000,
  });

  if (!correlationId) {
    return (
      <div className="empty-state">
        <FileText className="empty-state-icon" />
        <p className="empty-state-title">No correlation ID selected</p>
        <p className="empty-state-description">
          Enter a correlation ID to view its audit trail
        </p>
      </div>
    );
  }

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
          Failed to load audit events
        </p>
        <p className="text-sm text-coral/80 mt-1">
          {error instanceof Error ? error.message : "Unknown error"}
        </p>
      </div>
    );
  }

  const events = data?.events || [];

  if (events.length === 0) {
    return (
      <div className="empty-state">
        <FileText className="empty-state-icon" />
        <p className="empty-state-title">No events found</p>
        <p className="empty-state-description">
          No audit events for this correlation ID
        </p>
      </div>
    );
  }

  // Extract AI summary from events
  const aiInfo = events.reduce(
    (acc, event) => {
      if (event.payload?.ai_effective_enabled !== undefined) {
        acc.hasAiInfo = true;
        acc.aiEffective = event.payload.ai_effective_enabled as boolean;
        acc.aiSource = event.payload.ai_effective_source as string;
      }
      return acc;
    },
    { hasAiInfo: false, aiEffective: false, aiSource: "" }
  );

  return (
    <div className="space-y-4">
      {/* AI Summary Strip */}
      {aiInfo.hasAiInfo && (
        <div className={`flex items-center gap-3 px-4 py-2.5 rounded-lg ${
          aiInfo.aiEffective
            ? "bg-purple-500/5 border border-purple-500/20"
            : "bg-surface-alt border border-border"
        }`}>
          <Cpu className={`h-4 w-4 ${aiInfo.aiEffective ? "text-purple-500" : "text-muted"}`} />
          <div className="flex items-center gap-2 text-sm">
            <span className={`font-medium ${aiInfo.aiEffective ? "text-purple-600 dark:text-purple-400" : "text-muted"}`}>
              AI Effective in this workflow:
            </span>
            <span className={`font-semibold ${aiInfo.aiEffective ? "text-purple-600 dark:text-purple-400" : "text-foreground"}`}>
              {aiInfo.aiEffective ? "ON" : "OFF"}
            </span>
            {aiInfo.aiSource && (
              <span className="text-xs text-muted">
                (source: {aiInfo.aiSource})
              </span>
            )}
          </div>
        </div>
      )}

      <div className="text-sm text-muted">
        {events.length} event{events.length !== 1 ? "s" : ""} recorded
      </div>
      <div className="pl-1">
        {events.map((event, index) => (
          <TimelineItem
            key={event.event_id || index}
            event={event}
            isLast={index === events.length - 1}
          />
        ))}
      </div>
    </div>
  );
}
