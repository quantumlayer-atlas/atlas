const STORAGE_KEYS = {
  CUSTOMER_REF: "atlas_customer_ref",
  LAST_CORRELATION_ID: "atlas_last_correlation_id",
  HUMAN_ID: "atlas_human_id",
} as const;

const DEFAULT_CUSTOMER_REF = "cust_demo_001";
const DEFAULT_HUMAN_ID = "rm_demo_01";

export function getCustomerRef(): string {
  if (typeof window === "undefined") return DEFAULT_CUSTOMER_REF;
  return localStorage.getItem(STORAGE_KEYS.CUSTOMER_REF) || DEFAULT_CUSTOMER_REF;
}

export function setCustomerRef(value: string): void {
  if (typeof window === "undefined") return;
  localStorage.setItem(STORAGE_KEYS.CUSTOMER_REF, value);
}

export function getLastCorrelationId(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem(STORAGE_KEYS.LAST_CORRELATION_ID);
}

export function setLastCorrelationId(value: string): void {
  if (typeof window === "undefined") return;
  localStorage.setItem(STORAGE_KEYS.LAST_CORRELATION_ID, value);
}

export function getHumanId(): string {
  if (typeof window === "undefined") return DEFAULT_HUMAN_ID;
  return localStorage.getItem(STORAGE_KEYS.HUMAN_ID) || DEFAULT_HUMAN_ID;
}

export function setHumanId(value: string): void {
  if (typeof window === "undefined") return;
  localStorage.setItem(STORAGE_KEYS.HUMAN_ID, value);
}
