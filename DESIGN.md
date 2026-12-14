# Desain Data dan Domain JogjaKIA

Dokumen ini berisi rancangan awal entitas PostgreSQL dan alur antarmuka. Tipe kolom, constraint, indeks, dan kebijakan retensi perlu ditetapkan dalam migrasi sebelum implementasi.

## 1. Entitas utama

### 1.1 Pengguna dan penetapan peran

- **`users`**: `id (UUID)`, `email`, `user_type`, `sso_nip`, `google_sub`, `nik`, `full_name`, `phone_number`, `dtsen_found`, `dtsen_payload (JSONB)`, `ktp_file_url`, `verification_status`, `verified_by`, `verified_at`, `created_at`.
- **`user_role_assignments`**: `id (UUID)`, `user_id`, `role_code`, `scope_type`, `scope_id`, `assigned_by`, `is_active`, `created_at`.
- Nilai `role_code` yang dirancang: `kia.diy`, `kia.kabkota`, `kia.faskes`, dan `kia.nakes`.
- Penugasan harus memvalidasi tingkatan pemberi peran dan cakupan wilayah induk. Lihat [aturan RBAC](AGENTS.md#domain-invariants-wajib-dipatuhi-kode).

### 1.2 Subjek dan episode layanan

- **`subjects`**: `id (UUID)`, `people_service_ref_id`, `nik` (nullable untuk bayi sementara), `is_temporary_infant`, `mother_subject_id`, `birth_order`, `full_name`, `birth_date`, `sex`.
- **`episodes_of_care`**: `id (UUID)`, `subject_id`, `parent_episode_id`, `episode_type`, `status`, `closure_reason`, `start_date`, `expected_end_date`, `actual_end_date`, `clinical_baseline (JSONB)`.
- `episode_type` yang dirancang: `CATIN`, `ANC`, `PNC`, `NEONATAL`.
- `clinical_baseline` dapat menyimpan data awal yang relevan, misalnya HPHT, HPL, GPA, berat dan tinggi badan, IMT, serta status Td. Definisi dan validasi setiap field perlu disepakati oleh pemilik klinis.

### 1.3 Kunjungan dan kejadian klinis

- **`encounters`**: `id (UUID)`, `subject_id`, `episode_id` (nullable), `faskes_id`, `nakes_user_id`, `visit_date`, `encounter_category`, `auto_visit_code`, `vital_signs (JSONB)`, `clinical_notes`.
- `encounter_category` yang dirancang: `REGULAR` atau `EPISODE_BOUND`.
- `auto_visit_code` dihasilkan backend, misalnya K1–K8, KF1–KF4, KN1–KN3, atau kode peristiwa persalinan.
- **`immunizations`**: `id (UUID)`, `subject_id`, `encounter_id`, `vaccine_kfa_code`, `dose_number`, `batch_number`, `administered_date`, `faskes_id`.
- **`kipi_events`**: `id (UUID)`, `immunization_id` (foreign key wajib), `encounter_id`, `symptoms (JSONB)`, `severity`, `onset_date`.
- **`satusehat_outbox`**: `id (UUID)`, `resource_type`, `local_entity_id`, `fhir_payload (JSONB)`, `sync_status`, `retry_count`.

Semua timestamp disimpan sebagai `TIMESTAMPTZ` dalam UTC dan ditampilkan dalam zona waktu `Asia/Jakarta`, sesuai [konvensi proyek](AGENTS.md#tech-stack--conventions).

## 2. Aturan integritas yang penting

- Kode K1–K8, KF1–KF4, dan KN1–KN3 dihitung backend dari tanggal kunjungan dan HPHT atau tanggal lahir. Frontend tidak mengirim nilai kode sebagai input bebas.
- Setiap catatan KIPI harus merujuk ke imunisasi yang valid melalui `immunization_id`.
- Penutupan ANC karena persalinan dan pembukaan episode PNC serta Neonatal harus berada dalam satu transaksi database.
- Cakupan penetapan peran harus mengikuti hierarki DIY → Kab/Kota → Faskes → Nakes.

## 3. Rancangan antarmuka

### Arah visual

- Bangun identitas produk yang terasa berasal dari Daerah Istimewa Yogyakarta melalui palet terinspirasi warna dan lanskap/budaya DIY, dengan aksen lokal yang halus dan kontemporer.
- Gunakan pola antarmuka layanan kesehatan modern: bersih, tenang, profesional, aksesibel, dan mudah dibaca dalam penggunaan sehari-hari di fasilitas kesehatan.
- Rancang antarmuka sebagai PWA yang responsif, dapat dipasang pada perangkat yang kompatibel, dan nyaman digunakan pada layar ponsel maupun desktop.
- Perlakukan PWA sebagai pengalaman akses aplikasi; jangan menganggap data klinis tersedia offline. Cache offline untuk data kesehatan hanya boleh dirancang setelah keamanan sinkronisasi dan penyimpanan disetujui.
- Buat sistem desain bersama untuk portal warga, workspace tenaga kesehatan, dan dashboard pengelola; gunakan tipografi, jarak, komponen, warna status, dan ikon secara konsisten.
- Prioritaskan hierarki informasi klinis, identitas pasien, status episode, timeline, dan tindakan utama. Jangan mengandalkan warna saja untuk menyampaikan status.
- Gunakan ilustrasi dan motif lokal secara hemat agar tidak mengganggu pembacaan data atau meningkatkan beban visual.
- Jangan menggunakan lambang resmi pemerintah, logo, atau aset berlisensi tanpa pedoman dan izin penggunaan yang sesuai. Validasi palet serta aset merek terhadap pedoman resmi DIY sebelum rilis.
- Arah visual tidak menentukan atau mengubah aturan klinis, terminologi, maupun tingkat urgensi medis.

### Onboarding dan verifikasi

- Untuk status `UNVERIFIED`, tampilkan alur pemeriksaan NIK/DTSEN, konfirmasi atau pengisian biodata, serta unggah dokumen dan nomor telepon.
- Untuk status `PENDING_VERIFICATION`, tampilkan bahwa pengajuan sedang menunggu pemeriksaan.
- Tampilkan metadata DTSEN sebagai data referensi sesuai kebijakan akses dan koreksi yang ditetapkan.

### Workspace tenaga kesehatan

- Tampilkan timeline pasien yang menghubungkan Catin, ANC, persalinan, PNC, dan Neonatal.
- Sajikan daftar kunjungan yang sudah dilakukan dan kunjungan yang direncanakan.
- Tandai layanan penting—misalnya pemeriksaan USG, SHK, atau Hb0—sebagai pengingat. Peringatan tidak boleh menghalangi pencatatan kondisi darurat.

## 4. Keputusan yang masih perlu ditetapkan

- Constraint unik dan strategi pencegahan episode ANC ganda.
- Sumber kebenaran demografi dan proses rekonsiliasi People-Service.
- Skema persetujuan akses, penyimpanan KTP, audit, dan masa retensi.
- Kamus kode klinis dan kontrak pemetaan FHIR/SATUSEHAT.
- Definisi tanggal, batas interval, dan pengecualian untuk kalkulasi kunjungan.
