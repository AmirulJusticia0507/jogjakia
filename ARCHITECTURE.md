
# System Architecture — JogjaKIA

## 1. Arsitektur Tingkat Tinggi

Sistem menerapkan **Modular Monolith** di sisi Backend Golang untuk menjaga konsistensi transaksi ACID antar-episode (misal: satu transaksi persalinan menutup ANC, membuat entitas bayi tanpa NIK sementara, membuka PNC, dan membuka Neonatal secara atomik)[cite: 2, 4].

```text
[Next.js Web Portal]
       │ (HTTPS / REST JSON + Bearer JWT)
       ▼
[Golang API Gateway & Middleware]
  ├── AuthN: SSO DIY (OIDC) & Google OAuth2
  ├── Guard: Citizen Verification Status Gate
  └── AuthZ: Hierarchical Scope RBAC (DIY -> Kab/Kota -> Faskes -> Nakes)
       │
       ├──► [Identity & Verification Module] ──► DTSEN API & Object Storage (KTP)
       ├──► [Master Subject & Temporary Baby Module] ──► People-Service[cite: 1, 4]
       ├──► [Clinical Episode State Machine] ──► ANC (K1-K8), PNC, Neonatal, Catin[cite: 1, 5]
       └──► [SATUSEHAT FHIR Mapper Worker] ──► Async Queue (Outbox Pattern)[cite: 5]
       │
       ▼
[PostgreSQL 17 Primary DB]
2. Alur Otentikasi & Verifikasi Citizen
Jalur ASN DIY:

User login via SSO DIY 
→
→ Sistem membaca klaim NIP/NIK 
→
→ user_type = ASN_DIY, verification_status = VERIFIED_ASN. User langsung muncul di daftar kandidat role assignment.

Jalur Non-ASN (Google Login):

User login via Google 
→
→ verification_status = UNVERIFIED.

User mengisi NIK & Nama Lengkap 
→
→ Backend menembak API DTSEN.

Branch A (FOUND di DTSEN): Auto-fill metadata DTSEN (read-only), user hanya mengunggah foto KTP + Nomor HP aktif.

Branch B (NOT FOUND di DTSEN): User mengisi form biodata manual (NIK, Nama, Tempat/Tgl Lahir, Alamat KTP, Alamat Domisili) + unggah foto KTP + Nomor HP aktif.

Approval Verifikator: Verifikator memeriksa kesesuaian KTP vs form/DTSEN, lalu menetapkan satu dari 4 status:

verified_registered_resident (Penduduk DIY & tercatat di DTSEN)

verified_unregistered_resident (Penduduk DIY & tidak tercatat di DTSEN)

verified_registered_non_resident (Luar DIY & tercatat di DTSEN)

verified_unregistered_non_resident (Luar DIY & tidak tercatat di DTSEN)

Rule: API POST /roles/assign menolak mutasi jika target user bukan ASN_DIY dan statusnya tidak diawali verified_*.

3. State Machine Episode of Care
Subject Resolution: Data induk ibu merujuk ke people_service_id (tidak duplikasi demografi)[cite: 1]. Bayi lahir hidup tanpa NIK dibuatkan temp_infant_subject (terikat mother_subject_id, birth_datetime, birth_order untuk kembar) hingga NIK terbit dan dimigrasi ke people-service.

ANC (Kehamilan):

Validasi anti-duplikasi: Menolak pembukaan episode ANC baru jika ibu masih memiliki episode ANC ACTIVE atau selisih HPHT < 30 hari.

Target standar terbaru: 8 kunjungan (K1–K8) (tetap menjaga kompatibilitas agregasi laporan lama K4 & K6).

Penomoran kunjungan (K1..K8, KF1..KF4, KN1..KN3) dikalkulasi otomatis oleh backend berdasarkan usia kehamilan/umur hari dari HPHT/tanggal lahir, bukan input manual nakes.

Trigger Persalinan (Delivery Event):

Dalam 1 transaksi database (db.BeginTx):

Tutup EpisodeOfCare(ANC) dengan status FINISHED (outcome = LIVE_BIRTH | STILLBIRTH).

Buka EpisodeOfCare(PNC) untuk ibu (jadwal auto-close H+42).

Jika lahir hidup, buat record bayi dan buka EpisodeOfCare(NEONATAL) untuk masing-masing bayi (jadwal auto-close H+28).

Cron / Scheduler Harian:

Menutup otomatis episode PNC yang melewati hari ke-42 dan NEONATAL yang melewati hari ke-28[cite: 2]. Kunjungan bayi setelah hari ke-28 dicatat sebagai Encounter reguler tanpa episode_of_care_id.
```
