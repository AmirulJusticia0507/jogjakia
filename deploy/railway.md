# Backend di Railway

Frontend tetap di Vercel. Dokumen ini menyiapkan service API Go terpisah di Railway; service belum dibuat atau dideploy dari repository ini.

## Konfigurasi service

1. Buat Railway service dari repository JogjaKIA.
2. Atur Root Directory ke `/backend` agar Dockerfile dan build context memakai modul Go backend.
3. Deploy image dari `backend/Dockerfile`. Image menyediakan dua executable: `./api` dan `./migrate`; perintah start bawaan adalah `./api`.
4. Atur health check path ke `/readyz`. Endpoint ini baru siap setelah PostgreSQL dapat diakses dan discovery OIDC ASN berhasil.
5. Tambahkan persistent volume pada `/data` untuk penyimpanan dokumen saat ini; pertahankan satu replica API selama memakai filesystem lokal. Pastikan service dapat menulis ke `/data/ktp`, backup volume, dan uji pemulihan sebelum menerima dokumen nyata.
6. Buat domain HTTPS publik untuk API, kemudian set nilainya sebagai `BACKEND_URL` pada Vercel Preview dan Production. Redeploy frontend sesudah perubahan.

## Environment backend

Set melalui pengaturan Variables/service Railway. Jangan commit nilai rahasia atau menaruhnya pada environment frontend.

| Variabel | Nilai/keterangan |
| --- | --- |
| `DATABASE_URL` | URL koneksi PostgreSQL Neon dari secret store; gunakan koneksi TLS dan jangan gunakan URL database di frontend. |
| `SSO_REALM_URL` | `https://sso.jogjaprov.go.id/realms/satriya` |
| `SSO_CLIENT_ID` | `diy-gov`; harus cocok dengan audience token ASN yang dikirim BFF. |
| `NON_ASN_SSO_REALM_URL` | Issuer realm JogjaKIA yang dapat dijangkau Railway; jangan gunakan `localhost`. Opsional sampai login non-ASN diprovisikan. |
| `NON_ASN_SSO_CLIENT_ID` | Client OIDC non-ASN yang sama dengan konfigurasi frontend. |
| `KTP_STORAGE_DIR` | `/data/ktp`; Dockerfile mengatur nilai ini. |
| `COOKIE_SECURE` | `true` untuk HTTPS. |
| `PORT` | Gunakan nilai yang disediakan platform. API membaca `PORT` dan listen pada seluruh interface container. |

Jalankan migrasi sebagai langkah rilis terkontrol dengan `./migrate` setelah `DATABASE_URL` tersedia dan sebelum API menerima traffic. Migrator menerapkan file SQL yang belum tercatat pada `schema_migrations`; tinjau perubahan migrasi sebelum menjalankannya terhadap Production.

## Batas kesiapan

- Penyimpanan dokumen pada backend masih filesystem lokal. Volume memberi persistensi untuk satu instance, tetapi bukan object storage, pemindaian malware, atau backup offsite; jangan aktifkan pengajuan KTP Production sebelum retensi, akses, enkripsi, backup, dan pemulihan disepakati.
- Worker/outbox SATUSEHAT belum diimplementasikan. Jangan buat service worker terpisah sebelum kontrak FHIR, kredensial, ID organisasi, dan kebijakan retry/idempotensi tersedia.
- `KEYCLOAK_SERVICES_*` belum dipakai oleh panggilan backend saat ini; client itu tidak menggantikan OIDC ASN/non-ASN.
- Backend belum dideploy, sehingga URL API, health check publik, integrasi login, CORS/akses ingress, backup, dan alert masih harus diverifikasi pada environment Railway tujuan.
