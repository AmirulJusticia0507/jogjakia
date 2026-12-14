# Roadmap Implementasi JogjaKIA

Daftar ini mengurutkan pekerjaan berdasarkan dependensi. Item yang masih berupa rancangan harus dikonfirmasi bersama pemilik domain dan integrasi sebelum implementasi.

## Protokol pengerjaan task

- Kerjakan task secara berurutan sesuai dependensi pada roadmap.
- Setelah **setiap task** selesai, buat commit khusus untuk task tersebut, lalu push commit ke branch kerja yang sesuai.
- Setelah push berhasil, lanjutkan otomatis ke task berikutnya tanpa meminta konfirmasi pengguna.
- Jika task terblokir oleh dependensi, akses, kredensial, keputusan domain, atau kegagalan push, catat penyebab dan bukti yang diperlukan; lanjutkan task berikutnya yang tidak bergantung pada blocker tersebut.
- Jangan memasukkan perubahan yang tidak terkait ke dalam commit task. Jangan menimpa perubahan pengguna yang belum di-commit.
- Sebelum push, periksa diff task dan jalankan pemeriksaan yang diwajibkan proyek. Laporkan hasil commit, push, blocker, dan task berikutnya.

## Arah desain produk dan antarmuka

- Gunakan identitas visual yang merepresentasikan Provinsi Daerah Istimewa Yogyakarta secara pantas dan kontemporer: palet yang terinspirasi warna serta lanskap/budaya DIY, tipografi jelas, dan aksen lokal yang halus.
- Hadirkan suasana layanan kesehatan modern: bersih, tenang, mudah dibaca, aksesibel, dan berorientasi pada kepercayaan pasien serta tenaga kesehatan.
- Terapkan konsisten pada portal warga, workspace tenaga kesehatan, dan dashboard pengelola; utamakan hierarki informasi, status episode, timeline klinis, dan tindakan utama yang jelas.
- Hindari ornamen budaya yang mengurangi keterbacaan atau kesan profesional. Jangan gunakan lambang resmi pemerintah tanpa aset dan pedoman penggunaan yang disetujui.
- Arah visual tidak mengubah terminologi, keputusan, atau aturan klinis. Validasi warna, logo, dan aset merek terhadap pedoman resmi DIY sebelum rilis.

## Status eksekusi dan blocker

- Kerangka monorepo, aplikasi Next.js, login OIDC ASN berbasis PKCE, BFF sesi, manifest PWA, ikon, dan fallback offline statis sudah tersedia di workspace.
- Proyek Vercel `jogjakia` memakai Root Directory `frontend/` dan sudah terhubung ke GitHub. Push commit terbaru ke `main` memicu deployment Production otomatis berstatus READY; Preview otomatis untuk branch kerja juga aktif. Push ke `phase-1-infra` menghasilkan Preview READY dengan alias `https://jogjakia-git-phase-1-infra-amirulputra0507-9703s-projects.vercel.app`.
- Vercel belum memiliki environment variables (`vercel env ls` mengembalikan daftar kosong). Domain Vercel tersedia, tetapi backend URL dan callback SSO belum dikonfigurasi; login ASN belum dapat selesai. Matriks yang perlu diisi tersedia di [deploy/environments.md](deploy/environments.md).
- Helper lokal mendokumentasikan realm SSO ASN `satriya`, client `diy-gov`, dan pertukaran sesi melalui `/auth/exchange`. Discovery issuer resmi merespons dan mengiklankan PKCE `S256`; status Standard Flow client dan callback masih perlu dikonfirmasi.
- Backend Go menyediakan `/healthz`, `/readyz`, exchange OIDC ASN, exchange Keycloak non-ASN terkonfigurasi, sesi opaque, `/me`, logout, dan endpoint RBAC. Token diverifikasi lewat discovery/JWKS dan UserInfo; login tetap memerlukan realm/client dan callback yang aktif.
- Keycloak non-ASN lokal sudah diprovisikan melalui profil Compose `keycloak` (realm `jogjakia`, issuer `http://localhost:8182/realms/jogjakia`). Discovery, import realm, Authorization Code + PKCE, dan login uji non-ASN berhasil; provisioning lingkungan bersama belum dilakukan. Template dan batasan ada di [deploy/keycloak/](deploy/keycloak/README.md).
- Alur verifikasi non-ASN sudah diimplementasikan: pengajuan multipart dengan KTP, antrean verifikator, keputusan approve/reject, audit akses dokumen, dan empat status hasil yang diturunkan backend. Halaman `/verifikasi` dan `/verifikator` tersedia. Verifikator sementara dibatasi `kia.diy`; kontrak DTSEN, penyimpanan produksi, dan kebijakan verifikator masih terbuka.
- Skema awal dan migrator telah diverifikasi pada PostgreSQL 17 lokal: container sehat, `pg_isready` menerima koneksi, migrasi dari database kosong berhasil dan idempoten, serta `/healthz` dan `/readyz` mengembalikan `200`. Port host `5432` dan `55432` diblokir rentang port Windows; verifikasi host memakai `65432`.

