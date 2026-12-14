# Strategi Audit, Backup, Pemantauan, dan Pemulihan

Status: draf 14 Desember 2026. Bagian yang ditandai **sudah ada** dapat dibuktikan di repositori; bagian **keputusan** masih memerlukan pemilik layanan, keamanan, atau operator. Dokumen ini tidak menggantikan prosedur resmi instansi.

## 1. Kontrol akses

### 1.1 Yang sudah ada

- **RBAC berjenjang** pada `user_role_assignments`: `kia.diy`, `kia.kabkota`, `kia.faskes`, `kia.nakes`, dengan constraint bahwa `kia.kabkota` wajib punya `scope_region_id`, sedangkan `kia.faskes`/`kia.nakes` wajib punya `scope_facility_id`. Penetapan peran diperiksa backend, bukan frontend.
- **Sesi opaque server-side** di `user_sessions` dengan `expires_at` dan `revoked_at`; logout mencabut sesi, bukan hanya menghapus cookie.
- **Audit akses dokumen KTP** di `verification_document_access` (`submission_id`, `user_id`, `accessed_at`). Setiap unduhan KTP lewat `GET /verification/submissions/{id}/ktp` mencatat baris baru.
- **Soft delete** (`deleted_at`) pada tabel klinis dan identitas, sehingga penghapusan tidak menghilangkan jejak secara langsung.
- **Penyimpanan dokumen** dengan batas 8 MB, deteksi tanda tangan berkas JPEG/PNG/PDF, kunci dibuat server (tidak dari nama berkas pengguna), dan penyimpanan di luar direktori publik.
- **BFF server-side**: browser tidak memegang token; backend hanya dijangkau lewat route Next.js dengan cookie sesi `HttpOnly`.

### 1.2 Keputusan yang masih diperlukan

| ID | Keputusan | Pemilik |
| --- | --- | --- |
| A1 | Siapa yang boleh melihat dokumen KTP: hanya verifikator, atau juga supervisor dan auditor? | Pemilik layanan + keamanan |
| A2 | Apakah akses baca data klinis per pasien juga diaudit (bukan hanya KTP)? | Pemilik klinis + keamanan |
| A3 | Retensi baris `verification_document_access` dan siapa yang boleh membacanya. | Keamanan |
| A4 | Apakah verifikator boleh lintas kabupaten/kota atau dibatasi pada wilayahnya. | Pemilik layanan |

## 2. Audit

### 2.1 Yang sudah ada

- Jejak akses dokumen KTP (`verification_document_access`).
- `schema_migrations` mencatat versi migrasi yang diterapkan beserta waktu.
- Keputusan verifikasi tersimpan pada pengajuan (status, aktor, waktu) sehingga perubahan status dapat ditelusuri.

### 2.2 Yang belum ada

- Tabel audit umum untuk perubahan data klinis (siapa mengubah apa dan kapan). Saat ini hanya perubahan status verifikasi dan akses dokumen yang tercatat eksplisit.
- Pengiriman log ke penyimpanan terpusat dan retensi log aplikasi.
- Kebijakan bahwa log tidak boleh memuat token, kode otorisasi, NIK, atau isi dokumen. Aturan ini sudah menjadi kewajiban di `environments.md` bagian 7, tetapi belum ada pemeriksaan otomatis.

Keputusan yang diperlukan: cakupan audit (A2), retensi (A3), dan apakah audit harus *append-only* dengan hak tulis terpisah dari aplikasi.

## 3. Backup

### 3.1 Kebutuhan minimum

- **PostgreSQL**: backup harian penuh + WAL/point-in-time recovery bila tersedia; uji restore berkala, bukan hanya membuat backup.
- **Dokumen KTP**: penyimpanan objek privat dengan versioning atau backup terpisah; backup database saja tidak memulihkan berkas.
- **Rahasia**: kredensial SSO, `DATABASE_URL`, dan kunci enkripsi disimpan di secret manager, bukan di repositori atau backup biasa.

