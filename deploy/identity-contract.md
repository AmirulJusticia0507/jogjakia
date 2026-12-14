# Draf Kontrak Identitas dan Verifikasi

Dokumen ini merangkum kontrak yang **sudah diimplementasikan** dan keputusan yang **belum ditetapkan**. Jangan menganggap bagian berstatus draf sebagai aturan final. Perubahan kontrak harus disepakati bersama pengelola SSO DIY, pemilik data kependudukan/DTSEN, pemilik domain verifikasi, dan pengelola penyimpanan dokumen.

Status: draf per 14 Desember 2026. Jalur OIDC non-ASN tersedia dan diverifikasi pada Keycloak lokal. Alur pengajuan/verifikasi serta empat status hasil sudah diimplementasikan. Provisioning lingkungan bersama, kontrak DTSEN, penyimpanan produksi, dan kebijakan verifikator masih terbuka.

## 1. SSO ASN DIY

### 1.1 Alur yang saat ini dipakai

1. `/api/auth/login` membuat `state` dan PKCE verifier, menyimpannya pada cookie `HttpOnly` berumur 10 menit, lalu mengarahkan browser ke authorization endpoint realm `satriya`.
2. Parameter otorisasi: `response_type=code`, `scope=openid profile email`, `code_challenge_method=S256`, dan `redirect_uri` dari `SSO_REDIRECT_URI`.
3. `/api/auth/callback` memvalidasi `state`, menukar code di server, lalu mengirim token sebagai header `X-User-Assertion` ke `POST {BACKEND_URL}/auth/exchange`.
4. Backend memverifikasi issuer, signature, masa berlaku, `aud`/`azp` terhadap client ID, lalu mencocokkan `sub` dengan UserInfo.
5. Backend membuat pengguna `ASN_DIY`, menyimpan sesi opaque, dan mengeluarkan cookie `session` `HttpOnly`. Token tidak disimpan di browser storage.

### 1.2 Hal yang wajib dikonfirmasi

- Metadata `https://sso.jogjaprov.go.id/realms/satriya/.well-known/openid-configuration` saat ini merespons dengan issuer yang cocok dan mengiklankan metode PKCE `S256`. Ini mengonfirmasi kemampuan realm, bukan konfigurasi Standard Flow client atau callback khusus `diy-gov`.
- **Jenis token assertion.** Implementasi saat ini mengirim `access_token` dan memverifikasinya sebagai JWT bertanda tangan, lalu memanggil UserInfo dengan token yang sama. Pengelola SSO harus memastikan access token memang JWT dengan `aud`/`azp` yang memuat client ID. Alternatif yang lebih eksplisit adalah mengirim `id_token` sebagai assertion. Pilih salah satu dan dokumentasikan.
- **Klaim NIP.** Backend memetakan klaim `nip` bila tersedia. Nama mapper, apakah klaim berada di token atau UserInfo, dan apakah nilainya dijamin unik harus dikonfirmasi.
- **Klaim nama dan email.** Pastikan `name` selalu tersedia dan email tidak bentrok dengan pengguna lain. Perilaku bila email kosong atau duplikat perlu ditetapkan.
- **Standard Flow dan PKCE.** Client `diy-gov` harus mengaktifkan Standard Flow, PKCE `S256`, dan callback yang terdaftar persis per lingkungan. Client confidential memerlukan `SSO_CLIENT_SECRET` di server.
- **UserInfo.** Konfirmasi apakah endpoint UserInfo mengembalikan `sub`, `name`, `email`, dan `nip` dengan nilai yang konsisten.
- **Masa berlaku dan refresh.** Sesi backend saat ini 12 jam tanpa refresh token. Konfirmasi apakah identity-service akan menerbitkan `refresh_token`, aturan rotasi, dan pencabutan sesi.
- **Logout.** Konfirmasi apakah logout lokal cukup atau perlu end-session endpoint SSO beserta `post_logout_redirect_uri`.

### Status environment Vercel

Pada 14 Desember 2026, `SSO_REALM_URL` telah diverifikasi cocok dengan issuer `satriya`; `SSO_CLIENT_ID=diy-gov` dan `SSO_REDIRECT_URI` sudah disimpan untuk alias Preview branch `phase-1-verification` dan alias Production `main`. Pengelola SSO masih perlu mengonfirmasi Standard Flow, audience/authorized party, klaim UserInfo, dan mendaftarkan kedua callback. `BACKEND_URL` publik belum tersedia sehingga alur belum dapat diuji end-to-end. Detail alias dan daftar environment ada di [`deploy/environments.md`](environments.md).

### 1.3 Kontrak exchange saat ini

```http
POST /auth/exchange
Accept: application/vnd.api+json
Content-Type: application/vnd.api+json
X-User-Assertion: <token>
```

