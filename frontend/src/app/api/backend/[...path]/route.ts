import { NextRequest, NextResponse } from "next/server";

export const runtime = "nodejs";

const SESSION_COOKIES = ["session", "refresh_token"] as const;
const FORWARDED_HEADERS = ["accept", "content-type", "if-match", "if-none-match", "idempotency-key"];
const ALLOWED_METHODS = new Set(["GET", "POST", "PUT", "PATCH", "DELETE"]);

type RouteContext = { params: Promise<{ path: string[] }> };

async function forward(request: NextRequest, context: RouteContext) {
  const backendUrl = process.env.BACKEND_URL;
  if (!backendUrl) return NextResponse.json({ error: "Backend API belum dikonfigurasi." }, { status: 503 });
  let backendOrigin: URL;
  try {
    backendOrigin = new URL(backendUrl);
  } catch {
    return NextResponse.json({ error: "Konfigurasi Backend API tidak valid." }, { status: 503 });
  }
  if (backendOrigin.protocol !== "https:" && !(process.env.NODE_ENV !== "production" && backendOrigin.hostname === "localhost")) {
    return NextResponse.json({ error: "Backend API harus menggunakan HTTPS." }, { status: 503 });
  }
  if (!ALLOWED_METHODS.has(request.method)) {
    return NextResponse.json({ error: "Method tidak diizinkan." }, { status: 405, headers: { Allow: "GET, POST, PUT, PATCH, DELETE" } });
  }
  if (request.method !== "GET" && request.method !== "HEAD") {
    const origin = request.headers.get("origin");
    if (origin && origin !== new URL(request.url).origin) {
      return NextResponse.json({ error: "Origin tidak diizinkan." }, { status: 403 });
    }
  }

  const { path } = await context.params;
  if (!path?.length || path.some((segment) => segment === "." || segment === ".." || segment.includes("/"))) {
    return NextResponse.json({ error: "Rute tidak valid." }, { status: 400 });
  }
  if (path[0] === "auth" && ["exchange", "register-citizen"].includes(path[1] ?? "")) {
    return NextResponse.json({ error: "Rute tidak tersedia melalui browser." }, { status: 404 });
  }

  const target = new URL(path.map(encodeURIComponent).join("/"), `${backendOrigin.toString().replace(/\/$/, "")}/`);
  target.search = new URL(request.url).search;

  const headers = new Headers();
  for (const name of FORWARDED_HEADERS) {
    const value = request.headers.get(name);
    if (value) headers.set(name, value);
  }
  const cookieHeader = SESSION_COOKIES.map((name) => {
    const value = request.cookies.get(name)?.value;
    return value ? `${name}=${value}` : "";
  }).filter(Boolean).join("; ");
  if (cookieHeader) headers.set("Cookie", cookieHeader);

  try {
    const upstream = await fetch(target, {
      method: request.method,
      headers,
      ...(request.method === "GET" ? {} : { body: await request.arrayBuffer() }),
      cache: "no-store",
      redirect: "manual",
      signal: AbortSignal.timeout(20000),
    });
    const responseHeaders = new Headers();
    for (const name of ["content-type", "cache-control", "content-disposition", "x-content-type-options", "etag", "last-modified"]) {
      const value = upstream.headers.get(name);
      if (value) responseHeaders.set(name, value);
    }
    responseHeaders.set("Cache-Control", "no-store");
    const response = new NextResponse(upstream.body, { status: upstream.status, headers: responseHeaders });
    const setCookieLines = upstream.headers.getSetCookie?.() ?? [];
    for (const line of setCookieLines) {
      const [pair, ...attributes] = line.split(";");
      const separator = pair.indexOf("=");
      if (separator < 1) continue;
      const name = pair.slice(0, separator).trim();
      if (!(SESSION_COOKIES as readonly string[]).includes(name)) continue;
      const maxAgeAttribute = attributes.find((attribute) => /^\s*max-age=/i.test(attribute));
      const parsedMaxAge = maxAgeAttribute ? Number(maxAgeAttribute.split("=")[1]) : undefined;
      response.cookies.set(name, pair.slice(separator + 1).trim(), {
        httpOnly: true,
        secure: process.env.NODE_ENV === "production",
        sameSite: "lax",
        path: "/",
        ...(Number.isFinite(parsedMaxAge) ? { maxAge: parsedMaxAge } : {}),
      });
    }
    return response;
  } catch {
    return NextResponse.json({ error: "Layanan API belum dapat dihubungi." }, { status: 502, headers: { "Cache-Control": "no-store" } });
  }
}

export const GET = forward;
export const POST = forward;
export const PUT = forward;
export const PATCH = forward;
export const DELETE = forward;
