import { createHash, randomBytes } from "node:crypto";
import { NextRequest, NextResponse } from "next/server";

export const runtime = "nodejs";

const STATE_COOKIE = "jogjakia-oidc-state";
const VERIFIER_COOKIE = "jogjakia-pkce-verifier";
const FLOW_MAX_AGE = 600;

function getConfig() {
  const issuer = (process.env.SSO_REALM_URL ?? "https://sso.jogjaprov.go.id/realms/satriya").replace(/\/$/, "");
  const clientId = process.env.SSO_CLIENT_ID ?? "diy-gov";
  const redirectUri = process.env.SSO_REDIRECT_URI;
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
  const { issuer, clientId, redirectUri } = getConfig();
  if (!redirectUri || !isValidCallbackUri(redirectUri, request.nextUrl.origin)) {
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
  return response;
}