Respons sukses: `204 No Content` dengan `Set-Cookie: session=<opaque>; HttpOnly; Secure; SameSite=Lax; Path=/`.

Kode galat yang mungkin: `authentication_unavailable` (503), `invalid_assertion` (401), `required_identity_claim_missing` (401), `identity_persistence_failed` (500), `session_creation_failed` (500).

Endpoint `/auth/exchange` hanya boleh dipanggil server BFF; route browser menolak path tersebut.

## 2. Pengguna non-ASN

### 2.1 Realm dan autentikasi

- Gunakan realm Keycloak terpisah dari `satriya`. Template tersedia di [`deploy/keycloak/`](keycloak/README.md) dan sudah diverifikasi pada instance lokal; provisioning lingkungan bersama belum dilakukan.
- BFF menyediakan jalur PKCE melalui `/api/auth/login?provider=non-asn`; backend memakai issuer/client terpisah di `NON_ASN_SSO_REALM_URL` dan `NON_ASN_SSO_CLIENT_ID`. Token harus memenuhi `aud`/`azp` dan UserInfo memuat `sub` serta `name`. Akun hasil login dibuat sebagai `NON_ASN` dengan `verification_status=unverified`, lalu diarahkan ke `/verifikasi`. Alur lokal ini sudah diuji dari login hingga `/me`.
- Client frontend disarankan public client dengan Authorization Code + PKCE `S256`, tanpa implicit flow dan tanpa direct access grant.
- Registrasi mandiri, verifikasi email/telepon, dan kebijakan OTP belum ditetapkan. Generator OTP pada helper lokal tidak dipakai aplikasi.
- Kebijakan kata sandi, MFA untuk verifikator, dan pemulihan akun harus ditetapkan sebelum realm diprovisikan ke lingkungan bersama.

### 2.2 Pemeriksaan NIK dan DTSEN

Usulan kontrak yang perlu disepakati:

| Aspek | Usulan | Status |
| --- | --- | --- |
| Format NIK | 16 digit angka, normalisasi spasi/tanda baca sebelum validasi | Perlu konfirmasi |
| Keunikan NIK | Satu NIK hanya boleh terhubung ke satu akun aktif | Perlu keputusan domain |
| Status kependudukan DIY | Ditentukan dari sumber resmi/DTSEN, bukan hanya dua digit awal NIK | Perlu keputusan |
| Sumber DTSEN | Endpoint, kredensial, format respons, dan dasar akses dari pengelola DTSEN | Belum tersedia |
| Data yang disimpan | Referensi hasil dan metadata minimum; payload penuh hanya bila disetujui | Perlu keputusan |
| Persetujuan | Teks, tujuan, dan bukti persetujuan pemeriksaan data | Belum ditetapkan |
| Kegagalan layanan | Jalur manual dengan penandaan `dtsen_found = false/null` dan pemeriksaan verifikator | Perlu keputusan |
| Logging | Jangan mencatat NIK, payload DTSEN, atau isi dokumen pada log aplikasi | Wajib |

Empat status hasil verifikasi yang telah dirancang adalah `verified_registered_resident`, `verified_unregistered_resident`, `verified_registered_non_resident`, dan `verified_unregistered_non_resident`. Backend menurunkan status dari dua dimensi—`dtsen_registered` dan `diy_resident`—yang diisi verifikator; kode status tidak diterima dari klien. Pemetaan ini sudah diimplementasikan dan diuji, tetapi **dasar penentuan kedua dimensi** (sumber DTSEN dan bukti domisili) masih menunggu kontrak resmi. Selama kontrak belum ada, verifikator mengisi dimensi secara manual berdasarkan pemeriksaan dokumen.

### 2.3 Penyimpanan dokumen KTP

Usulan kontrol minimum:

- Unggah melalui server/BFF atau presigned URL berumur pendek; bucket bersifat privat.
- Kunci objek dibuat server, bukan dari nama berkas pengguna.
- Batasi tipe berkas dan ukuran; lakukan pemeriksaan malware sebelum dipakai verifikator.
- Enkripsi saat transit dan saat disimpan; akses baca memakai URL bertanda tangan berumur pendek.
- Catat audit akses unduh beserta aktor, waktu, dan tujuan.
- Tetapkan masa retensi, penghapusan setelah ditolak/diverifikasi, dan prosedur penghapusan atas permintaan.
- Jangan menyimpan gambar KTP di repositori, cache offline, atau log.

Implementasi lokal saat ini memakai penyimpanan direktori privat (`KTP_STORAGE_DIR`), kunci buatan server, batas 8 MB, tipe JPEG/PNG/PDF, dan tabel audit `verification_document_access`. Kontrol ini belum memenuhi kebutuhan produksi: **object storage, enkripsi at-rest, pemindaian malware, URL bertanda tangan, dan retensi masih belum ditetapkan**.

