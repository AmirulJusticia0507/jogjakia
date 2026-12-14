const careJourney = [
  { code: "CATIN", label: "Persiapan", detail: "Sebelum kehamilan", tone: "sage" },
  { code: "ANC", label: "Kehamilan", detail: "Kunjungan ibu", tone: "blue" },
  { code: "INC", label: "Persalinan", detail: "Momen kelahiran", tone: "coral" },
  { code: "PNC", label: "Masa nifas", detail: "Pemulihan ibu", tone: "lavender" },
  { code: "NEO", label: "Bayi baru lahir", detail: "Awal kehidupan", tone: "gold" },
];

const highlights = [
  { value: "01", label: "Satu perjalanan" },
  { value: "Ibu", label: "Ibu dan anak" },
  { value: "DIY", label: "Layanan terhubung" },
];

export default function Home() {
  return (
    <main>
      <header className="site-header">
        <a className="brand" href="#beranda" aria-label="JogjaKIA, ke beranda">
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
        </a>
        <nav className="top-nav" aria-label="Navigasi utama">
          <a href="#layanan">Layanan</a>
          <a href="#perjalanan">Perjalanan KIA</a>
          <a href="#tentang">Tentang JogjaKIA</a>
          <a href="/dashboard">Dashboard klinis</a>
          <a href="/verifikator">Verifikator</a>
        </nav>
        <a className="login-link" href="/login">Masuk <span aria-hidden="true">↗</span></a>
      </header>

      <section className="hero" id="beranda">
        <div className="hero-copy">
          <div className="eyebrow"><span className="eyebrow-dot" /> LAYANAN KESEHATAN IBU & ANAK DIY</div>
          <h1>Setiap langkah,<br />ada yang <em>menjaga.</em></h1>
          <p className="hero-description">
            Perjalanan kesehatan ibu dan anak yang terhubung, dari persiapan kehamilan hingga tumbuh kembang si kecil.
          </p>
          <div className="hero-actions">
            <a className="button button-primary" href="#layanan">Jelajahi layanan <span aria-hidden="true">↗</span></a>
            <a className="button button-quiet" href="#perjalanan"><span className="play-icon" aria-hidden="true">▶</span> Lihat perjalanan KIA</a>
          </div>
          <div className="hero-note"><span className="note-icon" aria-hidden="true">✳</span><span>Lebih dekat, lebih terhubung,<br /><strong>untuk keluarga Yogyakarta.</strong></span></div>
        </div>

        <div className="hero-art" aria-label="Ilustrasi ibu menggendong bayi dalam suasana hangat">
          <div className="art-orbit orbit-one" />
          <div className="art-orbit orbit-two" />
          <div className="sun-disc" />
          <div className="art-label label-top"><span className="label-star">✳</span><span>Temani tumbuh<br /><strong>sejak awal</strong></span></div>
          <svg className="mother-illustration" viewBox="0 0 500 540" role="img" aria-labelledby="mother-title">
            <title id="mother-title">Ilustrasi ibu dan bayi yang saling dekat</title>
            <defs>
              <linearGradient id="dress" x1="103" x2="345" y1="300" y2="493" gradientUnits="userSpaceOnUse"><stop stopColor="#6C8B77"/><stop offset="1" stopColor="#3D6657"/></linearGradient>
              <linearGradient id="shawl" x1="157" x2="355" y1="210" y2="416" gradientUnits="userSpaceOnUse"><stop stopColor="#C98269"/><stop offset="1" stopColor="#AB5F4D"/></linearGradient>
              <linearGradient id="skin" x1="198" x2="300" y1="123" y2="254" gradientUnits="userSpaceOnUse"><stop stopColor="#F2C5A2"/><stop offset="1" stopColor="#DB9E7D"/></linearGradient>
            </defs>
            <path d="M75 502c12-71 42-115 94-143l75-38 113 37c58 19 94 65 111 144H75Z" fill="url(#dress)"/>
            <path d="M186 104c14-41 74-60 117-28 32 23 44 74 20 120l-34 66-103-46-17-112Z" fill="#253B36"/>
            <path d="M196 123c11-37 77-47 107-12 21 24 14 73 0 101-11 22-35 38-59 34-34-6-59-39-59-73 0-18 4-36 11-50Z" fill="url(#skin)"/>
            <path d="M186 148c-8-51 28-86 73-88 48-2 73 31 76 67-20-13-34-28-42-46-17 28-53 46-107 47v20Z" fill="#253B36"/>
            <path d="M222 172c7-6 15-7 22-2M280 167c7-5 14-4 20 1" stroke="#67473E" strokeWidth="4" strokeLinecap="round"/>
            <path d="M256 180c-1 10-4 20-3 24 4 3 9 3 13 0M239 220c15 9 31 8 43-2" stroke="#A96559" strokeWidth="3" strokeLinecap="round"/>
            <path d="M167 237c26-34 57-39 87-17l70 49c30 20 39 50 23 77-13 23-40 29-67 16l-84-41-40-84Z" fill="url(#shawl)"/>
            <path d="M300 266c22-20 48-21 67-5 19 16 23 42 10 63l-30 45-73-50 26-53Z" fill="#E9B692"/>
            <path d="M326 260c12-20 41-23 59-7 19 16 20 40 7 57-10 14-30 18-47 8-19-11-29-37-19-58Z" fill="#F0C8A9"/>
            <path d="M326 268c1-23 24-38 46-30 15 6 24 19 23 35-18-1-31-8-40-19-5 12-15 19-29 21v-7Z" fill="#4A3C36"/>
            <path d="M359 294c5-4 10-4 14-1M347 302c3 2 7 2 10 0" stroke="#805E51" strokeWidth="2.5" strokeLinecap="round"/>
            <path d="M138 315c20-12 41-11 58 5l66 62c15 14 16 34 3 48-13 14-33 14-48 1l-76-65c-18-15-20-38-3-51Z" fill="url(#skin)"/>
            <path d="M320 344c25 12 44 11 58-3 9-9 22-9 30 0 8 10 5 22-4 31-24 24-59 29-94 15l10-43Z" fill="#E9B692"/>
            <path d="M169 350c43 20 79 47 112 84M296 367c27 16 50 23 80 19" stroke="#F1D1B8" strokeOpacity=".55" strokeWidth="5" strokeLinecap="round"/>
            <circle cx="101" cy="183" r="5" fill="#C98A55"/><circle cx="411" cy="165" r="4" fill="#6D8975"/><path d="M400 220c12-14 24-14 36 0-12 12-24 12-36 0Z" fill="#B1C1A7"/>
          </svg>
          <div className="art-label label-bottom"><span className="label-heart">♡</span><span>Ruang aman untuk<br /><strong>ibu & buah hati</strong></span></div>
          <div className="art-caption">Hangatnya perhatian,<br /><strong>khas Yogyakarta.</strong></div>
        </div>
        <div className="hero-landscape" aria-hidden="true"><svg viewBox="0 0 1440 150" preserveAspectRatio="none"><path d="M0 88c117-6 154 39 278 19 103-17 117-73 231-60 106 12 128 78 253 76 141-2 192-71 315-65 133 7 198 56 363 25v67H0V88Z" fill="#E8ECE2"/><path d="M0 112c158-36 266 21 393 14 144-8 192-46 332-28 122 16 193 42 317 17 163-34 258 6 398 12v23H0v-38Z" fill="#DCE5D8"/></svg></div>
      </section>

      <section className="journey-section" id="perjalanan">
        <div className="section-heading">
          <div><span className="section-kicker">SATU PERJALANAN PENUH ARTI</span><h2>Menemani, <em>dari awal.</em></h2></div>
          <p>Setiap fase punya cerita dan kebutuhan yang berbeda. JogjaKIA membantu menghubungkannya dalam satu perjalanan.</p>
        </div>
        <div className="journey-track">
          <div className="journey-line" />
          {careJourney.map((step, index) => (
            <article className={`journey-step tone-${step.tone}`} key={step.code}>
              <span className="step-node"><span>{String(index + 1).padStart(2, "0")}</span></span>
              <span className="step-code">{step.code}</span>
              <h3>{step.label}</h3>
              <p>{step.detail}</p>
            </article>
          ))}
        </div>
        <div className="journey-footer"><span className="footer-flower" aria-hidden="true">✳</span><span>Lebih banyak perhatian, di setiap <strong>fase kehidupan.</strong></span><a href="#layanan">Kenali layanan <span aria-hidden="true">→</span></a></div>
      </section>

      <section className="service-strip" id="layanan">
        <div className="service-intro"><span className="section-kicker">LAYANAN TERHUBUNG</span><h2>Informasi yang dekat.<br /><em>Perhatian yang utuh.</em></h2><p>Ruang digital untuk membantu keluarga dan tenaga kesehatan menjaga kesinambungan layanan ibu dan anak di DIY.</p><a className="button button-primary" href="#masuk">Mulai perjalanan <span aria-hidden="true">↗</span></a></div>
        <div className="service-card-grid">
          <article className="service-card"><span className="service-icon icon-sage">✿</span><h3>Untuk keluarga</h3><p>Kenali tahapan layanan dan siapkan informasi penting untuk setiap kunjungan.</p><a href="/verifikasi">Verifikasi akun warga <span aria-hidden="true">→</span></a></article>
          <article className="service-card"><span className="service-icon icon-blue">⌘</span><h3>Untuk tenaga kesehatan</h3><p>Ikuti perjalanan pelayanan ibu dan anak secara lebih terstruktur dan terhubung.</p><a href="/login">Masuk workspace ASN <span aria-hidden="true">→</span></a></article>
        </div>
      </section>

      <section className="highlights" id="tentang" aria-label="Tentang JogjaKIA">
        {highlights.map((item) => <div className="highlight" key={item.value}><strong>{item.value}</strong><span>{item.label}</span></div>)}
        <div className="highlight-note"><span aria-hidden="true">✳</span><p>Dirancang untuk mendukung layanan yang <strong>lebih dekat dan berkesinambungan.</strong></p></div>
      </section>

      <footer className="site-footer" id="masuk"><a className="brand footer-brand" href="#beranda"><span className="brand-mark" aria-hidden="true">✚</span><span className="brand-copy"><strong>Jogja<span>KIA</span></strong><small>DAERAH ISTIMEWA YOGYAKARTA</small></span></a><p>Layanan Kesehatan Ibu dan Anak<br />Daerah Istimewa Yogyakarta</p><span className="footer-credit">Hangat, dekat, berkesinambungan <span aria-hidden="true">✳</span></span></footer>
    </main>
  );
}
