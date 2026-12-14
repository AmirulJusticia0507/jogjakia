import type { Metadata } from "next";
import Link from "next/link";
import { backendFetch } from "@/lib/backend";
import {
  formatDateTime,
  isVerified,
  maskNIK,
  type UserProfile,
  type VerificationSubmission,
  verificationStatusLabel,
  verificationTone,
} from "@/lib/verification";
import { VerifyHeader } from "../verify-header";
import { VerificationForm } from "./verification-form";

export const metadata: Metadata = {
  title: "Verifikasi akun warga",
  description: "Ajukan verifikasi identitas akun JogjaKIA non-ASN dan pantau status pengajuan.",
};

export const dynamic = "force-dynamic";

function Intro() {
  return (
    <div className="verify-intro">
      <span className="section-kicker">VERIFIKASI AKUN WARGA NON-ASN</span>
      <h1>Satu langkah lagi untuk <em>terhubung.</em></h1>
      <p className="verify-lead">
        Verifikasi membantu memastikan layanan dan data kesehatan hanya diakses oleh pemilik akun yang sah.
        Pengajuan ditinjau oleh verifikator Dinas Kesehatan DIY.
      </p>
    </div>
  );
}

function LoginRequired() {
  return (
    <div className="verify-grid">
      <div className="verify-card">
        <span className="verify-badge verify-badge-neutral">Sesi belum aktif</span>
        <h2>Masuk untuk melanjutkan</h2>
        <p>Pengajuan verifikasi tersedia untuk akun JogjaKIA non-ASN yang sudah masuk.</p>
        <div className="verify-actions">
          <Link className="verify-submit" href="/login">Masuk ke JogjaKIA</Link>
        </div>
      </div>
      <aside className="verify-card verify-aside">
        <h2>Data dan privasi</h2>
        <p>JogjaKIA tidak meminta kata sandi atau OTP melalui formulir verifikasi.</p>
        <ul>
          <li>Dokumen KTP disimpan terpisah dari database aplikasi.</li>
          <li>Hanya Anda dan verifikator berwenang yang dapat membuka dokumen.</li>
          <li>NIK dan isi dokumen tidak dicatat pada log aplikasi.</li>
        </ul>
      </aside>
    </div>
  );
}

