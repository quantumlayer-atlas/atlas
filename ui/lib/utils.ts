import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatTimestamp(timestamp: string): string {
  const date = new Date(timestamp);
  return date.toLocaleString("en-GB", {
    day: "2-digit",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

export function formatRelativeTime(timestamp: string): string {
  const now = new Date();
  const date = new Date(timestamp);
  const diffMs = now.getTime() - date.getTime();
  const diffSec = Math.floor(diffMs / 1000);

  if (diffSec < 60) return `${diffSec}s ago`;
  if (diffSec < 3600) return `${Math.floor(diffSec / 60)}m ago`;
  if (diffSec < 86400) return `${Math.floor(diffSec / 3600)}h ago`;
  return `${Math.floor(diffSec / 86400)}d ago`;
}

export function truncateCorrelationId(id: string): string {
  if (id.length <= 20) return id;
  return `${id.slice(0, 12)}...${id.slice(-6)}`;
}

export function getRiskColor(risk: string): string {
  switch (risk) {
    case "LOW":
      return "text-green-600 bg-green-50 border-green-200";
    case "MEDIUM":
      return "text-amber-600 bg-amber-50 border-amber-200";
    case "HIGH":
      return "text-red-600 bg-red-50 border-red-200";
    default:
      return "text-gray-600 bg-gray-50 border-gray-200";
  }
}

export function getOutcomeColor(outcome: string): string {
  switch (outcome) {
    case "ALLOW":
      return "text-green-600";
    case "ALLOW_WITH_OBLIGATIONS":
      return "text-amber-600";
    case "REQUIRE_HUMAN":
      return "text-blue-600";
    case "DENY":
      return "text-red-600";
    default:
      return "text-gray-600";
  }
}

export function getStatusColor(status: string): string {
  switch (status) {
    case "COMPLETED":
      return "text-green-600 bg-green-50";
    case "PENDING_HUMAN_APPROVAL":
    case "PENDING_APPROVAL":
      return "text-blue-600 bg-blue-50";
    case "DENIED":
    case "FAILED":
      return "text-red-600 bg-red-50";
    default:
      return "text-gray-600 bg-gray-50";
  }
}

export function getProviderLabel(provider: string): string {
  switch (provider) {
    case "ollama":
      return "Sovereign (Ollama)";
    case "openai":
      return "Commercial (OpenAI)";
    case "azure_openai":
      return "Enterprise (Azure)";
    case "anthropic":
      return "Commercial (Anthropic)";
    default:
      return provider;
  }
}

export function getProviderMode(provider?: string): "sovereign" | "commercial" | "disabled" {
  if (!provider) return "disabled";
  if (provider === "ollama") return "sovereign";
  return "commercial";
}

// Short provider category label (On-Prem vs Cloud)
export function getProviderCategory(provider?: string): "On-Prem" | "Cloud" | "Off" {
  if (!provider) return "Off";
  if (provider === "ollama") return "On-Prem";
  return "Cloud";
}

// Format model name to be shorter/cleaner
export function formatModelName(model?: string): string {
  if (!model) return "";
  // Truncate long model names
  if (model.length > 20) {
    return model.slice(0, 17) + "...";
  }
  return model;
}

// Get AI effective source display label
export function getAISourceLabel(source?: string): string {
  switch (source) {
    case "global":
      return "Inherited from Global";
    case "header":
      return "Per-Request Override";
    default:
      return source || "Unknown";
  }
}

export function downloadFile(content: string, filename: string, type: string): void {
  const blob = new Blob([content], { type });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
}
