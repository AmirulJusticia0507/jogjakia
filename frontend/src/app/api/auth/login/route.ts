import { createHash, randomBytes } from "node:crypto";
import { NextRequest, NextResponse } from "next/server";

export const runtime = "nodejs";

const STATE_COOKIE = "jogjakia-oidc-state";
const VERIFIER_COOKIE = "jogjakia-pkce-verifier";
const PROVIDER_COOKIE = "jogjakia-oidc-provider";
const FLOW_MAX_AGE = 600;

type Provider = "asn" | "non-asn";

function getConfig(provider: Provider) {
  const prefix = provider === "asn" ? "SSO" : "NON_ASN_SSO";
  const issuer = (process.env[`${prefix}_REALM_URL`] ?? (provider === "asn" ? "https://sso.jogjaprov.go.id/realms/satriya" : "")).replace(/\/$/, "");
  const clientId = process.env[`${prefix}_CLIENT_ID`] ?? (provider === "asn" ? "diy-gov" : "");
  const redirectUri = process.env[`${prefix}_REDIRECT_URI`];
  return { issuer, clientId, redirectUri };
}

function isValidCallbackUri(value: string | undefined, origin: string) {
  if (!value) return false;
  try {
    const callback = new URL(value);
    const expectedProtocol = process.env.NODE_ENV === "production" ? "https:" : callback.protocol;
    return callback.origin === origin
      && callback.pathname === "/api/auth/callback"
      && callback.search === ""
      && callback.hash === ""
      && callback.protocol === expectedProtocol;
  } catch {
    return false;
  }
}

export async function GET(request: NextRequest) {
  const requestedProvider = request.nextUrl.searchParams.get("provider") ?? "asn";
  if (requestedProvider !== "asn" && requestedProvider !== "non-asn") {
    return NextResponse.redirect(new URL("/login?error=config", request.url));
  }
  const provider = requestedProvider as Provider;
  const { issuer, clientId, redirectUri } = getConfig(provider);
  if (!issuer || !clientId || !redirectUri || !isValidCallbackUri(redirectUri, request.nextUrl.origin)) {
    return NextResponse.redirect(new URL("/login?error=config", request.url));
  }

  const state = randomBytes(32).toString("base64url");
  const verifier = randomBytes(32).toString("base64url");
  const challenge = createHash("sha256").update(verifier).digest("base64url");

  const authorizationUrl = new URL(`${issuer}/protocol/openid-connect/auth`);
  authorizationUrl.search = new URLSearchParams({
    client_id: clientId,
    response_type: "code",
    scope: "openid profile email",
    redirect_uri: redirectUri,
    state,
    code_challenge: challenge,
    code_challenge_method: "S256",
  }).toString();

  const response = NextResponse.redirect(authorizationUrl);
  const secure = process.env.NODE_ENV === "production";
  response.cookies.set(STATE_COOKIE, state, {
    httpOnly: true,
    secure,
    sameSite: "lax",
    path: "/",
    maxAge: FLOW_MAX_AGE,
  });
  response.cookies.set(VERIFIER_COOKIE, verifier, {
    httpOnly: true,
    secure,
    sameSite: "lax",
    path: "/",
    maxAge: FLOW_MAX_AGE,
  });
  response.cookies.set(PROVIDER_COOKIE, provider, {
    httpOnly: true,
    secure,
    sameSite: "lax",
    path: "/",
    maxAge: FLOW_MAX_AGE,
  });
  return response;
}
