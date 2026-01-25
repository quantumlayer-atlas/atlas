"use client";

import { useQuery } from "@tanstack/react-query";
import { auditEvents } from "@/lib/api";
import type { AuditEvent } from "@/lib/types";
import { formatTimestamp } from "@/lib/utils";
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
  INTENT_CLASSIFIED: <CheckCircle2 className="h-4 w-4 text-green-500" />,
  DECISION_MADE: <AlertTriangle className="h-4 w-4 text-amber-500" />,
  HUMAN_APPROVAL_REQUESTED: <UserCheck className="h-4 w-4 text-purple-500" />,
  HUMAN_DECISION_RECEIVED: <UserCheck className="h-4 w-4 text-green-600" />,
  VEIL_TRANSFORMATION_APPLIED: <AlertTriangle className="h-4 w-4 text-amber-600" />,
  ACTION_EXECUTED: <Send className="h-4 w-4 text-green-600" />,
  ACTION_FAILED: <XCircle className="h-4 w-4 text-red-500" />,
  RESPONSE_SENT: <Send className="h-4 w-4 text-blue-600" />,
  TRUELAYER_CONNECTED: <Building2 className="h-4 w-4 text-green-500" />,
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
    <FileText className="h-4 w-4 text-neutral-400" />
  );
  const label = eventLabels[event.event_type] || event.event_type;

  return (
    <div className="relative flex gap-4">
      {/* Timeline line */}
      {!isLast && (
        <div className="absolute left-[17px] top-10 bottom-0 w-px bg-neutral-200" />
      )}

      {/* Icon */}
      <div className="flex-shrink-0 w-9 h-9 rounded-full bg-white border-2 border-neutral-200 flex items-center justify-center z-10">
        {icon}
      </div>

      {/* Content */}
      <div className="flex-1 pb-6">
        <div className="flex items-start justify-between gap-2">
          <div>
            <p className="font-medium text-sm text-neutral-900">{label}</p>
            <p className="text-xs text-neutral-500 mt-0.5">
              {formatTimestamp(event.timestamp)}
            </p>
          </div>
          {event.payload && Object.keys(event.payload).length > 0 && (
            <button
              onClick={() => setExpanded(!expanded)}
              className="p-1.5 hover:bg-neutral-100 rounded-lg text-neutral-400 transition-colors"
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
            <span className="badge text-xs bg-purple-100 text-purple-700">
              Human: {event.human_id}
            </span>
          )}
          {event.hash && (
            <span className="badge text-xs bg-green-100 text-green-700 font-mono">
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
        <Loader2 className="h-6 w-6 animate-spin text-neutral-400" />
      </div>
    );
  }

  if (isError) {
    return (
      <div className="p-5 bg-red-50 border border-red-200 rounded-xl">
        <p className="text-sm text-red-700 font-medium">
          Failed to load audit events
        </p>
        <p className="text-sm text-red-600 mt-1">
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

  return (
    <div className="space-y-2">
      <div className="text-sm text-neutral-500 mb-5">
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
