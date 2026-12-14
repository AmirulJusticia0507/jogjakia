# Deployment

Frontend Next.js dideploy ke Vercel dengan Root Directory `frontend/`. Backend Go, PostgreSQL, object storage, dan worker integrasi dideploy sebagai layanan terpisah.

Proyek Vercel memakai Root Directory `frontend/`. Dari root monorepo yang sudah tertaut ke proyek, jalankan `vercel deploy --yes` untuk Preview. Untuk Git integration, hubungkan repositori pada pengaturan proyek dan gunakan Root Directory `frontend/`.

Untuk konfigurasi lokal PostgreSQL, gunakan `docker compose up -d postgres` setelah Docker tersedia. Jangan simpan kredensial produksi di file compose atau repositori; gunakan environment variables atau secret manager lingkungan terkait.
