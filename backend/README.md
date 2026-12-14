# Backend Go

Backend menggunakan Go 1.23 dan PostgreSQL 17. `GET /healthz` memeriksa proses API; `GET /readyz` memeriksa koneksi PostgreSQL melalui `DATABASE_URL`.

## Migrasi lokal

Jalankan PostgreSQL melalui `docker compose up -d postgres`, kemudian dari direktori `backend/` jalankan:

```powershell
$env:DATABASE_URL = "postgres://jogjakia:<password>@localhost:55432/jogjakia?sslmode=disable"
go run ./cmd/migrate
```

Runner menerapkan berkas SQL berurutan secara atomik dan mencatatnya di `schema_migrations`. Migrasi awal membuat registri wilayah DIY, fasilitas, pengguna, pengajuan verifikasi, dan penetapan peran. Data fasilitas belum di-seed karena memerlukan sumber resmi yang tervalidasi.

Untuk menjalankan API, gunakan `go run ./cmd/api`. Tanpa `DATABASE_URL`, liveness tetap tersedia sedangkan readiness mengembalikan `503`.

Autentikasi ASN tetap menggunakan SSO Pemprov DIY. Pengguna non-ASN harus menggunakan realm Keycloak JogjaKIA yang terpisah; integrasi identity/exchange menunggu provisioning realm dan backend validasi token.

Penetapan peran tersedia sebagai layanan internal di `internal/iam`. Pemanggil wajib memasok ID aktor dari sesi server yang tervalidasi; fungsi menolak pemanggilan tanpa cakupan berjenjang dan memeriksa eligibility ASN/hasil verifikasi di database dalam transaksi. Endpoint HTTP belum diekspos sebelum middleware sesi tepercaya tersedia.
