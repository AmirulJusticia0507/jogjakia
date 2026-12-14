# Konfigurasi Lingkungan

Dokumen ini menetapkan struktur konfigurasi per lingkungan. Nilai yang ditandai **TBD** belum tersedia dan harus dikonfirmasi bersama pengelola domain, SSO, dan backend sebelum login dapat diverifikasi.

Status: diverifikasi sebagian pada 14 Desember 2026. Alias Vercel, nama environment, dan nilai callback diperiksa; 0 domain kustom; callback belum dikonfirmasi terdaftar pada SSO dan backend belum memiliki URL publik. Probe pada deployment publik menunjukkan login masih berakhir di `/login?error=config`.

## 1. Prinsip

- Semua variabel sensitif hanya berada di environment server dan tidak memakai prefix `NEXT_PUBLIC_`.
- Browser tidak memanggil backend Go secara langsung. Akses data melewati route BFF Next.js `/api/backend/*` pada origin aplikasi.
- Origin frontend harus tetap per lingkungan. Callback SSO harus persis `https://<origin>/api/auth/callback` tanpa query atau fragment.
- URL deployment Preview per commit bersifat unik dan berubah. Jangan mendaftarkan setiap URL tersebut sebagai callback. Gunakan alias branch yang stabil atau domain Preview khusus.
- Rahasia tidak disimpan di repositori, file compose, atau bundle browser.

## 2. Status Vercel dan bukti audit (14 Desember 2026)

Audit dilakukan dengan Vercel CLI pada proyek `jogjakia` (Root Directory `frontend/`). Tabel ini mencatat keadaan saat audit, bukan konfigurasi final.

| Butir | Keadaan | Bukti |
| --- | --- | --- |
| Environment variable | `SSO_REALM_URL`, `SSO_CLIENT_ID=diy-gov`, dan `SSO_REDIRECT_URI` ada pada Preview/Production; `DATABASE_URL` hanya ada di Production. `BACKEND_URL` dan variabel non-ASN belum ada | `vercel env ls --project jogjakia` |
| Domain kustom | 0 | `vercel domains ls` → `0 Domains found` |
| URL Production publik | `https://frontend-murex-three-60.vercel.app` | `curl -I` → `200`; halaman JogjaKIA tampil |
| Login pada deployment publik lama | `/api/auth/login` → `/login?error=config`; `/api/backend/me` → `503` | Probe pada bagian 2.2; deployment ini dibuat sebelum sebagian variabel ditambahkan |
| Alias Git `main` | `https://jogjakia-git-main-amirulputra0507-9703s-projects.vercel.app` | `curl -I` → `302` ke `vercel.com/sso-api` |
| Alias branch `phase-1-verification` | `https://jogjakia-git-phase-1-veri-3fe1c0-amirulputra0507-9703s-projects.vercel.app` | `curl -I` → `302` ke `vercel.com/sso-api` |
| Alias branch `phase-1-infra` | `https://jogjakia-git-phase-1-infra-amirulputra0507-9703s-projects.vercel.app` | Alias aktif; deployment Preview berstatus READY |

Nilai yang tersimpan: `SSO_REALM_URL=https://sso.jogjaprov.go.id/realms/satriya`, `SSO_CLIENT_ID=diy-gov`, dan `SSO_REDIRECT_URI` per environment. `DATABASE_URL` Production adalah secret pada proyek frontend dan tidak dibaca kode frontend; API Go tetap memerlukan database sendiri. Environment variable hanya berlaku pada deployment berikutnya, sehingga deployment lama belum tentu memakai nilai ini.

### 2.1 Konsekuensi yang terverifikasi

