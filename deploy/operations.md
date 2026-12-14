# Runbook kesiapan operasional

Status: draf engineering. Ini mencatat kontrol yang tersedia dan pekerjaan yang harus disepakati sebelum Production menyimpan data klinis atau dokumen identitas.

## Health, deployment, dan pemantauan

- API menyediakan `GET /healthz` untuk liveness dan `GET /readyz` untuk kesiapan PostgreSQL serta discovery OIDC ASN. Railway harus memakai `/readyz` sebagai health check service.
- Vercel menjalankan frontend/BFF; Railway menjalankan API Go. URL backend hanya dipasang pada `BACKEND_URL` server-side di Vercel. Jangan menaruh URL database atau secret pada variabel `NEXT_PUBLIC_*`.
- Log aplikasi saat ini berupa log proses standar. Pastikan provider menyimpan log dengan akses terbatas dan retensi yang ditetapkan; jangan mencatat token, kode OAuth, NIK, isi request klinis, atau berkas KTP.
- Belum ada metrik aplikasi, alert, atau dashboard insiden yang diprovisikan. Tetapkan pemilik on-call, kanal alert, ambang availability/error/latency, dan prosedur eskalasi sebelum layanan disebut siap.

## Audit dan kontrol akses

- Unduhan dokumen KTP dicatat di `verification_document_access` dengan submission, pengguna, dan waktu akses.
- Belum ada audit trail menyeluruh untuk baca/perubahan seluruh data klinis dan administrasi. Tetapkan event yang wajib dicatat, aktor, tujuan akses, proteksi perubahan/penghapusan, retensi, dan prosedur ekspor untuk audit.
- Terapkan RBAC/scope yang ada, least privilege untuk database dan secret, serta pisahkan akses operator dari akses klinis. Uji backup dan audit tanpa menyalin data pasien ke log.

## Backup dan pemulihan

- PostgreSQL produksi perlu backup terjadwal, enkripsi, retensi, akses pemulihan terbatas, dan uji restore berkala. Neon/Railway backup harus dikonfigurasi dan diverifikasi pada akun/plan yang digunakan.
- File KTP memakai filesystem lokal. Untuk deployment Railway, path `/data/ktp` harus berada pada volume persisten. Tetapkan backup terpisah/enkripsi, retensi, penghapusan yang konsisten dengan metadata database, dan uji restore sebelum menerima dokumen nyata.
- Nilai RPO/RTO, jadwal/retensi backup, wilayah penyimpanan, pemilik pemulihan, serta frekuensi uji restore masih TBD dan perlu persetujuan pemilik layanan/tata kelola data.
- Simulasikan kehilangan koneksi database, pemulihan database dan volume, serta deploy rollback; dokumentasikan hasil dan waktu pemulihan.

## Kegagalan integrasi

- Worker/outbox SATUSEHAT belum dibuat. Sebelum mengaktifkan pengiriman, tetapkan idempotensi, retry dengan backoff, dead-letter/reconciliation, batas laju, alarm antrean tertua/gagal, dan prosedur replay aman.
- Jangan mengulang operasi klinis secara manual sebelum status di SATUSEHAT direkonsiliasi untuk mencegah duplikasi.

## Persetujuan yang masih diperlukan

- [ ] Tetapkan RPO, RTO, jadwal dan retensi backup, serta lulus uji restore PostgreSQL dan dokumen.
- [ ] Tetapkan masa retensi/penghapusan data klinis dan KTP sesuai kebijakan instansi serta ketentuan yang berlaku.
- [ ] Tetapkan event audit klinis, pemilik audit, dan retensi log.
- [ ] Provision alert, dashboard, on-call, dan prosedur insiden.
- [ ] Sahkan prosedur retry/replay dan rekonsiliasi worker SATUSEHAT setelah implementasinya tersedia.
