// PWA validation for JogjaKIA. Drives a real browser via the browser-automation
// runner and returns a JSON report. Read-only: it never changes the app.
//
// Run it through the browser-automation runner, which owns the browser:
//   node <browser-automation>/browser.mjs <origin> --script deploy/pwa-check.mjs
//
// It checks, at the given origin:
//   1. The web app manifest is declared, fetchable, and installable-shaped.
//   2. Every declared icon loads and is a real image.
//   3. The service worker registers, activates, and controls the page.
//   4. An offline navigation falls back to the cached offline page.
//   5. No /api, /auth, or login route is ever stored in Cache Storage.
//   6. No horizontal overflow at common phone/tablet widths.
//
// This validates rendering and installability. It cannot install the PWA on a
// physical device or verify vendor-specific behaviour (iOS Add to Home Screen,
// Android WebAPK generation); record those separately on the target hardware.
export default async function run(page, ui) {
  const report = { base: page.url(), checks: {} };
  const api = page.url().replace(/\/$/, "");

  // 1. Manifest is declared, fetchable, and complete.
  const manifestInfo = await page.evaluate(async () => {
    const link = document.querySelector('link[rel="manifest"]');
    const out = { href: link ? link.getAttribute("href") : null };
    if (!link) return out;
    const res = await fetch(link.href, { cache: "no-store" });
    out.status = res.status;
    out.contentType = res.headers.get("content-type");
    out.body = await res.json();
    return out;
  });
  const m = manifestInfo.body || {};
  const iconSizes = (m.icons || []).map((i) => `${i.sizes}:${i.purpose || "any"}`);
  report.checks.manifest = {
    ok:
      manifestInfo.status === 200 &&
      !!m.name &&
      !!m.short_name &&
      m.start_url === "/" &&
      m.display === "standalone" &&
      iconSizes.includes("192x192:any") &&
      iconSizes.includes("512x512:any") &&
      (m.icons || []).some((i) => i.purpose === "maskable"),
    href: manifestInfo.href,
    status: manifestInfo.status,
    contentType: manifestInfo.contentType,
    display: m.display,
    start_url: m.start_url,
    icons: iconSizes,
  };

  // 2. Every declared icon actually loads and is a real image.
  const iconResults = await page.evaluate(async (icons) => {
    const results = [];
    for (const icon of icons) {
      const res = await fetch(icon.src, { cache: "no-store" });
      results.push({ src: icon.src, status: res.status, type: res.headers.get("content-type") });
    }
    return results;
  }, m.icons || []);
  report.checks.icons = {
    ok: iconResults.length > 0 && iconResults.every((i) => i.status === 200 && /^image\//.test(i.type || "")),
    icons: iconResults,
  };

  // 3. Service worker registers and reaches an active state.
  // `navigator.serviceWorker.ready` is only readable from the page's main
  // world, so evaluate there (4th argument false).
  const sw = await page.evaluate(async () => {
    if (!("serviceWorker" in navigator)) return { supported: false };
    try {
      const reg = await Promise.race([
        navigator.serviceWorker.ready,
        new Promise((_, reject) => setTimeout(() => reject(new Error("timeout")), 15000)),
      ]);
      const start = Date.now();
      while (reg.active?.state !== "activated" && Date.now() - start < 10000) {
        await new Promise((r) => setTimeout(r, 100));
      }
      return {
        supported: true,
        scope: reg.scope,
        active: reg.active?.state ?? null,
        controller: !!navigator.serviceWorker.controller,
      };
    } catch (e) {
      return { supported: true, error: String(e) };
    }
  }, undefined, undefined, false);
  report.checks.serviceWorker = {
    ok: sw.supported && sw.active === "activated" && sw.controller === true,
    ...sw,
  };

  // A second load guarantees the page is controlled before testing offline.
  await page.reload({ waitUntil: "domcontentloaded" });
  const controlled = await page.evaluate(() => !!navigator.serviceWorker.controller, undefined, undefined, false);
  report.checks.serviceWorker.controller = controlled;
  report.checks.serviceWorker.ok =
    sw.supported === true && sw.active === "activated" && controlled === true;

  // 4. Offline navigation falls back to the cached offline page.
  await page.context().setOffline(true);
  let offline = { ok: false };
  try {
    await page.goto(api + "/pwa-offline-probe", { waitUntil: "domcontentloaded", timeout: 15000 });
    const text = await page.evaluate(() => document.body.innerText);
    const title = await page.title();
    offline = {
      ok: /offline/i.test(title) || /offline|tidak tersambung|sambungan|internet/i.test(text),
      title,
      chars: text.length,
      snippet: text.slice(0, 120).replace(/\s+/g, " ").trim(),
    };
  } catch (e) {
    offline = { ok: false, error: String(e) };
  } finally {
    await page.context().setOffline(false);
  }
  report.checks.offlineFallback = offline;

  // 5. API and login routes must never be served from cache while offline.
  await page.goto(api + "/", { waitUntil: "domcontentloaded" }).catch(() => {});
  const apiCache = await page.evaluate(async () => {
    const names = await caches.keys();
    const cached = [];
    for (const name of names) {
      const cache = await caches.open(name);
      for (const req of await cache.keys()) {
        const p = new URL(req.url).pathname;
        if (p.startsWith("/api/") || p.startsWith("/auth/") || p.includes("/login")) {
          cached.push(p);
        }
      }
    }
    return { caches: names, cachedSensitivePaths: cached };
  });
  report.checks.noSensitiveCache = {
    ok: apiCache.cachedSensitivePaths.length === 0,
    ...apiCache,
  };

  // 6. Mobile layout: no horizontal overflow at common target widths.
  const viewports = [
    { name: "iPhone SE", width: 375, height: 668 },
    { name: "iPhone 14", width: 390, height: 844 },
    { name: "Android compact", width: 360, height: 800 },
    { name: "Tablet portrait", width: 768, height: 1024 },
  ];
  const layout = [];
  for (const vp of viewports) {
    await page.setViewportSize({ width: vp.width, height: vp.height });
    await page.goto(api + "/", { waitUntil: "domcontentloaded" });
    const dims = await page.evaluate(() => ({
      scrollWidth: document.documentElement.scrollWidth,
      clientWidth: document.documentElement.clientWidth,
      bodyChars: document.body.innerText.trim().length,
      hasViewportMeta: !!document.querySelector('meta[name="viewport"]'),
    }));
    layout.push({
      ...vp,
      ...dims,
      overflow: dims.scrollWidth - dims.clientWidth,
      ok: dims.scrollWidth <= dims.clientWidth + 1 && dims.bodyChars > 0 && dims.hasViewportMeta,
    });
  }
  report.checks.responsive = { ok: layout.every((l) => l.ok), viewports: layout };

  report.ok = Object.values(report.checks).every((c) => c.ok);
  return report;
}