## Fase 1 — Fondasi, IAM, dan verifikasi

- [x] Tetapkan struktur monorepo untuk backend Go, frontend Next.js, dan konfigurasi deployment.
- [x] Buat aplikasi Next.js App Router di workspace.
- [x] Hubungkan `frontend/` ke proyek Vercel dan buat deployment Preview pertama.
- [x] Hubungkan Git integration agar perubahan branch membuat deployment Preview otomatis.
- [x] Siapkan contoh environment Development dan dokumentasikan variable server-only tanpa rahasia di repositori.
- [ ] Isi dan verifikasi environment Preview serta Production di Vercel; URL backend dan kredensial client per lingkungan belum tersedia. Rujukan: [deploy/environments.md](deploy/environments.md).
- [x] Tetapkan model akses API melalui BFF server-side; CORS browser tetap ditutup selama API tidak diakses langsung lintas origin.
- [ ] Tetapkan domain frontend, URL API backend, dan callback SSO/OAuth per lingkungan. Draf matriks: [deploy/environments.md](deploy/environments.md).
- [x] Tambahkan konfigurasi Docker Compose PostgreSQL 17 dengan volume persisten dan port loopback.
- [x] Jalankan PostgreSQL 17, verifikasi `pg_isready`, dan eksekusi runner migrasi dari database kosong; port host `5432`/`55432` diblokir rentang port Windows, verifikasi host memakai `65432`.
- [x] Tetapkan runner migrasi transaksional serta skema awal pengguna, pengajuan verifikasi, penetapan peran, wilayah DIY, dan fasilitas kesehatan.
- [x] Catat kontrak awal SSO ASN DIY (realm `satriya`, client `diy-gov`, redirect OIDC/PKCE, exchange `/auth/exchange`) dari helper lokal.
- [x] Verifikasi OIDC discovery issuer SSO ASN dan dukungan PKCE `S256`.
- [ ] Konfirmasi Standard Flow client, audience/authorized party, klaim UserInfo, callback URI, dan cookie sesi dengan pengelola SSO. Draf kontrak dan daftar pertanyaan: [deploy/identity-contract.md](deploy/identity-contract.md).
- [x] Siapkan jalur login OIDC non-ASN yang terpisah, dikonfigurasi dengan issuer/client Keycloak tersendiri, dan membuat akun awal berstatus belum terverifikasi.
- [x] Implementasikan validasi assertion ASN di backend, sesi opaque server-side, profil `/me`, logout, dan middleware sesi.
- [x] Sambungkan endpoint penetapan peran ke actor ID tepercaya dari sesi server.
- [ ] Provision realm Keycloak JogjaKIA yang terpisah untuk pengguna non-ASN pada lingkungan bersama. Realm lokal sudah diimpor dan diverifikasi; TLS, database persisten, domain, dan callback lingkungan bersama belum tersedia. Template: [deploy/keycloak/](deploy/keycloak/README.md).
- [ ] Tetapkan kebijakan realm non-ASN, registrasi, OTP/MFA, dan verifikasi identitas. Draf: [deploy/identity-contract.md](deploy/identity-contract.md).
- [ ] Tetapkan kontrak pemeriksaan NIK/DTSEN serta penyimpanan dokumen KTP. Draf: [deploy/identity-contract.md](deploy/identity-contract.md).
- [x] Bangun alur pengajuan dan dashboard verifikator untuk empat status verifikasi. Backend menurunkan status dari dimensi `dtsen_registered` dan `diy_resident`; verifikator sementara dibatasi `kia.diy` sampai pemetaan peran ditetapkan.
- [x] Implementasikan layanan internal penetapan peran dengan eligibility dan cakupan wilayah/fasilitas berjenjang.
- [x] Hubungkan layanan RBAC ke endpoint dengan aktor dari sesi server tervalidasi.
- [x] Sediakan perintah operator satu-kali untuk bootstrap admin DIY pertama setelah akun ASN masuk SSO.
- [ ] Jalankan bootstrap pada lingkungan tujuan setelah subject OIDC admin awal ditetapkan dan diverifikasi.

