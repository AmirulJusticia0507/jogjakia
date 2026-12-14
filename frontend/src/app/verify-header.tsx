import Link from "next/link";

export function VerifyHeader() {
  return (
    <header className="verify-header">
      <Link className="brand" href="/" aria-label="JogjaKIA, ke beranda">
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
      <Link className="verify-back" href="/">Kembali ke beranda</Link>
    </header>
  );
}
