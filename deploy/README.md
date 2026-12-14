# Deployment

Frontend Next.js dideploy ke Vercel dengan Root Directory `frontend/`. Backend Go, PostgreSQL, object storage, dan worker integrasi dideploy sebagai layanan terpisah.

Proyek Vercel memakai Root Directory `frontend/` dan sudah terhubung ke GitHub. Push ke branch membuat deployment otomatis; push ke `main` mengarah ke Production, sedangkan branch lain menjadi Preview. Deployment CLI manual dapat dijalankan dari root monorepo dengan `vercel deploy --yes`.

Untuk konfigurasi lokal PostgreSQL, gunakan `docker compose up -d postgres` setelah Docker tersedia. Jangan simpan kredensial produksi di file compose atau repositori; gunakan environment variables atau secret manager lingkungan terkait.
