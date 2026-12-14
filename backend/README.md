# Backend Go

Backend menggunakan Go 1.23 dan PostgreSQL 17. `GET /healthz` memeriksa proses API; `GET /readyz` memeriksa koneksi PostgreSQL dan OIDC discovery.

## API registry klinis awal

Endpoint berikut memerlukan sesi login dan assignment aktif `kia.nakes` pada `facility_id` yang dikirim. Kode kunjungan K/KF/KN tidak diterima dari request.

- `POST /clinical/episodes` membuat episode `CATIN` atau `ANC`; untuk ANC, `start_date` adalah HPHT dan respons berisi estimasi HPL 280 hari kemudian.
- `POST /clinical/episodes/{episodeID}/encounters` mencatat kunjungan episode. Backend menentukan K1–K6 dari trimester dan urutan kunjungan; K7/K8 hanya untuk kunjungan trimester 3 tambahan dengan `reason_text`. Untuk episode PNC/Neonatal, KF/KN ditentukan dari waktu lahir dan waktu kunjungan. Request tidak menerima field kode kunjungan.
- `POST /clinical/episodes/{episodeID}/catin-screening` menyimpan status tetanus Catin T0–T5 yang dinilai tenaga kesehatan.
- `POST /clinical/episodes/{episodeID}/immunizations/td` mencatat pemberian Td aktual menggunakan salah satu KFA Td aktif pada master data. Endpoint memerlukan riwayat skrining tetanus, menerima nomor dosis yang dicatat tenaga kesehatan, serta menyimpan batch, tanggal kedaluwarsa, dan waktu pemberian. Ia tidak menghitung nomor dosis dari status T atau memberikan rekomendasi/jadwal dosis.
- `POST /clinical/episodes/{episodeID}/immunizations` mencatat imunisasi KFA completed pada episode aktif selain Catin. Produk harus aktif dan `dipakai=true`; dosis, batch, kedaluwarsa, alasan program, dan waktu pemberian disimpan.
- `POST /clinical/immunizations/{immunizationID}/kipi` mencatat narasi KIPI untuk imunisasi valid. `immunization_id` dan cakupan fasilitas diverifikasi; Encounter opsional harus berasal dari pasien/fasilitas yang sama.
- `GET /clinical/dashboard/summary?from=YYYY-MM-DD&to=YYYY-MM-DD` memberi ringkasan agregat dengan scope `kia.diy`, `kia.kabkota`, atau `kia.faskes`: episode menurut jenis/status, Encounter, imunisasi, dan KIPI. Tanpa tanggal, rentang 30 hari terakhir dipakai; maksimal 367 hari.

Contoh pencatatan imunisasi dan KIPI:

```http
POST /clinical/episodes/{episodeID}/immunizations
Content-Type: application/json

{
  "facility_id": "<uuid-faskes>",
  "vaccine_code": "<kode-kfa-aktif-dan-dipakai>",
  "dose_number": 1,
  "occurred_at": "2026-12-14T09:00:00+07:00",
  "lot_number": "<nomor-batch>",
  "expiration_date": "2027-12-31",
  "reason_code": "<kode-alasan-program-bila-ditetapkan>"
}

POST /clinical/immunizations/{immunizationID}/kipi
Content-Type: application/json

{
  "facility_id": "<uuid-faskes>",
  "occurred_at": "2026-12-14T10:00:00+07:00",
  "description": "Uraian kejadian yang dilaporkan"
}
```
- `POST /clinical/episodes/{episodeID}/outcomes` secara atomik mencatat persalinan/abortus/kematian maternal dan menutup ANC. Persalinan membuka PNC bila ibu hidup dan membuat subjek serta episode Neonatal bagi bayi lahir hidup. Lahir mati disimpan pada detail kejadian tanpa episode Neonatal.
- `POST /clinical/episodes/{episodeID}/deaths` mencatat kematian pada episode PNC/Neonatal dan menutup episode tersebut dalam transaksi.

Scheduler backend memeriksa PNC/Neonatal saat startup dan tiap jam. PNC ditutup pada hari kalender Asia/Jakarta setelah hari ke-42; Neonatal setelah hari ke-28. Ia memproses batch dengan `SKIP LOCKED`, sehingga beberapa instance API tidak mengunci episode yang sama.

Payload hasil kehamilan memakai `type_code=persalinan|abortus|kematian`. Untuk persalinan, tiap entri `births` harus berisi `birth_order` unik dan `outcome=live_birth|stillbirth`; data `infant` diwajibkan hanya untuk lahir hidup. `mother_alive` wajib diisi dan menentukan apakah episode PNC dibuka. Kematian bayi setelah lahir dicatat pada episode Neonatal aktif melalui endpoint `/deaths`.

