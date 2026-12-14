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
- Proyek Vercel `jogjakia` memakai Root Directory `frontend/` dan terhubung ke GitHub. Deployment Production `main` dan Preview branch `phase-1-verification` berstatus READY. Belum ada domain kustom; alias, callback, dan status deployment dicatat di [deploy/environments.md](deploy/environments.md).
- Environment Vercel sebagian terisi: `SSO_REALM_URL` ada pada Preview/Production; `SSO_CLIENT_ID=diy-gov` dan `SSO_REDIRECT_URI` disiapkan untuk kedua environment (Preview khusus branch `phase-1-verification`); `DATABASE_URL` hanya ada di Production pada proyek frontend. `BACKEND_URL` dan environment Keycloak non-ASN belum tersedia. Callback belum didaftarkan/diuji oleh pengelola SSO.
- Helper lokal mendokumentasikan realm SSO ASN `satriya`, client `diy-gov`, dan pertukaran sesi melalui `/auth/exchange`. Discovery issuer resmi merespons dan mengiklankan PKCE `S256`; status Standard Flow client dan callback masih perlu dikonfirmasi.
- Backend Go menyediakan `/healthz`, `/readyz`, exchange OIDC ASN, exchange Keycloak non-ASN terkonfigurasi, sesi opaque, `/me`, logout, dan endpoint RBAC. Token diverifikasi lewat discovery/JWKS dan UserInfo; login tetap memerlukan realm/client dan callback yang aktif.
- Keycloak non-ASN lokal sudah diprovisikan melalui profil Compose `keycloak` (realm `jogjakia`, issuer `http://localhost:8182/realms/jogjakia`). Discovery, import realm, Authorization Code + PKCE, dan login uji non-ASN berhasil; provisioning lingkungan bersama belum dilakukan. Template dan batasan ada di [deploy/keycloak/](deploy/keycloak/README.md).
- Alur verifikasi non-ASN sudah diimplementasikan: pengajuan multipart dengan KTP, antrean verifikator, keputusan approve/reject, audit akses dokumen, dan empat status hasil yang diturunkan backend. Halaman `/verifikasi` dan `/verifikator` tersedia. Verifikator sementara dibatasi `kia.diy`; kontrak DTSEN, penyimpanan produksi, dan kebijakan verifikator masih terbuka.
- Skema awal dan migrator telah diverifikasi pada PostgreSQL 17 lokal: container sehat, `pg_isready` menerima koneksi, migrasi dari database kosong berhasil dan idempoten, serta `/healthz` dan `/readyz` mengembalikan `200`. Port host `5432` dan `55432` diblokir rentang port Windows; verifikasi host memakai `65432`.

## Fase 1 — Fondasi, IAM, dan verifikasi

> Fase 1 belum dapat dinyatakan selesai: beberapa butir memerlukan URL/kredensial dan konfigurasi penyedia eksternal, penetapan kebijakan, serta provisioning yang belum tersedia. Butir yang belum dicentang adalah blocker nyata, bukan pekerjaan yang sudah terverifikasi.

- [x] Tetapkan struktur monorepo untuk backend Go, frontend Next.js, dan konfigurasi deployment.
- [x] Buat aplikasi Next.js App Router di workspace.
- [x] Hubungkan `frontend/` ke proyek Vercel dan buat deployment Preview pertama.
- [x] Hubungkan Git integration agar perubahan branch membuat deployment Preview otomatis.
- [x] Siapkan contoh environment Development dan dokumentasikan variable server-only tanpa rahasia di repositori.
- [ ] Lengkapi dan verifikasi environment Preview serta Production di Vercel. Realm, client ID, dan callback target sudah disimpan; masih perlu URL backend publik HTTPS, konfirmasi Standard Flow/client, serta realm non-ASN bersama. Rujukan: [deploy/environments.md](deploy/environments.md).
- [x] Tetapkan model akses API melalui BFF server-side; CORS browser tetap ditutup selama API tidak diakses langsung lintas origin.
- [ ] Tetapkan domain frontend, URL API backend, dan callback SSO/OAuth per lingkungan. Alias Vercel dan callback target tersedia, tetapi domain kustom/backend belum ada serta callback belum didaftarkan ke SSO. Draf: [deploy/environments.md](deploy/environments.md).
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