- Login SSO belum dapat diuji ujung ke ujung. `BACKEND_URL` belum tersedia, dan alias callback (Git `main` serta branch) mengembalikan `302` ke Vercel Deployment Protection. `SSO_REDIRECT_URI` sudah disimpan, tetapi nilainya menunjuk alias yang terlindungi tersebut.
- Perbaikan tidak cukup dengan mengganti satu variabel. Bila `SSO_REDIRECT_URI` Production diarahkan ke `https://frontend-murex-three-60.vercel.app/api/auth/callback`, route login akan meneruskan ke SSO, tetapi SSO akan menolak `redirect_uri` yang belum terdaftar. Kedua langkah harus dilakukan bersama: (1) tetapkan origin publik yang tidak terlindungi, (2) daftarkan callback persis itu pada client SSO, (3) isi `SSO_REDIRECT_URI` dan redeploy, (4) jalankan `npm run verify:env -- <origin>`. Tanpa langkah 2, pemeriksaan akan gagal di tahap otorisasi SSO, bukan di route login.
- `SSO_CLIENT_ID=diy-gov` sudah disimpan, tetapi Standard Flow, PKCE, `aud`/`azp`, dan UserInfo belum dikonfirmasi pengelola SSO.
- Alias branch Vercel saat ini mengembalikan `302` ke `vercel.com/sso-api` (Vercel Deployment Protection). Browser yang kembali dari SSO ke callback pada alias tersebut akan berhenti di login Vercel. Untuk menguji OAuth, gunakan origin publik yang tidak terlindungi atau nonaktifkan protection pada environment uji setelah disetujui.
- Satu `SSO_REDIRECT_URI` untuk semua Preview tidak cukup karena setiap branch memiliki origin berbeda. Vercel CLI mendukung nilai per branch melalui `--git-branch`; saat ini hanya branch `phase-1-verification` yang memiliki nilai.
- `https://frontend-murex-three-60.vercel.app` adalah URL Vercel yang dapat diakses publik, tetapi bukan domain resmi dan tidak dipakai oleh nilai `SSO_REDIRECT_URI` saat ini.

### 2.2 Probe terhadap deployment publik

Probe berikut dijalankan pada `https://frontend-murex-three-60.vercel.app`. Deployment tersebut dibuat sebelum `SSO_CLIENT_ID`, `SSO_REDIRECT_URI`, dan `DATABASE_URL` ditambahkan, sehingga hasilnya menggambarkan deployment lama, bukan environment Vercel saat ini.

| Request | Hasil | Arti |
| --- | --- | --- |
| `GET /` | `200`, halaman JogjaKIA tampil | Build frontend berhasil. |
| `GET /login` | `200` | Halaman login dapat dirender. |
| `GET /api/auth/login` | `307` → `/login?error=config` | Deployment lama belum memiliki `SSO_REDIRECT_URI`; deployment baru perlu diuji ulang. |
| `GET /api/auth/login?provider=non-asn` | `307` → `/login?error=config` | Issuer/client non-ASN belum dikonfigurasi. |
| `GET /api/auth/callback` tanpa `code`/`state` | `307` → `/login?error=state` | Callback menolak request tanpa state; tidak ada kebocoran. |
| `GET /api/backend/me` | `503` | BFF tidak dapat menjangkau backend karena `BACKEND_URL` kosong. |
| `GET /verifikasi`, `GET /verifikator` | `200` | Halaman tersedia, tetapi memerlukan sesi untuk data. |

Halaman `/login?error=config` menampilkan pesan "Login SSO belum dikonfigurasi untuk lingkungan ini" dan tidak mencetak nilai konfigurasi. Untuk memverifikasi perilaku setelah variabel ditambahkan, buat deployment baru pada origin yang tidak terlindungi, lalu ulangi probe `/api/auth/login`; hasilnya harus berupa redirect ke endpoint otorisasi SSO, bukan `?error=config`.

### 2.3 Perintah pengisian setelah nilai tersedia

Jalankan dari direktori `frontend/` yang sudah tertaut ke proyek, atau tambahkan `--project jogjakia`.

```powershell
# Nilai non-rahasia yang sama untuk semua lingkungan.
vercel env add SSO_REALM_URL production --value "https://sso.jogjaprov.go.id/realms/satriya" --no-sensitive --yes
vercel env add SSO_REALM_URL preview --value "https://sso.jogjaprov.go.id/realms/satriya" --no-sensitive --yes

# Nilai rahasia: gunakan prompt interaktif atau stdin, jangan --value pada terminal bersama.
vercel env add BACKEND_URL production --sensitive
vercel env add BACKEND_URL preview --git-branch phase-1-verification --sensitive

# Callback harus persis origin yang melayani request ditambah /api/auth/callback.
vercel env add SSO_REDIRECT_URI production --value "https://<domain-produksi>/api/auth/callback" --yes
vercel env add NON_ASN_SSO_REDIRECT_URI production --value "https://<domain-produksi>/api/auth/callback" --yes
```