Kalkulasi KF/KN sekarang dipakai saat pencatatan Encounter: KF1 minimal 6 dan maksimal 48 jam; KF2–KF4 dan KN2–KN3 memakai umur hari pada zona `Asia/Jakarta`; KN1 6–48 jam. Kunjungan berulang pada periode yang sama tidak mendapat kode kedua. Batas tersebut bersumber dari pedoman Kemenkes yang ditautkan di `SKILLS.md`; perubahan kebijakan harus diperbarui di backend. Kamus skrining Catin lengkap, validasi jadwal K1–K6 oleh pemilik klinis, dan rekonsiliasi NIK bayi masih terbuka.

Riwayat Catin dicatat melalui endpoint skrining dan Td di atas. Migrasi `0006_catin_tetanus.sql` menambahkan riwayat status tetanus, menghubungkan imunisasi ke episode, dan memasukkan tiga kode KFA Td dari katalog SATUSEHAT. Master data vaksin lainnya masih menunggu referensi resmi tervalidasi.

## Healthcare reference API

Base URL adalah server Go (default lokal `http://localhost:8080`). API menerima query Bruno `filter[field]` dan `page[number]` / `page[size]`; hasil koleksi berisi `data` dan metadata pagination. GET referensi bersifat publik. Mutasi memerlukan sesi JogjaKIA dan scope peran administratif yang sesuai.

| Method | Route | Akses mutasi |
| --- | --- | --- |
| GET, POST | `/dusun` | `kia.diy` atau `kia.kabkota` wilayah terkait |
| PUT | `/dusun/{kode}` | `kia.diy` atau `kia.kabkota` wilayah terkait |
| GET, POST | `/faskes` | `kia.diy` atau `kia.kabkota` wilayah terkait |
| GET, PUT | `/faskes/{id}` | `kia.diy` atau `kia.kabkota` untuk wilayah lama dan baru |
| GET, POST | `/posyandu` | `kia.diy`, `kia.kabkota` wilayah terkait, atau `kia.faskes` pengelola |
| PUT, DELETE | `/posyandu/{id}` | Pengelola faskes saat ini dan tujuan |
| GET | `/profesi` | Tidak diperlukan |
| GET, PUT | `/vaksin`, `/vaksin/{kfaCode}` | `kia.diy` |
| GET, PUT, DELETE | `/wilayah-kerja`, `/wilayah-kerja/{desaKode}` | `kia.diy` atau `kia.kabkota` terkait |
| GET | `/wilayah` | Tidak diperlukan |

`POST /auth/dev-login` tidak tersedia; autentikasi lokal memakai OIDC exchange yang dikonfigurasi. Neon adalah database, bukan penyedia HTTP API. Jalankan migrasi backend sebelum menggunakan endpoint baru. Endpoint yang memerlukan desa/kecamatan hanya berfungsi setelah data wilayah tersebut dimuat ke tabel `wilayah`.

## Impor master wilayah nasional

Tabel `wilayah` mendukung hierarki provinsi → kabupaten/kota → kecamatan → desa/kelurahan. Untuk memuat dataset, ekspor atau konversi rilis referensi resmi yang telah ditinjau ke CSV kanonis dengan kolom tepat `kode,nama,level,parent_kode,kode_bps`. `kode` harus berupa kode administrasi yang dipakai aplikasi; `kode_bps` opsional menyimpan padanan kode BPS. Contoh format ada di `examples/wilayah.template.csv`.

Snapshot yang saat ini dimuat: `data/wilayah-indonesia.csv`, mirror komunitas berdasarkan Kepmendagri 300.2.2-2138/2025 jo. 300.2.2-2430/2025, pembaruan sumber 13 Februari 2026. Atribusi, normalisasi, checksum, dan lisensi ada di `data/README.md`. Snapshot ini berisi 91.599 baris: 38 provinsi, 514 kabupaten/kota, 7.285 kecamatan, dan 83.762 desa/kelurahan. Jumlah yang sama sudah diverifikasi di database lokal dan Neon.

Periksa file terlebih dahulu dalam mode dry-run (jalankan dari direktori `backend`):

```powershell
go run ./cmd/sync-wilayah -file .\data\wilayah-indonesia.csv -source "Kemendagri mirror cahyadsn/wilayah" -release "Kepmendagri 300.2.2-2430/2025; upstream 2026-02-13"
```

