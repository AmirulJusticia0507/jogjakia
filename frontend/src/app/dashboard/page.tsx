import type { Metadata } from "next";
import Link from "next/link";
import { backendFetch } from "@/lib/backend";
import type { UserProfile } from "@/lib/verification";
import { VerifyHeader } from "../verify-header";

export const metadata: Metadata = { title: "Ringkasan layanan klinis" };
export const dynamic = "force-dynamic";

type DashboardSummary = {
  from_date: string;
  to_date: string;
  episodes_by_status: Array<{ type_code: string; status: string; count: number }>;
  encounters: number;
  immunizations: number;
  kipi_reports: number;
};

function jakartaDate(date: Date): string {
  return new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Jakarta" }).format(date);
}

function last30Days() {
  const now = new Date();
  const today = jakartaDate(now);
  const [year, month, day] = today.split("-").map(Number);
  const start = new Date(Date.UTC(year, month - 1, day - 30, 0, 0, 0));
  return { from: start.toISOString().slice(0, 10), to: today };
}

export default async function ClinicalDashboardPage({ searchParams }: { searchParams: Promise<{ from?: string; to?: string }> }) {
  const profileResult = await backendFetch<UserProfile>("/me");
  const params = await searchParams;
  const defaults = last30Days();
  const from = params.from || defaults.from;
  const to = params.to || defaults.to;
  const query = new URLSearchParams({ from, to });
  const dashboard = profileResult.ok
    ? await backendFetch<DashboardSummary>(`/clinical/dashboard/summary?${query.toString()}`)
    : null;

  return (
    <main className="verify-page clinical-dashboard-page">
      <VerifyHeader />
      <section className="verify-shell">
        <div className="verify-intro">
          <span className="section-kicker">RINGKASAN KLINIS</span>
          <h1>Data layanan, <em>dalam cakupan Anda.</em></h1>
          <p className="verify-lead">Angka agregat berdasarkan periode dan wilayah tugas. Tidak menampilkan identitas pasien.</p>
        </div>

        {!profileResult.ok ? (
          <div className="verify-card"><h2>Masuk untuk melihat ringkasan</h2><p>Dashboard hanya tersedia bagi pengelola berwenang.</p><Link className="verify-submit dashboard-link" href="/login">Masuk</Link></div>
        ) : dashboard && !dashboard.ok ? (
          <div className="verify-card"><h2>Ringkasan belum dapat dimuat</h2><p>{dashboard.status === 403 ? "Peran Anda belum memiliki cakupan dashboard klinis." : "Layanan dashboard belum dapat dihubungi."}</p></div>
        ) : dashboard?.ok ? (
          <>
            <form className="verify-card dashboard-filter" method="get">
              <div className="verify-field"><label htmlFor="dashboard-from">Dari tanggal</label><input id="dashboard-from" name="from" type="date" defaultValue={from} required /></div>
              <div className="verify-field"><label htmlFor="dashboard-to">Sampai tanggal</label><input id="dashboard-to" name="to" type="date" defaultValue={to} required /></div>
              <button className="verify-submit" type="submit">Terapkan periode</button>
            </form>
            <div className="dashboard-period">Periode {dashboard.data.from_date} – {dashboard.data.to_date} · waktu Asia/Jakarta</div>
            <div className="dashboard-kpis">
              <article><span>Encounter</span><strong>{dashboard.data.encounters.toLocaleString("id-ID")}</strong><small>Kunjungan tercatat</small></article>
              <article><span>Imunisasi</span><strong>{dashboard.data.immunizations.toLocaleString("id-ID")}</strong><small>Pemberian completed</small></article>
              <article><span>Laporan KIPI</span><strong>{dashboard.data.kipi_reports.toLocaleString("id-ID")}</strong><small>Laporan pada periode</small></article>
            </div>
            <section className="verify-card dashboard-episodes">
              <h2>Episode dibuat dalam periode</h2>
              {dashboard.data.episodes_by_status.length === 0 ? <p>Belum ada episode pada periode ini.</p> : (
                <div className="dashboard-episode-list">
                  {dashboard.data.episodes_by_status.map((item) => (
                    <div key={`${item.type_code}-${item.status}`}><span>{item.type_code} · {item.status}</span><strong>{item.count.toLocaleString("id-ID")}</strong></div>
                  ))}
                </div>
              )}
            </section>
            <p className="verify-hint dashboard-definition">Indikator ini adalah hitungan agregat operasional, bukan target mutu atau angka prevalensi. Definisi dan target program menunggu pengesahan pemilik layanan klinis.</p>
          </>
        ) : null}
      </section>
    </main>
  );
}
