# Arsitektur Sistem JogjaKIA

## 1. Gambaran umum

Backend dirancang sebagai **modular monolith** agar perubahan yang terkait dalam satu alur klinis dapat dijalankan dalam transaksi database yang konsisten. Contohnya, pencatatan persalinan perlu menutup episode ANC, membuat subjek bayi bila lahir hidup, dan membuka episode PNC serta Neonatal.

```text
[Next.js Web Portal]
       │ HTTPS / REST JSON + Bearer JWT
       ▼
[Go API: middleware dan modul domain]
       ├── Autentikasi: SSO DIY (OIDC) dan Google OAuth2
       ├── Verifikasi: pemeriksaan status verifikasi pengguna
       ├── Otorisasi: RBAC dengan cakupan DIY → Kab/Kota → Faskes → Nakes
       ├── Identitas dan verifikasi ── DTSEN API, penyimpanan dokumen
       ├── Subjek pasien ──────────── People-Service
       ├── Episode klinis ─────────── Catin, ANC, PNC, Neonatal
       └── Pemetaan FHIR ──────────── antrean asinkron / outbox
       │
       ▼
[PostgreSQL 17]
```

Worker outbox mengirimkan resource ke SATUSEHAT secara asinkron. Status pengiriman dan percobaan ulang disimpan agar kegagalan integrasi tidak membatalkan pencatatan klinis lokal.

Frontend Next.js direncanakan berjalan sebagai PWA dan di-host di Vercel. Backend Go, PostgreSQL, penyimpanan dokumen, dan worker integrasi merupakan layanan terpisah.

## 2. Autentikasi dan verifikasi

### ASN Pemerintah DIY

1. Pengguna masuk melalui SSO DIY berbasis OIDC.
2. Sistem memetakan klaim identitas yang diperlukan, seperti NIP atau NIK.
3. Akun ditandai sebagai `ASN_DIY` dengan status verifikasi ASN.
4. Kelayakan penetapan peran diperiksa oleh backend sesuai aturan pada [AGENTS.md](AGENTS.md).

### Pengguna non-ASN

1. Pengguna masuk melalui Google OAuth2 dan akun berstatus `UNVERIFIED`.
2. Pengguna mengirim NIK dan nama untuk pemeriksaan DTSEN.
3. Jika ditemukan, metadata DTSEN ditampilkan sebagai data referensi. Jika tidak ditemukan, pengguna mengisi biodata secara manual.
4. Pengguna melengkapi nomor telepon dan mengunggah dokumen KTP.
5. Verifikator memeriksa pengajuan dan menetapkan status yang sesuai.

Status hasil verifikasi yang dirancang:

- `verified_registered_resident`: penduduk DIY dan ditemukan di DTSEN.
- `verified_unregistered_resident`: penduduk DIY dan tidak ditemukan di DTSEN.
- `verified_registered_non_resident`: bukan penduduk DIY dan ditemukan di DTSEN.
- `verified_unregistered_non_resident`: bukan penduduk DIY dan tidak ditemukan di DTSEN.

Endpoint penetapan peran harus memeriksa tipe pengguna atau status verifikasinya di server. Rincian invariant tercantum dalam [AGENTS.md](AGENTS.md).

## 3. Subjek dan episode layanan

### Resolusi subjek

Data induk pasien merujuk pada identitas di People-Service bila tersedia. Untuk bayi baru lahir yang belum memiliki NIK, rancangan menyediakan subjek sementara yang terhubung ke subjek ibu, waktu lahir, dan urutan kelahiran. Proses pemadanan ke identitas permanen perlu mempertahankan riwayat klinis.

### Episode ANC

- Backend menolak episode ANC baru bila masih ada episode ANC aktif untuk ibu yang sama.
- Pemeriksaan jarak HPHT digunakan untuk mendeteksi kemungkinan duplikasi sesuai aturan domain yang disepakati.
- Kode kunjungan K1–K8 dihitung backend berdasarkan HPHT dan tanggal kunjungan; kode tidak diterima sebagai input bebas dari frontend.
- Pelaporan tetap dapat menyediakan agregasi kompatibilitas K4 dan K6 bila dibutuhkan oleh sistem lama.

### Peristiwa persalinan

Semua perubahan berikut dirancang berjalan dalam satu transaksi database:

1. Menutup episode ANC dengan hasil persalinan yang tercatat.
2. Membuka episode PNC untuk ibu.
3. Bila bayi lahir hidup, membuat subjek bayi dan membuka episode Neonatal untuk setiap bayi.

Transaksi harus dibatalkan seluruhnya jika salah satu perubahan gagal. Implementasi Go dapat menggunakan `pgx.Tx`.

### Penutupan otomatis

Scheduler meninjau episode yang melewati batas masa layanan dan menutup episode PNC setelah hari ke-42 serta episode Neonatal setelah hari ke-28. Kunjungan setelah episode Neonatal berakhir dicatat sebagai kunjungan reguler, sesuai kebijakan klinis yang berlaku.

## 4. Batas modul yang direncanakan

- **Identity & Verification:** autentikasi, profil, pemeriksaan DTSEN, dan alur verifikasi.
- **Access Control:** penetapan peran dan validasi cakupan wilayah/fasilitas.
- **Subject Registry:** referensi pasien dan subjek sementara bayi.
- **Clinical Episodes:** siklus hidup episode serta penentuan kode kunjungan.
- **Clinical Records:** encounter, pengukuran, imunisasi, dan kejadian KIPI.
- **SATUSEHAT Integration:** pemetaan FHIR, outbox, pengiriman, dan percobaan ulang.

## 5. Catatan implementasi

Struktur ini adalah rancangan, bukan bukti bahwa seluruh integrasi atau aturan telah tersedia. Kontrak API, sumber data, pengelolaan persetujuan, retensi dokumen, dan pemetaan FHIR perlu ditetapkan sebelum modul terkait dibangun.

## 6. PWA dan deployment Vercel

### PWA

- Sediakan Web App Manifest dengan nama aplikasi, ikon, warna tema, dan mode tampilan yang sesuai identitas JogjaKIA.
- Pastikan halaman inti responsif dan mendukung instalasi pada browser/perangkat yang kompatibel.
- Gunakan service worker dan cache hanya untuk aset statis serta shell aplikasi yang aman.
- Jangan menyimpan respons API, rekam medis, token autentikasi, atau data identitas sensitif di cache offline secara default. Dukungan offline untuk pencatatan klinis memerlukan desain sinkronisasi, enkripsi, kontrol akses, dan resolusi konflik yang ditetapkan terlebih dahulu.
- Sajikan aplikasi dan API melalui HTTPS. Tentukan kebijakan pembaruan service worker agar pengguna mendapat versi baru tanpa mengganggu alur klinis.

### Vercel

- Hubungkan aplikasi Next.js ke proyek Vercel dan deploy melalui branch/lingkungan yang ditetapkan.
- Pisahkan konfigurasi Development, Preview, dan Production. Simpan rahasia hanya sebagai environment variables Vercel dan jangan menaruhnya di repositori atau bundle browser.
- Atur domain, URL API backend, CORS, serta callback SSO/OAuth untuk setiap lingkungan.
- Backend Go, PostgreSQL, penyimpanan dokumen identitas, dan worker integrasi SATUSEHAT tetap membutuhkan hosting/layanan tersendiri yang dapat diakses secara aman.
- Sebelum produksi, validasi lokasi pemrosesan dan penyimpanan data, akses log, pengelolaan rahasia, backup, serta kebutuhan kepatuhan organisasi.