Gunakan `--git-branch <nama-branch>` untuk setiap branch Preview yang perlu diuji. Setelah menambah atau mengubah variabel, buat deployment baru (`vercel --prod` untuk Production atau push commit) karena deployment lama tidak menerima environment baru. Verifikasi nama dan target dengan `vercel env ls --project jogjakia`; jangan mencetak nilai rahasia ke log.

Untuk memeriksa bahwa variabel terbaca pada environment tertentu, tarik ke berkas sementara di luar repositori, tampilkan hanya nama variabel, lalu hapus:

```powershell
vercel env pull "$env:TEMP\jogjakia-prod-env.txt" --environment production --yes
Select-String -Path "$env:TEMP\jogjakia-prod-env.txt" -Pattern '^(BACKEND_URL|SSO_|NON_ASN_SSO_)' |
  ForEach-Object { ($_.Line -split '=', 2)[0] }
Remove-Item "$env:TEMP\jogjakia-prod-env.txt" -Force
```

## 3. Matriks variabel

### Frontend Next.js (server-only)

| Variabel | Development | Preview | Production | Catatan |
| --- | --- | --- | --- | --- |
| `BACKEND_URL` | `http://localhost:8080` | TBD | TBD | Harus sama dengan `PORT` API Go (default `8080`). Wajib HTTPS di luar localhost. |
| `SSO_REALM_URL` | `https://sso.jogjaprov.go.id/realms/satriya` | sama; sudah diisi di Vercel | sama; sudah diisi di Vercel | Realm ASN DIY; konfirmasi ulang dengan pengelola SSO. |
| `SSO_CLIENT_ID` | `diy-gov` | `diy-gov` (branch `phase-1-verification`); sudah diisi di Vercel | `diy-gov`; sudah diisi di Vercel | Nilai disimpan di Vercel; Standard Flow/audience belum dikonfirmasi pengelola SSO. |
| `SSO_CLIENT_SECRET` | kosong untuk client public | secret Vercel | secret Vercel | Isi hanya bila client confidential. |
| `SSO_REDIRECT_URI` | `http://localhost:3000/api/auth/callback` | `https://jogjakia-git-phase-1-veri-3fe1c0-amirulputra0507-9703s-projects.vercel.app/api/auth/callback` | `https://jogjakia-git-main-amirulputra0507-9703s-projects.vercel.app/api/auth/callback` | Nilai disimpan di Vercel; pengelola SSO masih harus mendaftarkan callback persis ini. |
| `NON_ASN_SSO_REALM_URL` | `http://localhost:8182/realms/jogjakia` | TBD | TBD | Issuer Keycloak JogjaKIA terpisah. Nilai lokal disediakan profil Compose `keycloak`; lingkungan bersama masih menunggu provisioning. |
| `NON_ASN_SSO_CLIENT_ID` | `jogjakia-web` | sama | sama | Harus cocok dengan public client pada realm. |
| `NON_ASN_SSO_CLIENT_SECRET` | kosong untuk public client | kosong | kosong | Tidak dipakai pada template Keycloak public client. |
| `NON_ASN_SSO_REDIRECT_URI` | `http://localhost:3000/api/auth/callback` | `https://<branch-alias>/api/auth/callback` | `https://<domain>/api/auth/callback` | Wajib cocok dengan redirect URI pada client Keycloak. |

### Backend Go

