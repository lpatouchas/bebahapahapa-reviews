import { apiBaseUrl } from "@/lib/env";
import { clearSession, readSession } from "@/lib/token";
import type { ErrorResponse, FieldError } from "@/types/api";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly details: FieldError[];

  constructor(status: number, code: string, message: string, details: FieldError[] = []) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
  }

  fieldMessage(field: string): string | undefined {
    return this.details.find((d) => d.field === field)?.message;
  }
}

interface RequestInitJSON extends Omit<RequestInit, "body" | "headers"> {
  json?: unknown;
  headers?: Record<string, string>;
  auth?: boolean;
  query?: Record<string, string | number | boolean | undefined | null>;
}

function buildUrl(path: string, query?: RequestInitJSON["query"]): string {
  const base = apiBaseUrl;
  let url = path.startsWith("/") ? `${base}${path}` : `${base}/${path}`;
  if (query) {
    const params = new URLSearchParams();
    for (const [key, value] of Object.entries(query)) {
      if (value === undefined || value === null || value === "") continue;
      params.set(key, String(value));
    }
    const qs = params.toString();
    if (qs) url += (url.includes("?") ? "&" : "?") + qs;
  }
  return url;
}

async function parseError(response: Response): Promise<ApiError> {
  let payload: Partial<ErrorResponse> | undefined;
  try {
    payload = (await response.json()) as Partial<ErrorResponse>;
  } catch {
    payload = undefined;
  }
  return new ApiError(
    response.status,
    payload?.code ?? "UNKNOWN",
    payload?.message ?? response.statusText ?? "Request failed",
    payload?.details ?? [],
  );
}

export async function apiFetch<T = unknown>(
  path: string,
  init: RequestInitJSON = {},
): Promise<T> {
  const { json, query, auth = true, headers = {}, ...rest } = init;

  const finalHeaders: Record<string, string> = {
    Accept: "application/json",
    ...headers,
  };

  if (json !== undefined) {
    finalHeaders["Content-Type"] = "application/json";
  }

  if (auth) {
    const session = readSession();
    if (session) {
      finalHeaders.Authorization = `Bearer ${session.accessToken}`;
    }
  }

  const response = await fetch(buildUrl(path, query), {
    ...rest,
    headers: finalHeaders,
    body: json !== undefined ? JSON.stringify(json) : undefined,
  });

  if (response.status === 401 && auth) {
    clearSession();
  }

  if (!response.ok) {
    throw await parseError(response);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  const contentType = response.headers.get("content-type") ?? "";
  if (!contentType.includes("application/json")) {
    return undefined as T;
  }
  return (await response.json()) as T;
}