### 3.2 Sasaran yang perlu ditetapkan

| Butir | Nilai usulan | Keputusan |
| --- | --- | --- |
| RPO (kehilangan data maksimum) | ≤ 15 menit untuk data klinis | Operator + pemilik klinis |
| RTO (waktu pemulihan) | ≤ 4 jam | Operator |
| Retensi backup harian | 30 hari | Keamanan |
| Retensi backup bulanan | 12 bulan | Keamanan |
| Frekuensi uji restore | Triwulanan, didokumentasikan | Operator |

Angka di atas adalah **usulan**, belum disetujui. Belum ada database produksi, sehingga backup belum dapat dikonfigurasi atau diuji.

## 4. Pemantauan

### 4.1 Yang sudah tersedia untuk dipantau

- `GET /healthz` (proses hidup) dan `GET /readyz` (koneksi PostgreSQL dan OIDC discovery). `readyz` mengembalikan `503` bila dependensi tidak siap.
- Healthcheck container pada `backend/Dockerfile` memakai `/healthz`.
- `npm run verify:env -- <origin>` memeriksa login, callback, dan BFF dari luar.

### 4.2 Sinyal yang perlu dipantau di produksi

- Tingkat error 5xx API dan route BFF, serta latensi `p95`.
- Status `readyz` dan waktu discovery OIDC; kegagalan discovery memutus login.
- Kegagalan exchange token dan lonjakan `error=config`/`error=state` pada login.
- Ruang disk direktori `KTP_STORAGE_DIR` dan jumlah dokumen gagal simpan.
- Kegagalan migrasi dan status antrean worker integrasi (bila sudah ada).
- Akses dokumen KTP yang tidak wajar (volume per aktor/waktu).

Ambang dan saluran notifikasi (mis. on-call, email dinas) belum ditetapkan.

## 5. Pemulihan kegagalan integrasi

| Kegagalan | Dampak | Tindakan minimum |
| --- | --- | --- |
| OIDC discovery SSO tidak tersedia | Login ASN gagal | `readyz` merah; tampilkan pesan di `/login`; jangan menerima assertion yang tidak terverifikasi |
| Keycloak non-ASN tidak tersedia | Login non-ASN gagal | Pisahkan jalur; login ASN tetap berjalan |
| PostgreSQL tidak tersedia | Seluruh API gagal | `readyz` `503`; pulihkan dari backup/PITR; jalankan migrasi yang tertunda |
| Penyimpanan KTP penuh/gagal | Pengajuan verifikasi gagal | Tolak unggahan dengan pesan jelas; jangan setujui pengajuan tanpa dokumen |
| Backend tidak terjangkau dari Vercel | BFF `502`/`503` | Tampilkan status; jangan fallback ke cache untuk data klinis |
| Integrasi eksternal (DTSEN/SATUSEHAT) gagal | Lookup/pengiriman tertunda | Antrekan dan ulangi; jangan menebak data identitas |

Prinsip: kegagalan integrasi tidak boleh menyebabkan sistem menerima data yang tidak terverifikasi atau menampilkan data lama seolah-olah terkini.

## 6. Retensi data

Kebijakan retensi **belum ditetapkan**. Yang perlu diputuskan:

- Retensi rekam klinis mengikuti ketentuan yang berlaku bagi fasilitas kesehatan; angka pastinya harus dari pemilik klinis/regulasi, bukan asumsi teknis.
- Retensi dokumen KTP setelah verifikasi selesai: berapa lama disimpan, kapan dihapus, dan bagaimana penghapusan dibuktikan.
- Retensi data verifikasi yang ditolak.
- Retensi log audit dan backup.
- Prosedur permintaan penghapusan oleh subjek data.

Sampai kebijakan ini ada, dokumen KTP disimpan tanpa batas waktu penghapusan otomatis. Ini adalah risiko yang harus diselesaikan sebelum data nyata diproses.