export default async function VerificationPage() {
  const profileResult = await backendFetch<UserProfile>("/me");
  if (!profileResult.ok) {
    return (
      <main className="verify-page">
        <VerifyHeader />
        <section className="verify-shell">
          <Intro />
          {profileResult.status === 401 ? (
            <LoginRequired />
          ) : (
            <div className="verify-grid">
              <div className="verify-card">
                <span className="verify-badge verify-badge-rejected">Layanan belum tersedia</span>
                <h2>Verifikasi belum dapat dimuat</h2>
                <p>
                  {profileResult.error === "backend_not_configured"
                    ? "Backend JogjaKIA belum dikonfigurasi pada lingkungan ini."
                    : "Layanan verifikasi belum dapat dihubungi. Silakan coba lagi beberapa saat lagi."}
                </p>
              </div>
              <aside className="verify-card verify-aside">
                <h2>Butuh bantuan?</h2>
                <p>Hubungi administrator JogjaKIA bila masalah berlanjut.</p>
              </aside>
            </div>
          )}
        </section>
      </main>
    );
  }

  const profile = profileResult.data;
  if (profile.user.user_type !== "NON_ASN") {
    return (
      <main className="verify-page">
        <VerifyHeader />
        <section className="verify-shell">
          <Intro />
          <div className="verify-card">
            <span className="verify-badge verify-badge-neutral">Akun ASN DIY</span>
            <h2>Akun ASN tidak memerlukan pengajuan ini</h2>
            <p>
              Akun ASN DIY terhubung melalui SSO pemerintah. Pengajuan verifikasi KTP hanya berlaku untuk akun
              JogjaKIA non-ASN.
            </p>
            <div className="verify-actions">
              <Link className="verify-submit" href="/">Kembali ke beranda</Link>
            </div>
          </div>
        </section>
      </main>
    );
  }

  const submissionResult = await backendFetch<VerificationSubmission>("/verification/submissions/me");
  const submission = submissionResult.ok ? submissionResult.data : null;
  const status = profile.user.verification_status;
  const tone = verificationTone(status);
  const showForm = status === "unverified" || status === "rejected";

  return (
    <main className="verify-page">
      <VerifyHeader />
      <section className="verify-shell">
        <Intro />
        <div className="verify-grid">
          <div className="verify-card">
            <div className="verify-status">
              <span className={`verify-badge verify-badge-${tone}`}>{verificationStatusLabel(status)}</span>
              <h2>{status === "pending" ? "Pengajuan sedang ditinjau" : isVerified(status) ? "Akun Anda sudah terverifikasi" : "Lengkapi verifikasi identitas"}</h2>
              <p>
                {status === "pending" && "Verifikator akan memeriksa NIK, nama, dan dokumen KTP Anda. Anda tidak perlu mengirim pengajuan baru selama proses ini."}
                {isVerified(status) && "Akun Anda dapat menggunakan layanan JogjaKIA. Status verifikasi berlaku sesuai hasil pemeriksaan data kependudukan."}
                {status === "rejected" && "Pengajuan sebelumnya ditolak. Perbaiki data atau dokumen sesuai catatan verifikator, lalu ajukan ulang."}
                {status === "unverified" && "Unggah data identitas dan dokumen KTP untuk ditinjau verifikator. Jangan mengirim data milik orang lain."}
              </p>
            </div>

            {submission && (
              <>
                <div className="verify-divider" />
                <dl className="verify-summary">
                  <div>
                    <dt>NIK</dt>
                    <dd>{maskNIK(submission.nik)}</dd>
                  </div>
                  <div>
                    <dt>Nama pada pengajuan</dt>
                    <dd>{submission.full_name}</dd>
                  </div>
                  <div>
                    <dt>Telepon</dt>
                    <dd>{submission.phone_number}</dd>
                  </div>
                  {submission.residence_village_name && (
                    <div>
                      <dt>Domisili yang dipilih</dt>
                      <dd>{submission.residence_village_name}</dd>
                    </div>
                  )}
                  <div>
                    <dt>Dikirim</dt>
                    <dd>{formatDateTime(submission.created_at)}</dd>
                  </div>
                  {submission.reviewed_at && (
                    <div>
                      <dt>Ditinjau</dt>
                      <dd>{formatDateTime(submission.reviewed_at)}</dd>
                    </div>
                  )}
                  {submission.result_status && (
                    <div>
                      <dt>Hasil verifikasi</dt>
                      <dd>{verificationStatusLabel(submission.result_status)}</dd>
                    </div>
                  )}
                </dl>
                {submission.status === "rejected" && submission.review_note && (
                  <p className="verify-alert verify-alert-error">
                    Catatan verifikator: {submission.review_note}
                  </p>
                )}
              </>
            )}

            {!submission && status === "pending" && (
              <p className="verify-notice">Data pengajuan belum dapat dimuat. Status akun tetap tercatat menunggu peninjauan.</p>
            )}

            {showForm && (
              <>
                <div className="verify-divider" />
                <h2>{status === "rejected" ? "Ajukan ulang verifikasi" : "Kirim pengajuan verifikasi"}</h2>
                <p>Semua kolom wajib diisi. Pastikan nama dan NIK sesuai dengan dokumen KTP.</p>
                <VerificationForm defaultName={profile.user.full_name} defaultPhone={submission?.phone_number ?? ""} />
              </>
            )}

            {isVerified(status) && (
              <p className="verify-notice">
                <Link className="verify-link" href="/">Kembali ke beranda</Link> untuk melanjutkan.
              </p>
            )}
          </div>

          <aside className="verify-card verify-aside">
            <h2>Data dan privasi</h2>
            <p>JogjaKIA tidak meminta kata sandi atau OTP melalui formulir verifikasi.</p>
            <ul>
              <li>Dokumen KTP disimpan terpisah dari database aplikasi.</li>
              <li>Hanya Anda dan verifikator berwenang yang dapat membuka dokumen.</li>
              <li>NIK dan isi dokumen tidak dicatat pada log aplikasi.</li>
              <li>Berkas tidak disimpan di browser atau cache offline.</li>
            </ul>
            <p className="verify-notice">
              Satu NIK hanya dapat terhubung ke satu akun. Bila NIK sudah digunakan, hubungi administrator.
            </p>
          </aside>
        </div>
      </section>
    </main>
  );
}
