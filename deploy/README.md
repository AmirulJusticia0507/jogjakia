# Deployment

Frontend Next.js dideploy ke Vercel dengan Root Directory `frontend/`. Backend Go, PostgreSQL, object storage, dan worker integrasi dideploy sebagai layanan terpisah.

- [Konfigurasi lingkungan](environments.md) — matriks variabel, domain, callback, CORS, dan cookie per lingkungan.
- [Kontrak identitas dan verifikasi](identity-contract.md) — SSO ASN, draf kontrak non-ASN, NIK/DTSEN, dan dokumen KTP.
- [Validasi PWA](pwa-validation.md) — hasil uji manifest, service worker, offline, dan layout responsif.
- [Strategi operasional](operations.md) — kontrol akses, audit, backup, pemantauan, pemulihan integrasi, dan retensi.
- [Template realm Keycloak non-ASN](keycloak/README.md) — template draf yang belum diprovisikan.
- `verify-environment.mjs` — pemeriksaan otomatis kesiapan environment (login, callback, BFF), dijalankan dengan `npm run verify:env -- <origin>`.
- `pwa-check.mjs` — skrip validasi PWA yang dijalankan melalui runner browser; lihat [pwa-validation.md](pwa-validation.md).

Status 14 Desember 2026: frontend sudah terhubung ke Vercel, tetapi environment belum lengkap (realm, client ID, dan callback sudah disimpan; `BACKEND_URL` dan issuer non-ASN belum ada), belum ada domain kustom, dan backend Go belum dideploy ke lingkungan target. Blocker beserta input yang diperlukan dicatat di [environments.md](environments.md) bagian 8.

Proyek Vercel memakai Root Directory `frontend/`. Dari root monorepo yang sudah tertaut ke proyek, jalankan `vercel deploy --yes` untuk Preview. Repository GitHub sudah terhubung ke proyek Vercel; push ke `main` memicu deployment Production dan push ke branch lain memicu Preview.

## Backend container

`backend/Dockerfile` membangun `api`, `migrate`, dan `bootstrap-admin` ke image Alpine yang berjalan sebagai pengguna non-root. Ini adalah aset deployment yang **belum** didorong ke registry atau diterapkan ke lingkungan target.

```powershell
docker build -t jogjakia-backend backend
docker run --rm -p 127.0.0.1:18081:8080 jogjakia-backend
curl.exe http://127.0.0.1:18081/healthz
```

Tanpa `DATABASE_URL`, `/healthz` mengembalikan `200` dan `/readyz` mengembalikan `503`. Pada runtime, sediakan `DATABASE_URL`, `SSO_REALM_URL`/`SSO_CLIENT_ID`, `NON_ASN_SSO_*`, dan volume persisten untuk `KTP_STORAGE_DIR` (`/var/lib/jogjakia/ktp`). Jalankan `/app/migrate` sebelum `/app/api`. Compose belum mendefinisikan layanan backend karena host, database, dan object storage target belum dipilih.

Untuk konfigurasi lokal PostgreSQL, gunakan `docker compose up -d postgres` setelah Docker tersedia. Pilih `POSTGRES_PORT` loopback di luar rentang port yang dikecualikan Windows/Hyper-V; contoh konfigurasi memakai `65432`. Jangan simpan kredensial produksi di file compose atau repositori; gunakan environment variables atau secret manager lingkungan terkait.