### 2.4 Alur pengajuan dan verifikasi

Status pengajuan: `pending` → `approved` atau `rejected`, dengan catatan peninjau. Persetujuan menetapkan `users.verification_status`, `verified_by`, dan `verified_at` dalam satu transaksi. Pengajuan ulang setelah `rejected` diizinkan; pengajuan `pending` ganda dan NIK yang sudah menunggu ditolak.

Endpoint yang **sudah diimplementasikan** (lihat `backend/internal/api/verification.go`):

| Metode | Rute | Pemakai | Keterangan |
| --- | --- | --- | --- |
| `POST` | `/verification/submissions` | Pengguna non-ASN | Membuat pengajuan; menolak pengajuan `pending` ganda. |
| `GET` | `/verification/submissions/me` | Pengguna non-ASN | Status dan catatan pengajuan sendiri. |
| `GET` | `/verification/submissions?status=pending` | Verifikator | Daftar pengajuan; sementara seluruh DIY. |
| `GET` | `/verification/submissions/{id}/ktp` | Pemilik/verifikator | Unduh dokumen; akses dicatat pada audit. |
| `POST` | `/verification/submissions/{id}/review` | Verifikator | Keputusan `approved`/`rejected`, dua dimensi, dan catatan. |

Antarmuka tersedia di `/verifikasi` (pengguna) dan `/verifikator` (peninjau). Verifikator sementara dibatasi pada peran `kia.diy` tanpa cakupan wilayah/fasilitas.

Keputusan yang belum ditetapkan:

- Peran mana yang boleh memverifikasi: `kia.diy`, `kia.kabkota`, `kia.faskes`, atau kombinasi dengan cakupan wilayah. Implementasi sementara memakai `kia.diy`.
- Batas jumlah pengajuan ulang setelah ditolak. Saat ini pengajuan ulang diizinkan tanpa batas eksplisit.
- Apakah verifikator dapat mengoreksi data biodata atau hanya menyetujui/menolak. Saat ini verifikator tidak dapat mengubah biodata.
- Kebijakan audit, retensi, dan akses dokumen.
- Perlindungan CSRF, rate limit, dan deteksi pengajuan ganda. BFF memeriksa `Origin` untuk request yang mengubah state, tetapi rate limit belum ada.

## 3. Bukti implementasi terkait

- Login dan PKCE: [`frontend/src/app/api/auth/login/route.ts`](../frontend/src/app/api/auth/login/route.ts)
- Callback dan pertukaran sesi: [`frontend/src/app/api/auth/callback/route.ts`](../frontend/src/app/api/auth/callback/route.ts)
- Verifikasi assertion dan sesi: [`backend/internal/auth/`](../backend/internal/auth/)
- Endpoint exchange ASN/non-ASN, profil, peran, dan logout: [`backend/internal/api/handlers.go`](../backend/internal/api/handlers.go)
- Skema pengguna, pengajuan, sesi, dan peran: [`backend/migrations/0001_identity_and_registry.sql`](../backend/migrations/0001_identity_and_registry.sql)
- Pemisahan subject ASN dan Keycloak: [`backend/migrations/0002_auth_subject_by_user_type.sql`](../backend/migrations/0002_auth_subject_by_user_type.sql)
- Kendala pengajuan, status hasil, keunikan NIK, dan audit dokumen: [`backend/migrations/0005_verification_workflow.sql`](../backend/migrations/0005_verification_workflow.sql)
- Layanan verifikasi dan derivasi status: [`backend/internal/verification/`](../backend/internal/verification/)
- Endpoint HTTP verifikasi: [`backend/internal/api/verification.go`](../backend/internal/api/verification.go)
- Halaman pengguna dan verifikator: [`frontend/src/app/verifikasi/`](../frontend/src/app/verifikasi/), [`frontend/src/app/verifikator/`](../frontend/src/app/verifikator/)
- Pemilihan issuer login terpisah di BFF: [`frontend/src/app/api/auth/`](../frontend/src/app/api/auth/)

## 4. Keputusan terbuka

1. Jenis token assertion dan klaim NIP dari SSO ASN.
2. Domain frontend, URL backend, dan callback per lingkungan (lihat [`deploy/environments.md`](environments.md)).
3. Provisioning realm non-ASN ke lingkungan bersama beserta kebijakan registrasi dan MFA. Realm lokal sudah diverifikasi.
4. Kontrak DTSEN, dasar akses, dan data minimum yang disimpan.
5. Penyimpanan produksi, retensi, enkripsi, pemindaian malware, dan audit dokumen KTP.
6. Peran dan cakupan verifikator untuk empat status verifikasi. Sementara `kia.diy`.