- [ ] Integrasikan lookup DTSEN People-Service dan tetapkan proses rekonsiliasi identitas. **API lokal telah ditelaah:** lookup NIK, HMAC, scope kolom, serta grant endpoint didokumentasikan di [deploy/people-service-contract.md](deploy/people-service-contract.md). **Terblokir:** approval/grant client JogjaKIA, kredensial dan URL lingkungan, dasar akses, audit per individu, serta kontrak merge identitas belum ditetapkan.
- [ ] Implementasikan subjek sementara bayi dan rekonsiliasi identitas.
  - [x] Buat subjek bayi lokal saat pencatatan hasil persalinan, termasuk bayi kembar dengan urutan lahir, dalam transaksi yang sama dengan episode Neonatal.
  - [ ] Padankan NIK/People-Service setelah verifikasi. API People-Service yang tersedia hanya lookup DTSEN per NIK dan tidak menyediakan kontrak rekonsiliasi klinis.
- [ ] Implementasikan episode Catin, skrining pranikah, dan pencatatan imunisasi Td.
  - [x] Buat episode awal Catin melalui backend.
  - [x] Catat riwayat status tetanus T0–T5 dan pemberian Td aktual dengan kode KFA; endpoint mensyaratkan skrining lebih dahulu dan tidak meresepkan jadwal dosis.
  - [ ] Lengkapi kamus skrining pranikah (pemeriksaan klinis/laboratorium dan konseling) setelah definisi data serta akses privasi disepakati pemilik klinis.
  - [ ] Validasi penggunaan status T dan urutan dosis individual bersama pemilik klinis sebelum dipakai operasional.
- [ ] Implementasikan episode ANC, validasi HPHT, kalkulasi HPL, serta penentuan kunjungan K1–K8 di backend.
  - [x] Buat episode ANC dengan HPHT sebagai `period_start` dan hitung estimasi HPL = HPHT + 280 hari.
  - [x] Hitung K1–K6 backend dari HPHT, trimester, dan urutan kunjungan; kode K7/K8 hanya untuk tambahan trimester 3 dengan alasan. Endpoint encounter tidak menerima kode bebas dari frontend.
  - [ ] Tetapkan koreksi HPHT, booking terlambat, kunjungan berulang, dan validasi dokter di K5 bersama pemilik klinis.
- [ ] Tetapkan aturan kompatibilitas laporan K4/K6 historis. **Terblokir:** definisi laporan lama dan sumber data historis belum tersedia.
- [x] Implementasikan transisi hasil kehamilan secara atomik: catat persalinan/abortus/kematian maternal dan tutup ANC; persalinan membuat PNC bila ibu hidup; bayi lahir hidup mendapat subjek dan episode Neonatal; lahir mati dicatat tanpa episode Neonatal. Kematian berikutnya menutup episode PNC/Neonatal aktif.
- [ ] Tetapkan alur transisi saat pasien berpindah fasilitas dan validasi hasil bersama pemilik klinis.
- [x] Implementasikan penutupan otomatis episode PNC setelah hari ke-42 dan Neonatal setelah hari ke-28 memakai tanggal kalender `Asia/Jakarta`; scheduler berjalan saat API aktif dan memproses episode aktif/on-hold.
- [ ] Sahkan interpretasi batas waktu/jam KF/KN dan penanganan kunjungan di luar interval sebelum kalkulasi kode dipakai pada Encounter.

Temuan API People-Service dan keputusan integrasi yang masih dibutuhkan dicatat di [deploy/people-service-contract.md](deploy/people-service-contract.md). Dokumentasi lokal belum membuktikan client JogjaKIA telah diizinkan pada deployment.

## Fase 3 — Rekam klinis, imunisasi, dan integrasi

- [ ] Implementasikan formulir ANC, PNC, dan Neonatal berdasarkan kamus data klinis yang disepakati. API episode/kunjungan tersedia; formulir terstruktur menunggu kamus ANC/PNC/Neonatal yang disahkan pemilik klinis.
- [x] Implementasikan pencatatan imunisasi menggunakan kode vaksin KFA pada API klinis; produk harus aktif dan ditandai `dipakai` pada master vaksin. Endpoint Catin Td tetap memakai alur skrining khusus.
- [x] Pastikan setiap catatan KIPI terhubung ke imunisasi yang valid. API KIPI memvalidasi imunisasi, fasilitas, tenaga kesehatan, dan Encounter opsional; foreign key `immunization_id` diwajibkan database.
- [ ] Implementasikan outbox dan worker asinkron untuk integrasi SATUSEHAT FHIR R4. URL sandbox OAuth/base sudah dicatat di `.env.example`; client ID/secret dan ID organisasi belum tersedia. Endpoint token, kontrak profil/mapping resource, dan aturan retry/idempotensi masih harus diverifikasi sebelum payload operasional dikirim.
- [x] Sediakan baseline dashboard operasional untuk Dinas Kesehatan DIY, kabupaten/kota, dan faskes dengan scope role: episode menurut jenis/status, Encounter, imunisasi, dan laporan KIPI per rentang tanggal; tampilkan hitungan agregat tanpa identitas pasien.
  - [ ] Sahkan indikator mutu/target program, denominator, dan kebutuhan pelaporan bersama pemilik program klinis; baseline tidak menghitung prevalensi atau capaian target.

