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

## Fase 1 — Fondasi, IAM, dan verifikasi

- [ ] Tetapkan struktur monorepo untuk backend Go, frontend Next.js, dan konfigurasi deployment.
- [ ] Buat proyek Next.js App Router di Vercel dan siapkan deployment Preview untuk branch kerja.
- [ ] Siapkan pemisahan environment Development, Preview, dan Production serta dokumentasikan pengelolaan environment variables tanpa rahasia di repositori.
- [ ] Tetapkan domain frontend, URL API backend, CORS, dan callback SSO/OAuth per lingkungan.
- [ ] Siapkan PostgreSQL 17 dan alur migrasi database.
- [ ] Buat migrasi awal untuk pengguna, penetapan peran, wilayah DIY, dan fasilitas kesehatan.
- [ ] Tetapkan kontrak SSO Pemprov DIY (OIDC) dan Google OAuth2.
- [ ] Tetapkan kontrak pemeriksaan NIK/DTSEN serta penyimpanan dokumen KTP.
- [ ] Bangun alur pengajuan dan dashboard verifikator untuk empat status verifikasi.
- [ ] Implementasikan RBAC berjenjang dan validasi cakupan wilayah/fasilitas.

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

- [ ] Implementasikan Web App Manifest, ikon, warna tema, dan metadata instalasi PWA.
- [ ] Pastikan portal responsif dan dapat dipasang pada browser/perangkat yang kompatibel.
- [ ] Siapkan service worker untuk aset statis dan app shell yang aman; kecualikan API klinis, token, dan data identitas dari cache offline secara default.
- [ ] Definisikan pembaruan service worker agar rilis versi baru tidak mengganggu alur klinis.
- [ ] Validasi pengalaman PWA pada perangkat dan browser target.

## Fase 5 — Kesiapan operasional

- [ ] Dokumentasikan strategi audit, backup, pemantauan, dan pemulihan kegagalan integrasi.
- [ ] Tetapkan kontrol akses serta kebijakan retensi untuk data klinis dan dokumen identitas.
- [ ] Siapkan pipeline build dan deployment Vercel untuk Preview dan Production.
- [ ] Deploy backend Go, PostgreSQL, penyimpanan dokumen, dan worker integrasi pada layanan terpisah yang memenuhi kebutuhan operasional dan tata kelola data.
- [ ] Verifikasi domain, HTTPS, environment variables, callback autentikasi, CORS, backup, dan pemantauan sebelum rilis produksi.