| Variabel | Development | Preview | Production | Catatan |
| --- | --- | --- | --- | --- |
| `DATABASE_URL` | `postgres://...@localhost:65432/jogjakia?sslmode=disable` | TBD | Secret tersedia pada proyek frontend, tetapi API Go belum dideploy untuk memakainya | Gunakan TLS di luar localhost. Jangan arahkan frontend langsung ke database. |
| `PORT` | `8080` | TBD | TBD | Port internal layanan. `BACKEND_URL` frontend harus menunjuk port yang sama. |
| `SSO_REALM_URL` | realm `satriya` | sama | sama | Dipakai untuk discovery dan verifikasi assertion. |
| `SSO_CLIENT_ID` | `diy-gov` | TBD | TBD | Harus sama dengan audience token yang diterima. |
| `NON_ASN_SSO_REALM_URL` | `http://localhost:8182/realms/jogjakia` | TBD | TBD | Issuer harus sama dengan frontend. |
| `NON_ASN_SSO_CLIENT_ID` | `jogjakia-web` | TBD | TBD | Validasi `aud`/`azp` issuer non-ASN. |
| `COOKIE_SECURE` | `false` | `true` | `true` | Jangan matikan di lingkungan HTTPS. |
| `KTP_STORAGE_DIR` | `var/ktp` (di luar repositori) | TBD | TBD | Direktori privat dokumen KTP; produksi memerlukan object storage dan retensi. |

### Database lokal

| Variabel | Nilai contoh | Catatan |
| --- | --- | --- |
| `POSTGRES_DB` | `jogjakia` | Nama database. |
| `POSTGRES_USER` | `jogjakia` | Pengguna database. |
| `POSTGRES_PASSWORD` | nilai lokal | Jangan gunakan nilai contoh di lingkungan bersama. |
| `POSTGRES_PORT` | `65432` | Pilih port loopback di luar rentang yang dikecualikan Windows/Hyper-V. |
| `DATABASE_URL` | `postgres://...@localhost:65432/jogjakia?sslmode=disable` | Dipakai runner migrasi dan API. |

### Keycloak lokal (profil Compose `keycloak`)

| Variabel | Nilai contoh | Catatan |
| --- | --- | --- |
| `KEYCLOAK_PORT` | `8182` | Port loopback; hindari port yang sudah dipakai layanan lain. |
| `KEYCLOAK_ADMIN_USERNAME` | `admin` | Hanya untuk instance lokal. |
| `KEYCLOAK_ADMIN_PASSWORD` | nilai lokal | Jangan gunakan nilai contoh di lingkungan bersama. |

Issuer lokal `http://localhost:8182/realms/jogjakia` sudah diverifikasi: discovery merespons, realm `jogjakia` terimpor, dan login Authorization Code + PKCE mengarah kembali ke `/verifikasi`. Instance ini hanya untuk pengembangan; lihat [`keycloak/README.md`](keycloak/README.md).

### 3.1 Menjalankan tumpukan lokal

1. `docker compose up -d postgres` dan `docker compose --profile keycloak up -d keycloak`.
2. Jalankan migrasi: `DATABASE_URL=... go run ./cmd/migrate` dari `backend/`.
3. Jalankan API: `PORT=8080 DATABASE_URL=... go run ./cmd/api` (atau `PORT` lain bila `8080` sudah dipakai).
4. Salin `frontend/.env.example` ke `frontend/.env.local`, lalu pastikan `BACKEND_URL` menunjuk `PORT` API di langkah 3.
5. Jalankan `npm run dev` dan verifikasi:

```powershell
npm run verify:env -- http://localhost:3000 --allow-http
```

Hasil 14 Desember 2026 pada mesin pengembangan: **6/6 lulus** (ASN → `sso.jogjaprov.go.id`, non-ASN → Keycloak lokal, `/api/backend/me` → `401`, callback menolak request tanpa state). Pada mesin itu `PORT` API memakai `18080` karena `8080` sudah dipakai proses lain; itu pilihan lokal, bukan nilai bawaan. `frontend/.env.local` bersifat gitignored dan tidak boleh di-commit.

## 4. Domain dan callback

