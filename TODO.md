# Roadmap Implementasi JogjaKIA

Daftar ini mengurutkan pekerjaan berdasarkan dependensi. Item yang masih berupa rancangan harus dikonfirmasi bersama pemilik domain dan integrasi sebelum implementasi.

## Fase 1 — Fondasi, IAM, dan verifikasi

- [ ] Tetapkan struktur monorepo untuk backend Go, frontend Next.js, dan konfigurasi deployment.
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

## Fase 4 — Kesiapan operasional

- [ ] Dokumentasikan strategi audit, backup, pemantauan, dan pemulihan kegagalan integrasi.
- [ ] Tetapkan kontrol akses serta kebijakan retensi untuk data klinis dan dokumen identitas.
- [ ] Siapkan pipeline build dan deployment sesuai lingkungan target.
