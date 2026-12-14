# Deployment

Frontend Next.js dideploy ke Vercel dari root monorepo. Backend Go, PostgreSQL, object storage, dan worker integrasi dideploy sebagai layanan terpisah.

Untuk konfigurasi lokal PostgreSQL, gunakan `docker compose up -d postgres` setelah Docker tersedia. Jangan simpan kredensial produksi di file compose atau repositori; gunakan environment variables atau secret manager lingkungan terkait.