| Lingkungan | Origin frontend | Callback SSO | Status |
| --- | --- | --- | --- |
| Development | `http://localhost:3000` | `http://localhost:3000/api/auth/callback` | Dapat dipakai lokal. |
| Preview `phase-1-verification` | `https://jogjakia-git-phase-1-veri-3fe1c0-amirulputra0507-9703s-projects.vercel.app` | origin yang sama + `/api/auth/callback` | Alias branch dan deployment Preview READY. Nilai `SSO_REDIRECT_URI` sudah disimpan, tetapi alias mengembalikan `302` ke Vercel SSO dan callback belum terdaftar/diuji pada SSO. |
| Preview `phase-1-infra` | `https://jogjakia-git-phase-1-infra-amirulputra0507-9703s-projects.vercel.app` | origin yang sama + `/api/auth/callback` | Alias branch aktif; `302` ke Vercel SSO; tidak ada nilai environment khusus branch ini. |
| Production (alias Git, nilai saat ini) | `https://jogjakia-git-main-amirulputra0507-9703s-projects.vercel.app` | `https://jogjakia-git-main-amirulputra0507-9703s-projects.vercel.app/api/auth/callback` | Nilai `SSO_REDIRECT_URI` Production menunjuk alias ini. Alias mengembalikan `302` ke Vercel SSO, sehingga **belum layak** sebagai callback OAuth selama protection aktif. |
| Production publik (sementara) | `https://frontend-murex-three-60.vercel.app` | origin yang sama + `/api/auth/callback` | `200`; URL Vercel, bukan domain resmi. Tidak dipakai oleh nilai environment saat ini. |

Ketentuan:

- Callback harus memakai HTTPS di Preview dan Production.
- Origin pada `SSO_REDIRECT_URI` harus sama dengan origin request yang sedang melayani callback. Mulai login dari alias branch, bukan dari URL deployment acak.
- Bila memakai alias branch Vercel, gunakan alias yang tidak berubah saat commit baru dibuat, bukan URL deployment acak.
- Alias branch hanya stabil selama branch dipertahankan. Jangan menghapus branch Preview sebelum callback pengganti terdaftar dan diuji.
- Origin callback tidak boleh terlindungi Vercel Deployment Protection. Bila protection aktif, browser akan diarahkan ke login Vercel sebelum request mencapai `/api/auth/callback`.
- Perubahan domain atau callback memerlukan pembaruan client SSO dan redeploy.

### 4.1 Usulan penetapan (menunggu persetujuan)

Bagian ini adalah **usulan** agar keputusan dapat diambil cepat. Belum ada domain yang dipilih atau didaftarkan.

| Lingkungan | Usulan origin | Usulan callback | Alasan |
| --- | --- | --- | --- |
| Development | `http://localhost:3000` | `http://localhost:3000/api/auth/callback` | Sudah dipakai dan diuji. |
| Preview | Satu branch uji dengan domain Preview khusus, mis. `preview.<domain-resmi>` | `https://preview.<domain-resmi>/api/auth/callback` | Stabil lintas commit dan tidak bergantung pada nama branch. |
| Production | Domain resmi layanan, mis. `<subdomain>.jogjaprov.go.id` | `https://<subdomain>.jogjaprov.go.id/api/auth/callback` | Satu origin tetap; tidak memakai URL `*.vercel.app`. |
| API backend | `api.<domain-resmi>` (Preview dan Production terpisah) | — | Hanya diakses BFF; ingress dibatasi. |

Bila domain Preview khusus tidak dapat disediakan, alternatifnya adalah satu branch uji tetap dengan alias branch Vercel dan Deployment Protection dinonaktifkan hanya untuk origin tersebut. Jangan memakai alias `main` untuk callback karena alias tersebut juga terlindungi.

Konsekuensi yang harus disetujui bersamaan:

- Callback Production dan Preview terdaftar pada client SSO ASN dan client Keycloak non-ASN.
- `SSO_REDIRECT_URI` dan `NON_ASN_SSO_REDIRECT_URI` diisi per environment, bukan satu nilai untuk semua Preview.
- Deployment Protection tidak aktif pada origin callback yang dipakai OAuth.
- Domain resmi memakai HTTPS dengan sertifikat yang valid.

## 5. CORS dan akses backend

