import { timingSafeEqual } from "node:crypto";
import { NextRequest, NextResponse } from "next/server";

export const runtime = "nodejs";

const STATE_COOKIE = "jogjakia-oidc-state";
const VERIFIER_COOKIE = "jogjakia-pkce-verifier";
const PROVIDER_COOKIE = "jogjakia-oidc-provider";
const SESSION_COOKIES = new Set(["session", "refresh_token"]);
const MEDIA_TYPE = "application/vnd.api+json";

function isValidCallbackUri(value: string | undefined, origin: string) {
  if (!value) return false;
  try {
    const callback = new URL(value);
    return callback.origin === origin
      && callback.pathname === "/api/auth/callback"
      && callback.search === ""
      && callback.hash === ""
      && (process.env.NODE_ENV !== "production" || callback.protocol === "https:");
  } catch {
    return false;
  }
}

function isSecureBackendUrl(value: string | undefined) {
  if (!value) return false;
  try {
    const backend = new URL(value);
    return backend.protocol === "https:" || (process.env.NODE_ENV !== "production" && backend.hostname === "localhost");
  } catch {
    return false;
  }
}

function matchesState(expected: string | undefined, received: string | null) {
  if (!expected || !received) return false;
  const expectedBytes = Buffer.from(expected);
  const receivedBytes = Buffer.from(received);
  return expectedBytes.length === receivedBytes.length && timingSafeEqual(expectedBytes, receivedBytes);
}

function clearFlowCookies(response: NextResponse) {
  response.cookies.set(STATE_COOKIE, "", { httpOnly: true, secure: process.env.NODE_ENV === "production", sameSite: "lax", path: "/", maxAge: 0 });
  response.cookies.set(VERIFIER_COOKIE, "", { httpOnly: true, secure: process.env.NODE_ENV === "production", sameSite: "lax", path: "/", maxAge: 0 });
  response.cookies.set(PROVIDER_COOKIE, "", { httpOnly: true, secure: process.env.NODE_ENV === "production", sameSite: "lax", path: "/", maxAge: 0 });
}

function getProviderConfig(provider: "asn" | "non-asn") {
  const prefix = provider === "asn" ? "SSO" : "NON_ASN_SSO";
  return {
    issuer: (process.env[`${prefix}_REALM_URL`] ?? (provider === "asn" ? "https://sso.jogjaprov.go.id/realms/satriya" : "")).replace(/\/$/, ""),
    clientId: process.env[`${prefix}_CLIENT_ID`] ?? (provider === "asn" ? "diy-gov" : ""),
    clientSecret: process.env[`${prefix}_CLIENT_SECRET`],
    redirectUri: process.env[`${prefix}_REDIRECT_URI`] ?? "",
    exchangePath: provider === "asn" ? "/auth/exchange" : "/auth/exchange/non-asn",
  };
}

function setBackendSessionCookies(response: NextResponse, setCookieLines: string[]) {
  for (const line of setCookieLines) {
    const [pair, ...attributes] = line.split(";");
    const separator = pair.indexOf("=");
    if (separator < 1) continue;

    const name = pair.slice(0, separator).trim();
    const value = pair.slice(separator + 1).trim();
    if (!SESSION_COOKIES.has(name)) continue;

    const maxAgeAttribute = attributes.find((attribute) => /^\s*max-age=/i.test(attribute));
    const expiresAttribute = attributes.find((attribute) => /^\s*expires=/i.test(attribute));
    const parsedMaxAge = maxAgeAttribute ? Number(maxAgeAttribute.split("=")[1]) : undefined;
    const expiresValue = expiresAttribute?.slice(expiresAttribute.indexOf("=") + 1).trim();
    response.cookies.set(name, value, {
      httpOnly: true,
      secure: process.env.NODE_ENV === "production",
      sameSite: "lax",
      path: "/",
      ...(Number.isFinite(parsedMaxAge) ? { maxAge: parsedMaxAge } : {}),
      ...(expiresValue && Number.isFinite(Date.parse(expiresValue)) ? { expires: new Date(expiresValue) } : {}),
    });
  }
}

export async function GET(request: NextRequest) {
  const { searchParams } = new URL(request.url);
  const ssoError = searchParams.get("error");
  if (ssoError) {
    const response = NextResponse.redirect(new URL("/login?error=denied", request.url));
    clearFlowCookies(response);
    return response;
  }

  const code = searchParams.get("code");
  const returnedState = searchParams.get("state");
  const expectedState = request.cookies.get(STATE_COOKIE)?.value;
  const verifier = request.cookies.get(VERIFIER_COOKIE)?.value;
  const providerValue = request.cookies.get(PROVIDER_COOKIE)?.value;
  const provider = providerValue === "non-asn" ? "non-asn" : providerValue === "asn" ? "asn" : undefined;
  const stateIsValid = matchesState(expectedState, returnedState);
  if (!code || !stateIsValid || !verifier || !provider) {
    const response = NextResponse.redirect(new URL("/login?error=state", request.url));
    clearFlowCookies(response);
    return response;
  }

  const { issuer, clientId, clientSecret, redirectUri, exchangePath } = getProviderConfig(provider);
  const backendUrl = process.env.BACKEND_URL ?? "";
  if (!redirectUri || !backendUrl
    || !issuer || !clientId
    || !isValidCallbackUri(redirectUri, new URL(request.url).origin)
    || !isSecureBackendUrl(backendUrl)) {
    const response = NextResponse.redirect(new URL("/login?error=config", request.url));
    clearFlowCookies(response);
    return response;
  }

  try {
    const tokenBody = new URLSearchParams({
      grant_type: "authorization_code",
      client_id: clientId,
      code,
      redirect_uri: redirectUri,
      code_verifier: verifier,
    });
    if (clientSecret) tokenBody.set("client_secret", clientSecret);

    const tokenResponse = await fetch(`${issuer}/protocol/openid-connect/token`, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded" },
      body: tokenBody,
      cache: "no-store",
      signal: AbortSignal.timeout(15000),
    });
    if (!tokenResponse.ok) throw new Error("token_exchange_failed");
    const tokens: { access_token?: string } = await tokenResponse.json();
    if (!tokens.access_token) throw new Error("missing_access_token");

    const sessionResponse = await fetch(`${backendUrl.replace(/\/$/, "")}${exchangePath}`, {
      method: "POST",
      headers: {
        Accept: MEDIA_TYPE,
        "Content-Type": MEDIA_TYPE,
        "X-User-Assertion": tokens.access_token,
      },
      cache: "no-store",
      signal: AbortSignal.timeout(15000),
    });
    if (!sessionResponse.ok) throw new Error("session_exchange_failed");

    const setCookieLines = sessionResponse.headers.getSetCookie?.() ?? [];
    if (!setCookieLines.some((line) => line.split("=", 1)[0].trim() === "session")) {
      const failure = NextResponse.redirect(new URL("/login?error=exchange", request.url));
      clearFlowCookies(failure);
      return failure;
    }
    const response = NextResponse.redirect(new URL(provider === "non-asn" ? "/verifikasi" : "/", request.url));
    setBackendSessionCookies(response, setCookieLines);
    clearFlowCookies(response);
    return response;
  } catch {
    const response = NextResponse.redirect(new URL("/login?error=failed", request.url));
    clearFlowCookies(response);
    return response;
  }
}
