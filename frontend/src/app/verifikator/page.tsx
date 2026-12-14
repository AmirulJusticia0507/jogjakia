import type { Metadata } from "next";
import Link from "next/link";
import { backendFetch } from "@/lib/backend";
import {
  formatDateTime,
  hasDIYVerifierRole,
  type UserProfile,
  type VerificationSubmission,
  verificationStatusLabel,
  verificationTone,
} from "@/lib/verification";
import { VerifyHeader } from "../verify-header";
import { ReviewForm } from "./review-form";

export const metadata: Metadata = {
  title: "Dashboard verifikator",
  description: "Tinjau pengajuan verifikasi identitas akun JogjaKIA non-ASN.",
};

export const dynamic = "force-dynamic";

type SubmissionList = { submissions: VerificationSubmission[] };

function Intro({ name }: { name?: string }) {
  return (
    <div className="verify-intro">
      <span className="section-kicker">DASHBOARD VERIFIKATOR DIY</span>
      <h1>Tinjau identitas,<br /><em>jaga kepercayaan.</em></h1>
      <p className="verify-lead">
        Periksa kesesuaian NIK, nama, dan dokumen KTP. Status akhir dihitung backend dari dua dimensi verifikasi;
        jangan menyalin kode status secara manual.
      </p>
      {name && <p className="verify-hint">Masuk sebagai {name}.</p>}
    </div>
  );
}

function SubmissionFacts({ submission }: { submission: VerificationSubmission }) {
  return (
    <dl className="verify-meta">
      <div>
        <dt>NIK</dt>
        <dd>{submission.nik}</dd>
      </div>
      <div>
        <dt>Nama sesuai KTP</dt>
        <dd>{submission.full_name}</dd>
      </div>
      <div>
        <dt>Telepon</dt>
        <dd>{submission.phone_number}</dd>
      </div>
      <div>
        <dt>Desa/kelurahan domisili</dt>
        <dd>{submission.residence_village_name || "Tidak diisi"}</dd>
      </div>
      <div>
        <dt>Email akun</dt>
        <dd>{submission.user_email || "—"}</dd>
      </div>
      <div>
        <dt>Dikirim</dt>
        <dd>{formatDateTime(submission.created_at)}</dd>
      </div>
      <div>
        <dt>Status akun</dt>
        <dd>{verificationStatusLabel(submission.user_verification_status)}</dd>
      </div>
    </dl>
  );
}