## Fase 4 — PWA dan pengalaman pengguna

- [x] Implementasikan Web App Manifest, ikon, warna tema, dan metadata instalasi PWA.
- [x] Pastikan portal responsif dan dapat dipasang pada browser/perangkat yang kompatibel.
- [x] Siapkan service worker untuk aset statis dan app shell yang aman; kecualikan API klinis, token, dan data identitas dari cache offline secara default.
- [x] Definisikan pembaruan service worker agar rilis versi baru tidak mengganggu alur klinis.
- [ ] Validasi pengalaman PWA pada perangkat dan browser target.

## Fase 5 — Kesiapan operasional

- [ ] Selesaikan strategi audit, backup, pemantauan, dan pemulihan kegagalan integrasi. Draf kondisi dan runbook ada di [deploy/operations.md](deploy/operations.md); RPO/RTO, retensi, alert, uji restore, audit klinis, dan prosedur worker masih harus disepakati/diverifikasi.
- [ ] Tetapkan kontrol akses serta kebijakan retensi untuk data klinis dan dokumen identitas.
- [x] Siapkan build dan deployment Preview Vercel untuk aplikasi frontend.
- [x] Aktifkan pipeline deployment Git Vercel; deployment `main` otomatis telah berstatus READY.
- [ ] Isi konfigurasi Production dan verifikasi login, domain, callback, serta backend sebelum rilis fungsional.
  - [x] Frontend Next.js memiliki deployment Production di Vercel dengan alias HTTPS.
  - [ ] Tetapkan domain frontend final dan samakan `SSO_REDIRECT_URI` dengan `https://<domain>/api/auth/callback`; daftarkan callback itu di client SSO.
  - [ ] Isi `BACKEND_URL` ke API Go publik ber-HTTPS, lalu verifikasi `/api/backend/me` (saat ini melaporkan 503 karena backend belum tersedia/terkonfigurasi).
  - [ ] Lengkapi environment non-ASN Production dan verifikasi login ASN serta non-ASN end-to-end. Login saat ini kembali dengan `error=config`; konfigurasi callback/issuer Production perlu diperbaiki.
- [ ] Deploy backend Go di Railway; frontend tetap di Vercel. Panduan service dan Dockerfile tersedia di [deploy/railway.md](deploy/railway.md). Service belum dibuat: Railway CLI gagal menemukan home directory di sandbox, `RAILWAY_TOKEN` tidak tersedia, dan Docker daemon tidak dapat diakses.
  - [x] PostgreSQL Neon dan migrasi database tersedia; koneksi database yang ada pada proyek Vercel frontend tidak menggantikan API Go.
  - [ ] Buat service backend Railway, isi secret server, jalankan migrasi terkontrol, dan tetapkan domain HTTPS untuk Preview/Production.
  - [ ] Siapkan object storage privat untuk dokumen KTP, retensi/penghapusan, dan kontrol akses; penyimpanan lokal belum layak untuk deployment terdistribusi.
  - [ ] Deploy worker SATUSEHAT setelah kredensial, organisasi, profil FHIR, dan kebijakan retry/idempotensi disahkan; outbox/worker belum diimplementasikan.
- [ ] Verifikasi domain, HTTPS, environment variables, callback autentikasi, CORS, backup, dan pemantauan sebelum rilis produksi.
  - [x] Alias Vercel memakai HTTPS; akses BFF same-origin tidak memerlukan CORS browser lintas origin.
  - [ ] Verifikasi domain final, environment Vercel aktif pada deployment terbaru, callback terdaftar, serta konektivitas backend dari Vercel.
  - [ ] Tetapkan backup PostgreSQL dan dokumen, uji pemulihan, serta pemantauan/alert untuk API, database, storage, dan worker.
