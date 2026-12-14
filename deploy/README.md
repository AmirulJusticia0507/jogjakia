# Deployment

Frontend Next.js dideploy ke Vercel dengan Root Directory `frontend/`. Backend Go, PostgreSQL, object storage, dan worker integrasi dideploy sebagai layanan terpisah.

- [Konfigurasi lingkungan](environments.md) — matriks variabel, domain, callback, CORS, dan cookie per lingkungan.
- [Backend Railway](railway.md) — image Docker backend Go, konfigurasi service, environment, migrasi, dan batas kesiapan dokumen/SATUSEHAT.
- [Runbook operasional](operations.md) — health checks, audit, backup/pemulihan, monitoring, dan kegagalan integrasi.
- [Kontrak identitas dan verifikasi](identity-contract.md) — SSO ASN, draf kontrak non-ASN, NIK/DTSEN, dan dokumen KTP.
- [Template realm Keycloak non-ASN](keycloak/README.md) — template draf yang belum diprovisikan.

Proyek Vercel memakai Root Directory `frontend/`. Dari root monorepo yang sudah tertaut ke proyek, jalankan `vercel deploy --yes` untuk Preview. Repository GitHub sudah terhubung ke proyek Vercel; push ke `main` memicu deployment Production dan push ke branch lain memicu Preview.

Untuk konfigurasi lokal PostgreSQL, gunakan `docker compose up -d postgres` setelah Docker tersedia. Pilih `POSTGRES_PORT` loopback di luar rentang port yang dikecualikan Windows/Hyper-V; contoh konfigurasi memakai `65432`. Jangan simpan kredensial produksi di file compose atau repositori; gunakan environment variables atau secret manager lingkungan terkait.