Importer memeriksa kode ganda, level, seluruh induk, dan urutan hierarki. Setelah hasil validasi sesuai, jalankan dengan flag `-apply` dan `DATABASE_URL` untuk melakukan upsert dalam satu transaksi. Perintah mencatat checksum SHA-256 dan jumlah baris di `wilayah_sync_runs`; setiap baris menyimpan sumber dan waktu sinkronisasi. Aman dijalankan ulang untuk rilis yang sama. Baris yang tidak ada di snapshot baru tidak dihapus otomatis agar referensi klinis dan relasi lama tidak rusak; tinjau laporan perubahan sebelum menonaktifkan kode lama. Impor dikunci agar dua proses sinkronisasi tidak berjalan bersamaan.

Contoh:

```powershell
$env:DATABASE_URL = "<connection string dari secret manager>"
go run ./cmd/sync-wilayah -file .\data\wilayah-indonesia.csv -source "Kemendagri mirror cahyadsn/wilayah" -release "Kepmendagri 300.2.2-2430/2025; upstream 2026-02-13" -apply
```

Rute `GET /wilayah?filter[level]=desa&filter[induk_kode]=<kode-kecamatan>&page[number]=1&page[size]=10` menyediakan navigasi bertingkat berhalaman. Gunakan filter induk, bukan mengunduh seluruh desa ke browser.

Form verifikasi mengirim `residence_village_code` opsional, yang harus merujuk kode desa/kelurahan aktif di master wilayah. Kode dan nama ditampilkan sebagai konteks kepada pemilik akun dan verifikator; data ini tidak menentukan hasil verifikasi. Tombol lokasi perangkat meminta izin browser dan mengirim koordinat sesaat ke layanan reverse-geocoding OpenStreetMap; koordinat tidak disimpan JogjaKIA. Pengguna bisa memilih semua tingkat wilayah secara manual jika izin ditolak atau saran peta tidak cocok.

Contoh request persalinan:

```json
{
  "facility_id": "<uuid-faskes>",
  "mother_patient_id": "<uuid-ibu>",
  "outcome": {
    "type_code": "persalinan",
    "occurred_at": "2026-12-14T08:30:00+07:00",
    "mother_alive": true,
    "births": [
      {
        "outcome": "live_birth",
        "birth_order": 1,
        "infant": {"name": "Bayi 1", "gender": "unknown"}
      },
      {"outcome": "stillbirth", "birth_order": 2}
    ]
  }
}
```

Contoh ini menunjukkan bentuk payload teknis, bukan panduan pengisian klinis.

## Migrasi lokal

Jalankan PostgreSQL melalui `docker compose up -d postgres`, kemudian dari direktori `backend/` jalankan:

```powershell
$env:DATABASE_URL = "postgres://jogjakia:<password>@localhost:65432/jogjakia?sslmode=disable"
go run ./cmd/migrate
```

Pilih `POSTGRES_PORT` loopback di luar rentang port yang dikecualikan Windows/Hyper-V. Pada mesin pengembangan ini `5432` dan `55432` tidak dapat di-bind, sedangkan `65432` dapat dipakai. Jika port host tetap tidak tersedia, jalankan PostgreSQL pada jaringan Docker terisolasi tanpa memetakan port host, lalu jalankan migrasi dari container pada jaringan yang sama.

Runner menerapkan berkas SQL berurutan secara atomik dan mencatatnya di `schema_migrations`. Migrasi awal membuat registri wilayah DIY, fasilitas, pengguna, sesi, pengajuan verifikasi, dan penetapan peran. Migrasi klinis menambah struktur resource KIA serta master data wilayah, posyandu, dusun, dan referensi vaksin. Migrasi `0007_profesi_referensi.sql` mengisi 14 profesi dari katalog healthcare-be. Data fasilitas, posyandu, dusun, desa/kelurahan, dan KFA vaksin lainnya belum tersedia pada database sumber yang ditelaah.

Jangan mengubah berkas migrasi yang sudah pernah diterapkan pada suatu lingkungan; runner hanya mencatat nama berkas. Tambahkan migrasi baru bernomor urut untuk perubahan skema berikutnya. Untuk database lokal yang tidak lagi konsisten, hentikan container, hapus volume, lalu jalankan ulang migrasi:

```powershell
docker compose down -v
docker compose up -d postgres
go run ./cmd/migrate
```

Verifikasi setelah migrasi:

```powershell
docker compose ps
docker compose exec -T postgres pg_isready -U jogjakia -d jogjakia
```