## Fase 2 — Registri subjek dan episode layanan

- [ ] Tetapkan kontrak People-Service dan proses rekonsiliasi identitas.
- [ ] Implementasikan subjek sementara bayi, termasuk bayi kembar dan pemadanan NIK setelah diterbitkan.
- [ ] Implementasikan episode Catin, skrining pranikah, dan pencatatan imunisasi Td.
- [ ] Implementasikan episode ANC, validasi HPHT, kalkulasi HPL, serta penentuan kunjungan K1–K8 di backend.
- [ ] Tetapkan aturan kompatibilitas laporan K4/K6 historis.
- [ ] Implementasikan peristiwa persalinan secara atomik: penutupan ANC, pembukaan PNC, serta pembuatan subjek dan episode Neonatal bila bayi lahir hidup.
- [ ] Implementasikan penutupan episode PNC dan Neonatal berdasarkan aturan tanggal yang disetujui.

## Fase 3 — Rekam klinis, imunisasi, dan integrasi

- [ ] Implementasikan formulir ANC, PNC, dan Neonatal berdasarkan kamus data klinis yang disepakati.
- [ ] Implementasikan pencatatan imunisasi menggunakan kode vaksin KFA.
- [ ] Pastikan setiap catatan KIPI terhubung ke imunisasi yang valid.
- [ ] Implementasikan outbox dan worker asinkron untuk integrasi SATUSEHAT FHIR R4.
- [ ] Tetapkan indikator dan definisi dashboard untuk Dinas Kesehatan DIY serta kabupaten/kota.

## Fase 4 — PWA dan pengalaman pengguna

- [x] Implementasikan Web App Manifest, ikon, warna tema, dan metadata instalasi PWA.
- [x] Pastikan portal responsif dan dapat dipasang pada browser/perangkat yang kompatibel.
- [x] Siapkan service worker untuk aset statis dan app shell yang aman; kecualikan API klinis, token, dan data identitas dari cache offline secara default.
- [x] Definisikan pembaruan service worker agar rilis versi baru tidak mengganggu alur klinis.
- [ ] Validasi pengalaman PWA pada perangkat dan browser target.

## Fase 5 — Kesiapan operasional

- [ ] Dokumentasikan strategi audit, backup, pemantauan, dan pemulihan kegagalan integrasi.
- [ ] Tetapkan kontrol akses serta kebijakan retensi untuk data klinis dan dokumen identitas.
- [x] Siapkan build dan deployment Preview Vercel untuk aplikasi frontend.
- [x] Aktifkan pipeline deployment Git Vercel; deployment `main` otomatis telah berstatus READY.
- [ ] Isi konfigurasi Production dan verifikasi login, domain, callback, serta backend sebelum rilis fungsional.
- [ ] Deploy backend Go, PostgreSQL, penyimpanan dokumen, dan worker integrasi pada layanan terpisah yang memenuhi kebutuhan operasional dan tata kelola data.
- [ ] Verifikasi domain, HTTPS, environment variables, callback autentikasi, CORS, backup, dan pemantauan sebelum rilis produksi.