- CORS browser tidak diperlukan selama semua akses melewati BFF pada origin yang sama.
- Jangan mengaktifkan `Access-Control-Allow-Origin: *`, terutama bersama cookie atau kredensial.
- Bila akses lintas origin langsung memang dibuka, backend harus memakai allowlist origin per lingkungan, `Access-Control-Allow-Credentials: true`, metode serta header yang eksplisit, dan `Vary: Origin`.
- Batasi ingress backend agar hanya dapat diakses dari layanan BFF/Vercel dan operator yang berwenang. Jangan mengekspos database ke internet.
- Cookie sesi tidak boleh dapat dibaca JavaScript. Route BFF hanya meneruskan cookie `session` dan `refresh_token` yang diizinkan.

## 6. Cookie dan sesi

- Nama cookie sesi saat ini: `session`.
- Atribut: `HttpOnly`, `Secure` di lingkungan HTTPS, `SameSite=Lax`, `Path=/`, tanpa atribut `Domain` (host-only).
- Masa berlaku sesi saat ini 12 jam dan dapat dicabut melalui logout. Nilai refresh token belum diterbitkan backend; konfirmasi kontraknya dengan identity-service.
- Nama, masa berlaku, dan perilaku refresh harus dikonfirmasi ulang bersama pengelola SSO/identity-service.

## 7. Verifikasi lingkungan

1. Isi environment Vercel untuk Preview dan Production melalui dashboard atau `vercel env add`.
2. Pastikan `BACKEND_URL` dapat dijangkau dari Vercel dan menggunakan HTTPS.
3. Daftarkan callback lingkungan pada client SSO sebelum menguji login.
4. Deploy ulang setelah perubahan environment; environment tidak diterapkan pada deployment lama.
5. Uji alur: `/login` → SSO → `/api/auth/callback` → `/api/backend/me` → logout.
6. Periksa log deployment tanpa mencetak token, kode otorisasi, NIK, atau isi dokumen identitas.

Pemeriksaan Vercel pada 14 Desember 2026 menemukan `SSO_REALM_URL`, `SSO_CLIENT_ID=diy-gov`, dan `SSO_REDIRECT_URI` pada Preview/Production, serta `DATABASE_URL` hanya pada Production. Preview dibatasi ke branch `phase-1-verification`. Nilai realm cocok dengan issuer `satriya`. Tidak ditemukan `BACKEND_URL` atau variabel realm non-ASN bersama. `DATABASE_URL` berada pada proyek frontend dan tidak dipakai kode frontend; API Go tetap memerlukan deployment terpisah. Callback SSO dan Standard Flow client belum dikonfirmasi pada pengelola SSO. Karena `BACKEND_URL` kosong dan alias Git terlindungi Deployment Protection, langkah 2–5 belum dapat diselesaikan; lihat probe pada bagian 2.2.

### 7.1 Skrip pemeriksaan otomatis

`deploy/verify-environment.mjs` menjalankan pemeriksaan di atas tanpa dependensi eksternal dan tanpa mencetak rahasia. Skrip menolak origin non-HTTPS kecuali localhost, lalu memeriksa enam hal:

1. `GET /` dan `GET /login` mengembalikan `200`.
2. `GET /api/auth/login?provider=asn` mengarah ke endpoint otorisasi OIDC, bukan `/login?error=config` atau Vercel Deployment Protection, dengan `response_type=code`, PKCE `S256`, `state`, dan `redirect_uri` yang origin-nya sama dengan origin yang diuji.
3. Pemeriksaan yang sama untuk `provider=non-asn`.
4. `GET /api/backend/me` mengembalikan `200`/`401`/`403`, bukan `503`.
5. `GET /api/auth/callback` tanpa `code`/`state` ditolak ke `/login?error=state`.
6. Ringkasan `PASS`/`FAIL` dengan exit code non-nol bila ada yang gagal.

```powershell
npm run verify:env -- https://frontend-murex-three-60.vercel.app
npm run verify:env -- http://localhost:3000 --allow-http
```

Skrip dapat juga dijalankan langsung dengan `node deploy/verify-environment.mjs <origin>`.

