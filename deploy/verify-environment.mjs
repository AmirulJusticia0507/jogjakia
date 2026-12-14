#!/usr/bin/env node
// Preflight check for a JogjaKIA frontend environment.
//
// It verifies that a deployment is reachable, that the OIDC login routes are
// wired to the expected issuer and callback, and that the BFF can reach the
// backend. It never prints secrets: only status codes, hosts, and the specific
// OAuth parameters needed to prove the redirect is correct.
//
// Usage:
//   node deploy/verify-environment.mjs https://frontend-murex-three-60.vercel.app
//   node deploy/verify-environment.mjs http://localhost:3000 --allow-http
//
// Exit code 0 means every check passed. Exit code 1 means at least one check
// failed; the failing line states what is missing.

const args = process.argv.slice(2);
const baseArg = args.find((a) => !a.startsWith("--"));
const allowHttp = args.includes("--allow-http");

if (!baseArg) {
  console.error("Usage: node deploy/verify-environment.mjs <base-url> [--allow-http]");
  process.exit(2);
}

let base;
try {
  base = new URL(baseArg);
} catch {
  console.error(`Invalid URL: ${baseArg}`);
  process.exit(2);
}

const isLocal = ["localhost", "127.0.0.1", "[::1]"].includes(base.hostname);
if (base.protocol !== "https:" && !(allowHttp && isLocal)) {
  console.error(`Refusing non-HTTPS origin ${base.origin} (use --allow-http for localhost only).`);
  process.exit(2);
}

const results = [];

function record(name, ok, detail) {
  results.push({ name, ok, detail });
}

async function probe(path) {
  const response = await fetch(new URL(path, base), {
    redirect: "manual",
    headers: { "user-agent": "jogjakia-preflight" },
  });
  return {
    status: response.status,
    location: response.headers.get("location"),
  };
}

function classifyLocation(location) {
  if (!location) return { kind: "none" };
  const url = new URL(location, base);
  if (url.hostname === "vercel.com" || url.hostname.endsWith(".vercel.com") && url.pathname.startsWith("/sso-api")) {
    return { kind: "protection", url };
  }
  if (url.pathname === "/login") {
    return { kind: "login-error", url, error: url.searchParams.get("error") };
  }
  if (url.pathname === "/api/auth/callback") {
    return { kind: "callback", url };
  }
  return { kind: "authorization", url };
}

// 1. The deployment must serve the application.
try {
  const home = await probe("/");
  record("GET /", home.status === 200, `status ${home.status}`);
} catch (error) {
  record("GET /", false, `unreachable: ${error.message}`);
}

// 2. The login page must render even when auth is unconfigured.
try {
  const login = await probe("/login");
  record("GET /login", login.status === 200, `status ${login.status}`);
} catch (error) {
  record("GET /login", false, `unreachable: ${error.message}`);
}

// 3. Each provider must redirect to its authorization endpoint, not to an
//    error page, and must use the origin being tested as the callback origin.
for (const provider of ["asn", "non-asn"]) {
  const label = `GET /api/auth/login?provider=${provider}`;
  try {
    const result = await probe(`/api/auth/login?provider=${provider}`);
    const location = classifyLocation(result.location);

    if (result.status !== 302 && result.status !== 307) {
      record(label, false, `expected redirect, got status ${result.status}`);
      continue;
    }
    if (location.kind === "protection") {
      record(label, false, "blocked by Vercel Deployment Protection (302 to vercel.com/sso-api)");
      continue;
    }
    if (location.kind === "login-error") {
      record(label, false, `login route rejected configuration: /login?error=${location.error}`);
      continue;
    }
    if (location.kind !== "authorization") {
      record(label, false, `unexpected redirect to ${location.url?.pathname ?? "nowhere"}`);
      continue;
    }

    const auth = location.url;
    const problems = [];
    if (!auth.pathname.endsWith("/protocol/openid-connect/auth")) {
      problems.push(`path ${auth.pathname} is not an OIDC authorization endpoint`);
    }
    if (auth.searchParams.get("response_type") !== "code") {
      problems.push("response_type is not code");
    }
    if (auth.searchParams.get("code_challenge_method") !== "S256") {
      problems.push("PKCE S256 is not requested");
    }
    if (!auth.searchParams.get("code_challenge")) {
      problems.push("code_challenge is missing");
    }
    if (!auth.searchParams.get("state")) {
      problems.push("state is missing");
    }
    const callback = auth.searchParams.get("redirect_uri");
    if (!callback) {
      problems.push("redirect_uri is missing");
    } else {
      const callbackUrl = new URL(callback);
      if (callbackUrl.origin !== base.origin) {
        problems.push(`redirect_uri origin ${callbackUrl.origin} does not match ${base.origin}`);
      }
      if (callbackUrl.pathname !== "/api/auth/callback") {
        problems.push(`redirect_uri path ${callbackUrl.pathname} is not /api/auth/callback`);
      }
    }

    if (problems.length > 0) {
      record(label, false, problems.join("; "));
    } else {
      record(label, true, `redirects to ${auth.origin} (client_id=${auth.searchParams.get("client_id")})`);
    }
  } catch (error) {
    record(label, false, `unreachable: ${error.message}`);
  }
}

// 4. The BFF must be able to reach the backend. 401/403 is acceptable because
//    it proves the request arrived and was rejected for lack of a session.
try {
  const me = await probe("/api/backend/me");
  const ok = [200, 401, 403].includes(me.status);
  record(
    "GET /api/backend/me",
    ok,
    me.status === 503 ? "503: backend unreachable (BACKEND_URL missing or wrong)" : `status ${me.status}`,
  );
} catch (error) {
  record("GET /api/backend/me", false, `unreachable: ${error.message}`);
}

// 5. The callback must reject a request that carries no state.
try {
  const callback = await probe("/api/auth/callback");
  const location = classifyLocation(callback.location);
  const rejected = location.kind === "login-error";
  record(
    "GET /api/auth/callback without code/state",
    rejected,
    rejected ? `rejected with /login?error=${location.error}` : `status ${callback.status}, location ${callback.location ?? "none"}`,
  );
} catch (error) {
  record("GET /api/auth/callback without code/state", false, `unreachable: ${error.message}`);
}

const width = Math.max(...results.map((r) => r.name.length));
console.log(`Environment: ${base.origin}\n`);
for (const { name, ok, detail } of results) {
  console.log(`${ok ? "PASS" : "FAIL"}  ${name.padEnd(width)}  ${detail}`);
}

const failed = results.filter((r) => !r.ok).length;
console.log(`\n${results.length - failed}/${results.length} checks passed.`);
process.exit(failed === 0 ? 0 : 1);