export default async function VerifierPage() {
  const profileResult = await backendFetch<UserProfile>("/me");
  if (!profileResult.ok) {
    return (
      <main className="verify-page">
        <VerifyHeader />
        <section className="verify-shell">
          <Intro />
          <div className="verify-card">
            {profileResult.status === 401 ? (
              <>
                <span className="verify-badge verify-badge-neutral">Sesi belum aktif</span>
                <h2>Masuk sebagai verifikator</h2>
                <p>Dashboard ini hanya tersedia untuk akun ASN DIY dengan peran verifikator DIY yang aktif.</p>
                <div className="verify-actions">
                  <Link className="verify-submit" href="/login">Masuk dengan SSO DIY</Link>
                </div>
              </>
            ) : (
              <>
                <span className="verify-badge verify-badge-rejected">Layanan belum tersedia</span>
                <h2>Dashboard belum dapat dimuat</h2>
                <p>Layanan backend belum dapat dihubungi atau belum dikonfigurasi pada lingkungan ini.</p>
              </>
            )}
          </div>
        </section>
      </main>
    );
  }

  const profile = profileResult.data;
  if (!hasDIYVerifierRole(profile)) {
    return (
      <main className="verify-page">
        <VerifyHeader />
        <section className="verify-shell">
          <Intro name={profile.user.full_name} />
          <div className="verify-card">
            <span className="verify-badge verify-badge-rejected">Akses ditolak</span>
            <h2>Peran verifikator belum aktif</h2>
            <p>
              Dashboard verifikasi sementara dibatasi untuk pemegang peran <strong>kia.diy</strong>. Pemetaan peran
              verifikator kabupaten/kota atau fasilitas masih menunggu keputusan domain.
            </p>
            <div className="verify-actions">
              <Link className="verify-submit" href="/">Kembali ke beranda</Link>
            </div>
          </div>
        </section>
      </main>
    );
  }

  const [pendingResult, approvedResult, rejectedResult] = await Promise.all([
    backendFetch<SubmissionList>("/verification/submissions?status=pending&limit=50"),
    backendFetch<SubmissionList>("/verification/submissions?status=approved&limit=10"),
    backendFetch<SubmissionList>("/verification/submissions?status=rejected&limit=10"),
  ]);
  if (!pendingResult.ok || !approvedResult.ok || !rejectedResult.ok) {
    return (
      <main className="verify-page">
        <VerifyHeader />
        <section className="verify-shell">
          <Intro name={profile.user.full_name} />
          <div className="verify-card">
            <span className="verify-badge verify-badge-rejected">Daftar gagal dimuat</span>
            <h2>Pengajuan belum dapat ditampilkan</h2>
            <p>Muat ulang halaman. Bila masalah berlanjut, periksa koneksi backend dan sesi Anda.</p>
          </div>
        </section>
      </main>
    );
  }

  const pending = pendingResult.data.submissions;
  const approved = approvedResult.data.submissions;
  const rejected = rejectedResult.data.submissions;
  const history = [...approved, ...rejected]
    .filter((submission) => submission.reviewed_at)
    .sort((left, right) => new Date(right.reviewed_at ?? 0).getTime() - new Date(left.reviewed_at ?? 0).getTime())
    .slice(0, 12);

  return (
    <main className="verify-page">
      <VerifyHeader />
      <section className="verify-shell">
        <Intro name={profile.user.full_name} />

        <div className="verify-stats" aria-label="Ringkasan pengajuan">
          <div className="verify-stat"><strong>{pending.length}</strong><span>Menunggu peninjauan</span></div>
          <div className="verify-stat"><strong>{approved.length}</strong><span>Disetujui terbaru</span></div>
          <div className="verify-stat"><strong>{rejected.length}</strong><span>Ditolak terbaru</span></div>
        </div>

        <div className="verify-card">
          <h2>Antrean peninjauan</h2>
          <p>Buka dokumen KTP hanya untuk keperluan verifikasi. Setiap akses dokumen tercatat pada audit akses.</p>
          {pending.length === 0 ? (
            <div className="verify-empty verify-empty-spaced">
              <strong>Tidak ada pengajuan menunggu</strong>
              <span>Antrean akan muncul di sini setelah pengguna non-ASN mengirim data.</span>
            </div>
          ) : (
            <div className="verify-list">
              {pending.map((submission) => (
                <article className="verify-submission" key={submission.id}>
                  <header>
                    <div>
                      <h3>{submission.full_name}</h3>
                      <p className="verify-muted">Dikirim {formatDateTime(submission.created_at)}</p>
                    </div>
                    <span className={`verify-badge verify-badge-${verificationTone(submission.status)}`}>
                      {verificationStatusLabel(submission.status)}
                    </span>
                  </header>
                  <SubmissionFacts submission={submission} />
                  <p>
                    <a
                      className="verify-link"
                      href={`/api/backend/verification/submissions/${submission.id}/ktp`}
                      target="_blank"
                      rel="noreferrer"
                    >
                      Buka dokumen KTP ↗
                    </a>
                  </p>
                  <ReviewForm submissionId={submission.id} />
                </article>
              ))}
            </div>
          )}
        </div>

        <section className="verify-history" aria-labelledby="verification-history-title">
          <h2 id="verification-history-title">Keputusan terakhir</h2>
          {history.length === 0 ? (
            <div className="verify-empty">
              <strong>Belum ada keputusan</strong>
              <span>Riwayat persetujuan dan penolakan akan tampil di sini.</span>
            </div>
          ) : (
            <div className="verify-history-list">
              {history.map((submission) => (
                <div className="verify-history-item" key={submission.id}>
                  <div>
                    <strong>{submission.full_name}</strong>
                    <span>
                      {submission.status === "approved"
                        ? verificationStatusLabel(submission.result_status)
                        : "Ditolak"}
                      {submission.review_note ? ` · ${submission.review_note}` : ""}
                    </span>
                  </div>
                  <span>{formatDateTime(submission.reviewed_at)}</span>
                </div>
              ))}
            </div>
          )}
        </section>
      </section>
    </main>
  );
}
