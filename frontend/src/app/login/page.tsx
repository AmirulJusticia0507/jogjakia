import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = {
  title: "Masuk",
  description: "Masuk ke JogjaKIA melalui SSO ASN Pemerintah Daerah DIY.",
};

const messages: Record<string, string> = {
  config: "Login SSO belum dikonfigurasi untuk lingkungan ini.",
  denied: "Login SSO dibatalkan.",
  exchange: "Sesi belum dapat dibuat. Silakan coba lagi atau hubungi administrator.",
  failed: "Login SSO belum berhasil. Silakan coba lagi.",
  state: "Permintaan login tidak valid atau sudah kedaluwarsa. Silakan mulai lagi.",
};

export default async function LoginPage({
  searchParams,
}: {
  searchParams: Promise<{ error?: string }>;
}) {
  const { error } = await searchParams;

  return (
    <main className="login-page">
      <section className="login-card" aria-labelledby="login-title">
        <Link className="brand login-brand" href="/" aria-label="JogjaKIA, ke beranda">
          <span className="brand-mark" aria-hidden="true">
            <svg viewBox="0 0 40 40" fill="none">
              <path d="M20 34s-12-7.1-12-16.2C8 10.1 17.3 7 20 15c2.7-8 12-4.9 12 2.8C32 26.9 20 34 20 34Z" fill="currentColor" />
              <path d="M20 15v13M13.5 21.5h13" stroke="#fff" strokeWidth="2.4" strokeLinecap="round" />
            </svg>
          </span>
          <span className="brand-copy">
            <strong>Jogja<span>KIA</span></strong>
            <small>DAERAH ISTIMEWA YOGYAKARTA</small>
          </span>
        </Link>
        <span className="section-kicker">AKSES TENAGA KESEHATAN & PENGELOLA</span>
        <h1 id="login-title">Masuk ke <em>JogjaKIA.</em></h1>
        <p className="login-description">
          Gunakan akun SSO ASN Pemerintah Daerah DIY untuk membuka workspace layanan.
        </p>
        {error && messages[error] && <p className="login-error" role="alert">{messages[error]}</p>}
        <a className="button button-primary login-button" href="/api/auth/login">
          Lanjutkan dengan SSO DIY <span aria-hidden="true">↗</span>
        </a>
        <p className="login-privacy">
          Autentikasi dilakukan pada halaman resmi SSO. JogjaKIA tidak meminta atau menyimpan kata sandi maupun kode OTP.
        </p>
        <Link className="login-back" href="/">Kembali ke beranda</Link>
      </section>
    </main>
  );
}
