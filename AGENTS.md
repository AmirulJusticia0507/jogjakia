# Aturan Rekayasa untuk Asisten AI

Aturan ini berlaku untuk perubahan kode dan dokumentasi di repositori JogjaKIA. Jika rancangan domain belum menetapkan detail implementasi, tandai sebagai keputusan terbuka dan jangan mengubahnya menjadi asumsi klinis.

## Tumpukan teknologi dan konvensi

### Backend

- Gunakan Go 1.23 atau versi lebih baru.
- Teruskan `context.Context` melalui seluruh lapisan: handler → service → repository.
- Gunakan `sqlc` atau query SQL berparameter. Jangan menyusun SQL dengan konkatenasi string.
- Gunakan transaksi database untuk perubahan yang harus atomik.

### Frontend

- Gunakan Next.js App Router.
- Gunakan Server Components untuk pengambilan data awal.
- Batasi Client Components (`'use client'`) pada interaksi pengguna dan state yang memang memerlukannya.
- Gunakan Tailwind CSS dan Shadcn UI.
- Frontend tidak boleh menjadi sumber kebenaran untuk aturan akses, eligibility, atau perhitungan kode episode klinis.

### Database dan waktu

- Gunakan PostgreSQL 17.
- Simpan seluruh timestamp sebagai `TIMESTAMPTZ` dalam UTC.
- Konversikan waktu ke `Asia/Jakarta` pada lapisan presentasi.

## Invariant domain

### 1. Hierarki RBAC

- `kia.diy` hanya dapat menetapkan `kia.kabkota`.
- `kia.kabkota` hanya dapat menetapkan `kia.faskes` di dalam `kabkota_id` yang menjadi cakupannya.
- `kia.faskes` hanya dapat menetapkan `kia.nakes` di dalam `faskes_id` yang menjadi cakupannya.
- Backend wajib memeriksa peran pemberi tugas dan cakupan wilayah/fasilitas sebelum menyimpan penetapan.

### 2. Eligibility penetapan peran

Fungsi `AssignRole()` wajib menolak target kecuali salah satu kondisi berikut terpenuhi:

- `targetUser.UserType == "ASN_DIY"`, atau
- `strings.HasPrefix(targetUser.VerificationStatus, "verified_")` bernilai benar.

Pemeriksaan dilakukan di backend pada setiap operasi penetapan peran.

### 3. Integritas episode klinis

- Kode kunjungan `K1`–`K8`, `KF1`–`KF4`, dan `KN1`–`KN3` tidak boleh diterima sebagai input bebas dari frontend. Backend menghitung kode secara deterministik dari `visit_date` terhadap HPHT atau tanggal lahir.
- Setiap catatan KIPI wajib memiliki foreign key `immunization_id` yang merujuk ke imunisasi valid.
- Penutupan episode ANC akibat persalinan dan pembukaan episode PNC serta Neonatal wajib berlangsung dalam satu `pgx.Tx` atau transaksi SQL yang setara.

## Panduan perubahan dokumentasi

- Tulis dokumentasi proyek dalam bahasa Indonesia yang ringkas dan gunakan istilah domain secara konsisten.
- Bedakan kebutuhan yang telah ditetapkan dari rancangan atau hal yang masih perlu divalidasi.
- Jangan gunakan placeholder sitasi seperti `[cite: ...]` tanpa daftar sumber yang dapat ditelusuri.
- Pastikan tautan relatif mengarah ke berkas yang tersedia di repositori.
