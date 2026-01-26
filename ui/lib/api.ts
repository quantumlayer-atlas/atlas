import type {
  HealthResponse,
  ReadyResponse,
  AgentRequest,
  AgentResponse,
  PendingRequestsResponse,
  HumanApprovalDetails,
  HumanDecisionRequest,
  HumanDecisionResponse,
  AuditEventsResponse,
  AuditExportResponse,
  TrueLayerStatusResponse,
  AIModeResponse,
  AIModeRequest,
  ErrorResponse,
} from "./types";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080";
const API_KEY = process.env.NEXT_PUBLIC_DEMO_API_KEY || "demo_key_12345";

const DEFAULT_TIMEOUT = 10000;

class ApiError extends Error {
  constructor(
    public code: string,
    message: string,
    public correlationId?: string
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function fetchWithTimeout(
  url: string,
  options: RequestInit = {},
  timeout = DEFAULT_TIMEOUT
): Promise<Response> {
  const controller = new AbortController();
  const timeoutId = setTimeout(() => controller.abort(), timeout);

  try {
    const response = await fetch(url, {
      ...options,
      signal: controller.signal,
    });
    return response;
  } finally {
    clearTimeout(timeoutId);
  }
}

async function handleResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    let errorData: ErrorResponse | null = null;
    try {
      errorData = await response.json();
    } catch {
      // Response body is not JSON
    }

    if (errorData?.error) {
      throw new ApiError(
        errorData.error.code,
        errorData.error.message,
        errorData.error.correlation_id
      );
    }

    throw new ApiError(
      `HTTP_${response.status}`,
      `Request failed with status ${response.status}`
    );
  }

  return response.json();
}

// Health endpoints
export async function health(): Promise<HealthResponse> {
  const response = await fetchWithTimeout(`${API_BASE_URL}/health`);
  return handleResponse<HealthResponse>(response);
}

export async function ready(): Promise<ReadyResponse> {
  const response = await fetchWithTimeout(`${API_BASE_URL}/ready`);
  return handleResponse<ReadyResponse>(response);
}

// AI Override type for per-request AI assist control
export type AIOverride = "inherit" | "on" | "off";

// Agent endpoints
export async function agentRequest(
  request: AgentRequest,
  aiOverride?: AIOverride
): Promise<AgentResponse> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    "X-API-Key": API_KEY,
  };

  // Add per-request AI override header if specified
  if (aiOverride && aiOverride !== "inherit") {
    headers["X-ATLAS-AI"] = aiOverride;
  }

  const response = await fetchWithTimeout(
    `${API_BASE_URL}/v1/agent/request`,
    {
      method: "POST",
      headers,
      body: JSON.stringify(request),
    },
    30000 // Longer timeout for agent requests
  );
  return handleResponse<AgentResponse>(response);
}

// Human approval endpoints
export async function listApprovals(): Promise<PendingRequestsResponse> {
  const response = await fetchWithTimeout(`${API_BASE_URL}/v1/human/requests`);
  return handleResponse<PendingRequestsResponse>(response);
}

export async function getApproval(correlationId: string): Promise<HumanApprovalDetails> {
  const response = await fetchWithTimeout(
    `${API_BASE_URL}/v1/human/requests/${encodeURIComponent(correlationId)}`
  );
  return handleResponse<HumanApprovalDetails>(response);
}

export async function decideApproval(
  correlationId: string,
  decision: HumanDecisionRequest
): Promise<HumanDecisionResponse> {
  const response = await fetchWithTimeout(
    `${API_BASE_URL}/v1/human/requests/${encodeURIComponent(correlationId)}/decision`,
    {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(decision),
    }
  );
  return handleResponse<HumanDecisionResponse>(response);
}

// Audit endpoints
export async function auditEvents(
  correlationId?: string,
  agentId?: string,
  customerRef?: string
): Promise<AuditEventsResponse> {
  const params = new URLSearchParams();
  if (correlationId) params.set("correlation_id", correlationId);
  if (agentId) params.set("agent_id", agentId);
  if (customerRef) params.set("customer_ref", customerRef);

  const url = `${API_BASE_URL}/v1/audit/events${params.toString() ? `?${params}` : ""}`;
  const response = await fetchWithTimeout(url);
  return handleResponse<AuditEventsResponse>(response);
}

export async function auditExport(
  format: "json" | "csv",
  correlationId?: string
): Promise<AuditExportResponse | string> {
  const params = new URLSearchParams();
  params.set("format", format);
  if (correlationId) params.set("correlation_id", correlationId);

  const response = await fetchWithTimeout(
    `${API_BASE_URL}/v1/audit/export?${params}`
  );

  if (format === "csv") {
    return response.text();
  }

  return handleResponse<AuditExportResponse>(response);
}

export function getAuditExportUrl(format: "json" | "csv", correlationId?: string): string {
  const params = new URLSearchParams();
  params.set("format", format);
  if (correlationId) params.set("correlation_id", correlationId);
  return `${API_BASE_URL}/v1/audit/export?${params}`;
}

// TrueLayer endpoints
export async function truelayerStatus(customerRef: string): Promise<TrueLayerStatusResponse> {
  const response = await fetchWithTimeout(
    `${API_BASE_URL}/v1/truelayer/status?customer_ref=${encodeURIComponent(customerRef)}`
  );
  return handleResponse<TrueLayerStatusResponse>(response);
}

export function getTrueLayerAuthUrl(customerRef: string): string {
  return `${API_BASE_URL}/v1/truelayer/auth/start?customer_ref=${encodeURIComponent(customerRef)}`;
}

// Admin endpoints
export async function getAIMode(): Promise<AIModeResponse> {
  const response = await fetchWithTimeout(`${API_BASE_URL}/v1/admin/ai/mode`);
  return handleResponse<AIModeResponse>(response);
}

export async function setAIMode(enabled: boolean): Promise<AIModeResponse> {
  const request: AIModeRequest = { enabled };
  const response = await fetchWithTimeout(
    `${API_BASE_URL}/v1/admin/ai/mode`,
    {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(request),
    }
  );
  return handleResponse<AIModeResponse>(response);
}

export { ApiError };