Untuk menjalankan API, gunakan `go run ./cmd/api`. Tanpa `DATABASE_URL`, liveness tetap tersedia sedangkan readiness mengembalikan `503`. Dengan database dan OIDC discovery tersedia, `GET /readyz` mengembalikan `200`.

`POST /auth/exchange` memvalidasi token ASN dan `POST /auth/exchange/non-asn` memvalidasi token issuer Keycloak yang dikonfigurasi secara terpisah. Keduanya memeriksa signature, issuer, expiry, audience/authorized party melalui OIDC discovery/JWKS serta kecocokan subject UserInfo. Akun non-ASN dibuat dengan status `unverified`. Sesi opaque `HttpOnly` disimpan sebagai hash. `/me`, `/auth/logout`, dan `/roles` memakai sesi tersebut.

## Alur verifikasi non-ASN

Migrasi `0005_verification_workflow.sql` menambahkan kendala pengajuan, status hasil, keunikan NIK/pengajuan `pending`, dan tabel audit akses dokumen. Layanan tersedia di `internal/verification`:

- `POST /verification/submissions` — pengguna non-ASN mengirim NIK, nama, telepon, dan dokumen KTP sebagai multipart (`ktp`). Hanya akun `NON_ASN` yang belum `pending`/terverifikasi yang diterima.
- `GET /verification/submissions/me` — pengajuan terbaru milik pengguna.
- `GET /verification/submissions?status=pending|approved|rejected` — antrean verifikator.
- `GET /verification/submissions/{id}/ktp` — unduh dokumen; pemilik atau verifikator berwenang, setiap akses dicatat di `verification_document_access`.
- `POST /verification/submissions/{id}/review` — keputusan `approved`/`rejected`. Saat menyetujui, verifikator mengirim `dtsen_registered` dan `diy_resident`; backend menurunkan salah satu dari empat `verified_*` dan tidak menerima kode status dari klien.

Dokumen disimpan oleh `KTP_STORAGE_DIR` (default `var/ktp`) melalui penyimpanan lokal privat dengan kunci buatan server, batas 8 MB, dan tipe JPEG/PNG/PDF. Direktori ini tidak boleh berada di repositori. Penyimpanan objek, pemindaian malware, dan retensi produksi masih keputusan terbuka.

Verifikator sementara dibatasi pada pemegang peran `kia.diy` tanpa cakupan wilayah/fasilitas. Pemetaan peran kabupaten/kota/fasilitas belum ditetapkan.

## Keycloak lokal untuk non-ASN

Profil Compose `keycloak` menjalankan Keycloak 26.5.7 dan mengimpor realm `jogjakia` dari `deploy/keycloak/`. Dari root repositori:

```powershell
$env:POSTGRES_PASSWORD = "change-me-for-local-development"
$env:KEYCLOAK_ADMIN_PASSWORD = "change-me-for-local-keycloak"
docker compose --profile keycloak up -d keycloak
```

Issuer lokal `http://localhost:8182/realms/jogjakia`, discovery tersedia, dan alur Authorization Code + PKCE sudah diuji. Jalankan API dengan `NON_ASN_SSO_REALM_URL` dan `NON_ASN_SSO_CLIENT_ID` agar `/auth/exchange/non-asn` aktif. Detail provisioning dan pembuatan pengguna uji ada di [`../deploy/keycloak/README.md`](../deploy/keycloak/README.md). Realm lokal bukan pengganti provisioning produksi.

Penetapan peran tersedia melalui `POST /roles` dan layanan `internal/iam`. Aktor diambil dari sesi server, bukan body request. Layanan menolak cakupan yang tidak sesuai hierarki, memeriksa eligibility target, dan menyimpan assignment dalam transaksi.

## Bootstrap administrator awal

Setelah migrasi, akun admin awal harus lebih dulu masuk melalui SSO ASN sehingga record `users.sso_subject` terbentuk. Operator database menjalankan bootstrap satu kali dengan `BOOTSTRAP_ADMIN_SSO_SUBJECT` yang telah diverifikasi. Perintah menolak mengganti admin DIY aktif yang sudah ada dan aman dijalankan ulang untuk subject admin yang sama:

```powershell
$env:BOOTSTRAP_ADMIN_SSO_SUBJECT = "<subject OIDC yang sudah diverifikasi>"
go run ./cmd/bootstrap-admin
```

Perintah bootstrap hanya digunakan operator tepercaya pada database yang dituju; jangan menaruh subject atau kredensial produksi di repositori.
