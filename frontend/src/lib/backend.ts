import { cookies } from "next/headers";

export const SESSION_COOKIE = "session";

export type BackendResponse<T> =
  | { ok: true; status: number; data: T }
  | { ok: false; status: number; error: string };

export function backendBaseUrl(): string | null {
  const value = process.env.BACKEND_URL?.trim();
  if (!value) return null;
  try {
    const url = new URL(value);
    const isLocalDevelopment = process.env.NODE_ENV !== "production" && url.hostname === "localhost";
    if (url.protocol !== "https:" && !isLocalDevelopment) return null;
    return url.toString().replace(/\/$/, "");
  } catch {
    return null;
  }
}

export async function backendFetch<T>(path: string, init?: RequestInit): Promise<BackendResponse<T>> {
  const base = backendBaseUrl();
  if (!base) return { ok: false, status: 503, error: "backend_not_configured" };

  const cookieStore = await cookies();
  const session = cookieStore.get(SESSION_COOKIE)?.value;
  const headers = new Headers(init?.headers);
  headers.set("accept", "application/json");
  if (session) headers.set("cookie", `${SESSION_COOKIE}=${session}`);

  try {
    const response = await fetch(`${base}/${path.replace(/^\//, "")}`, {
      ...init,
      headers,
      cache: "no-store",
      signal: AbortSignal.timeout(10000),
    });
    const text = await response.text();
    let body: unknown = null;
    if (text) {
      try {
        body = JSON.parse(text);
      } catch {
        body = null;
      }
    }
    if (!response.ok) {
      const error = body && typeof body === "object" && "error" in body && typeof body.error === "string"
        ? body.error
        : "request_failed";
      return { ok: false, status: response.status, error };
    }
    return { ok: true, status: response.status, data: body as T };
  } catch {
    return { ok: false, status: 502, error: "backend_unreachable" };
  }
}