Hasil 14 Desember 2026 terhadap `https://frontend-murex-three-60.vercel.app` adalah **3/6 lulus**: `/`, `/login`, dan penolakan callback lulus; kedua route login gagal dengan `/login?error=config` dan `/api/backend/me` mengembalikan `503`. Ini konsisten dengan bagian 2.2 dan menjadi bukti bahwa environment belum lengkap. Terhadap tumpukan lokal, `provider=non-asn` lulus (mengarah ke issuer Keycloak lokal) sehingga jalur sukses skrip juga terbukti. Terhadap alias Git `main`, skrip melaporkan **0/6** karena setiap request dijawab `302` ke `vercel.com/sso-api` (Deployment Protection); ini membuktikan alias tersebut tidak dapat dipakai sebagai origin callback OAuth. Jalankan skrip ini setelah mengisi environment dan mendeploy ulang; login baru boleh dianggap terverifikasi bila keenam pemeriksaan lulus.

## 8. Input yang diperlukan untuk membuka blocker

| ID | Blocker | Dibutuhkan dari | Input minimum |
| --- | --- | --- | --- |
| B1 | `BACKEND_URL` Preview | Tim backend/platform | URL HTTPS stabil, endpoint `/readyz`, konektivitas dari Vercel, database, dan penyimpanan dokumen. Image `backend/Dockerfile` sudah tersedia dan diuji lokal, tetapi belum diterapkan. |
| B2 | `BACKEND_URL` Production | Tim backend/platform | Sama dengan B1, ditambah backup, pemantauan, dan pembatasan ingress. |
| B3 | Domain frontend resmi | Pemilik domain/komunikasi | Nama domain, kepemilikan DNS, TLS, dan keputusan apakah domain dilayani Vercel atau host lain. |
| B4 | Strategi Preview | Tim platform | Satu branch uji dengan origin stabil atau domain Preview khusus; keputusan menonaktifkan Deployment Protection pada origin uji. |
| B5 | Client SSO ASN per lingkungan | Pengelola SSO | Client ID/secret, Standard Flow, PKCE `S256`, redirect URI terdaftar, jenis token assertion, `aud`/`azp`, dan klaim UserInfo. |
| B6 | Issuer/client Keycloak non-ASN | Tim platform/Keycloak | URL HTTPS, client ID, admin secret di luar repositori, database persisten, TLS, dan backup. |
| B7 | Kebijakan realm non-ASN | Pemilik layanan | Registrasi, verifikasi email/telepon, OTP/MFA, pemulihan akun, dan kebijakan kata sandi. |
| B8 | Kontrak DTSEN | Pemilik data kependudukan | Endpoint, autentikasi, skema respons, scope, dasar akses, audit, dan pembatasan penyimpanan. |
| B9 | Penyimpanan KTP produksi | Pemilik data/keamanan | Object storage privat, enkripsi at-rest, pemindaian malware, URL bertanda tangan, retensi, dan prosedur penghapusan. |
| B10 | Bootstrap admin DIY | Operator database dan pemilik IAM | Subject OIDC admin awal yang sudah diverifikasi, koneksi database target, dan izin menjalankan perintah satu kali. |

Setelah B1–B5 tersedia, urutan verifikasi minimum adalah: isi environment per branch, daftarkan callback, redeploy, uji `/login`, lalu catat hasilnya di dokumen ini. Jangan menandai checklist selesai hanya karena variabel sudah diisi; login harus diuji sampai `/api/backend/me`.

## 9. Checklist sebelum rilis

- [ ] Domain kustom frontend Production ditetapkan; alias Vercel tersedia dan deployment READY.
- [ ] URL backend Preview dan Production tersedia serta memakai HTTPS.
- [ ] Callback SSO terdaftar persis untuk setiap lingkungan; nilai Vercel sudah disiapkan.
- [ ] Client SSO mengaktifkan Standard Flow dan PKCE `S256`.
- [ ] Rahasia hanya tersimpan di environment Vercel/secret manager.
- [ ] CORS backend sesuai kebijakan akses yang disetujui.
- [ ] Cookie sesi memiliki atribut yang benar dan diuji di browser.
- [ ] Log tidak memuat token, kode otorisasi, NIK, atau data identitas sensitif.
