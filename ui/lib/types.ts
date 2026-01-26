// API Types derived from OpenAPI spec

export type RiskLevel = "LOW" | "MEDIUM" | "HIGH";
export type PolicyOutcome = "ALLOW" | "ALLOW_WITH_OBLIGATIONS" | "REQUIRE_HUMAN" | "DENY";
export type RequestStatus = "COMPLETED" | "PENDING_HUMAN_APPROVAL" | "DENIED" | "FAILED";
export type AgentInputType = "BALANCE_CHECK" | "TRANSACTIONS" | "PAYMENT_INIT";
export type HumanDecisionType = "APPROVE" | "REJECT";
export type ResultType = "BALANCE" | "TRANSACTIONS_SUMMARY" | "PAYMENT";
export type AIProvider = "ollama" | "openai" | "azure_openai" | "anthropic";

export interface HealthResponse {
  status: "ok";
  instance_id: string;
}

export interface ReadyResponse {
  status: "ready";
  checks: Record<string, string>;
}

export interface InputParams {
  amount_gbp?: number;
  currency?: string;
  to_account_hint?: string;
  days?: number;
}

export interface AgentInput {
  type: AgentInputType;
  params?: InputParams;
}

export interface AgentRequest {
  agent_id: string;
  customer_ref: string;
  request_id?: string;
  input: AgentInput;
}

export interface Decision {
  risk: RiskLevel;
  policy_outcome: PolicyOutcome;
  obligations?: string[];
  reason?: string;
}

export interface Result {
  type: ResultType;
  data: Record<string, unknown>;
}

export interface NextActions {
  human_approval_url?: string;
  poll_url?: string;
}

export interface ErrorInfo {
  code: string;
  message: string;
  correlation_id?: string;
}

export interface DataSource {
  provider: string;
  environment: string;
  label: string;
}

export interface AgentResponse {
  correlation_id: string;
  status: RequestStatus;
  decision?: Decision;
  result?: Result;
  data_source?: DataSource;
  next?: NextActions;
  error?: ErrorInfo;
}

export interface PendingRequestSummary {
  correlation_id: string;
  agent_id: string;
  customer_ref: string;
  input_type: AgentInputType;
  params?: InputParams;
  risk_level: RiskLevel;
  status: string;
  created_at: string;
  expires_at?: string;
}

export interface PendingRequestsResponse {
  requests: PendingRequestSummary[];
  total: number;
}

export interface TimelineEvent {
  event: string;
  timestamp: string;
  data?: Record<string, unknown>;
}

export interface AIBriefMeta {
  provider: AIProvider;
  model: string;
  latency_ms: number;
  disabled_reason?: "AI_DISABLED" | "AI_ERROR";
}

export interface RecordedHumanDecision {
  decision: HumanDecisionType;
  human_id: string;
  reason?: string;
  timestamp: string;
}

export interface HumanApprovalDetails {
  correlation_id: string;
  agent_id: string;
  customer_ref: string;
  action: AgentInputType;
  params?: InputParams;
  status: string;
  risk_level: RiskLevel;
  risk_factors?: string[];
  ai_brief?: string;
  ai_brief_meta?: AIBriefMeta;
  created_at: string;
  expires_at?: string;
  timeline?: TimelineEvent[];
  human_decision?: RecordedHumanDecision;
  result?: Result;
}

export interface HumanDecisionRequest {
  decision: HumanDecisionType;
  human_id: string;
  reason?: string;
}

export interface HumanDecisionResponse {
  correlation_id: string;
  status: "DECISION_RECORDED";
  decision: HumanDecisionType;
  user_id: string;
  next_state: string;
}

export interface AuditEvent {
  event_id: string;
  correlation_id: string;
  timestamp: string;
  event_type: string;
  agent_id?: string;
  customer_ref?: string;
  human_id?: string;
  payload?: AuditEventPayload;
  prev_hash?: string;
  hash?: string;
}

// Typed audit event payload for AI-related fields
export interface AuditEventPayload {
  ai_global_enabled?: boolean;
  ai_effective_enabled?: boolean;
  ai_effective_source?: "global" | "header" | string;
  ai_brief_meta?: AIBriefMeta;
  // Allow other fields
  [key: string]: unknown;
}

export interface AuditEventsResponse {
  events: AuditEvent[];
  total: number;
}

export interface AuditExportMetadata {
  generated_at: string;
  generated_by: string;
  filter: Record<string, unknown>;
  total_events: number;
  format_version: string;
}

export interface AuditExportResponse {
  export_metadata: AuditExportMetadata;
  events: AuditEvent[];
}

export interface TrueLayerStatusResponse {
  customer_ref: string;
  status: "CONNECTED" | "NOT_CONNECTED" | "EXPIRED";
  use_truelayer: boolean;
  bank_provider: string;
  bank_environment: string;
  mode: "real" | "mock";
  mode_label: string;
  connected_at?: string;
  expires_at?: string;
  scopes?: string[];
  provider?: string;
  connect_url?: string;
  message?: string;
  instance_id: string;
}

export interface ErrorResponse {
  error: ErrorInfo;
}

// AI Assist admin types
export interface AIModeRequest {
  enabled: boolean;
}

export interface AIModeResponse {
  enabled: boolean;
  provider: string;
  model: string;
  mode_label: string;
  instance_id: string;
}

// UI-specific types
export interface DemoState {
  customerRef: string;
  lastCorrelationId: string | null;
  lastResponse: AgentResponse | null;
}
