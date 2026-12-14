# Konfigurasi Lingkungan

Dokumen ini menetapkan struktur konfigurasi per lingkungan. Nilai yang ditandai **TBD** belum tersedia dan harus dikonfirmasi bersama pengelola domain, SSO, dan backend sebelum login dapat diverifikasi.

Status: diverifikasi sebagian pada 14 Desember 2026. Alias Vercel, nama environment, dan nilai callback diperiksa; callback belum dikonfirmasi terdaftar pada SSO dan backend belum memiliki URL publik.

## 1. Prinsip

- Semua variabel sensitif hanya berada di environment server dan tidak memakai prefix `NEXT_PUBLIC_`.
- Browser tidak memanggil backend Go secara langsung. Akses data melewati route BFF Next.js `/api/backend/*` pada origin aplikasi.
- Origin frontend harus tetap per lingkungan. Callback SSO harus persis `https://<origin>/api/auth/callback` tanpa query atau fragment.
- URL deployment Preview per commit bersifat unik dan berubah. Jangan mendaftarkan setiap URL tersebut sebagai callback. Gunakan alias branch yang stabil atau domain Preview khusus.
- Rahasia tidak disimpan di repositori, file compose, atau bundle browser.

## 2. Matriks variabel

### Frontend Next.js (server-only)

| Variabel | Development | Preview | Production | Catatan |
| --- | --- | --- | --- | --- |
| `BACKEND_URL` | `http://localhost:8080` | TBD | TBD | Belum tersedia. Wajib HTTPS di luar localhost. |
| `SSO_REALM_URL` | `https://sso.jogjaprov.go.id/realms/satriya` | sama | sama | Realm ASN DIY; konfirmasi ulang dengan pengelola SSO. |
| `SSO_CLIENT_ID` | `diy-gov` | `diy-gov` (branch `phase-1-verification`) | `diy-gov` | Nilai disimpan di Vercel; Standard Flow/audience belum dikonfirmasi pengelola SSO. |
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
| `PORT` | `8080` | TBD | TBD | Port internal layanan. |
| `SSO_REALM_URL` | realm `satriya` | sama | sama | Dipakai untuk discovery dan verifikasi assertion. |
| `SSO_CLIENT_ID` | `diy-gov` | TBD | TBD | Harus sama dengan audience token yang diterima. |
| `KEYCLOAK_SERVICES_ISSUER_URL` | `https://sso.jogjaprov.go.id/realms/diy-gov-services` | TBD | TBD | Realm client layanan backend; terpisah dari realm login ASN `satriya`. |
| `KEYCLOAK_SERVICES_CLIENT_ID` | `healthcare-be` | sama | sama | Client service-to-service; grant, role, audience, dan API tujuan perlu dikonfirmasi. |
| `KEYCLOAK_SERVICES_CLIENT_SECRET` | kosong | secret backend | secret backend | Belum tersedia. Simpan hanya di runtime/secret store backend. |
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

## 3. Domain dan callback

| Lingkungan | Origin frontend | Callback SSO | Status |
| --- | --- | --- | --- |
| Development | `http://localhost:3000` | `http://localhost:3000/api/auth/callback` | Dapat dipakai lokal. |
| Preview | `https://jogjakia-git-phase-1-veri-3fe1c0-amirulputra0507-9703s-projects.vercel.app` (branch `phase-1-verification`) | `https://jogjakia-git-phase-1-veri-3fe1c0-amirulputra0507-9703s-projects.vercel.app/api/auth/callback` | Alias branch dan deployment Preview berstatus READY. Callback sudah menjadi nilai environment, belum terdaftar/diuji pada SSO. |
| Production | `https://jogjakia-git-main-amirulputra0507-9703s-projects.vercel.app` (alias branch Vercel) | `https://jogjakia-git-main-amirulputra0507-9703s-projects.vercel.app/api/auth/callback` | Deployment Production READY. Belum ada domain kustom; callback belum terdaftar/diuji pada SSO. |

Ketentuan:

- Callback harus memakai HTTPS di Preview dan Production.
- Origin pada `SSO_REDIRECT_URI` harus sama dengan origin request yang sedang melayani callback. Mulai login dari alias branch, bukan dari URL deployment acak.
- Bila memakai alias branch Vercel, gunakan alias yang tidak berubah saat commit baru dibuat, bukan URL deployment acak.
- Alias branch hanya stabil selama branch dipertahankan. Jangan menghapus branch Preview sebelum callback pengganti terdaftar dan diuji.
- Perubahan domain atau callback memerlukan pembaruan client SSO dan redeploy.

## 4. CORS dan akses backend

- CORS browser tidak diperlukan selama semua akses melewati BFF pada origin yang sama.
- Jangan mengaktifkan `Access-Control-Allow-Origin: *`, terutama bersama cookie atau kredensial.
- Bila akses lintas origin langsung memang dibuka, backend harus memakai allowlist origin per lingkungan, `Access-Control-Allow-Credentials: true`, metode serta header yang eksplisit, dan `Vary: Origin`.
- Batasi ingress backend agar hanya dapat diakses dari layanan BFF/Vercel dan operator yang berwenang. Jangan mengekspos database ke internet.
- Cookie sesi tidak boleh dapat dibaca JavaScript. Route BFF hanya meneruskan cookie `session` dan `refresh_token` yang diizinkan.

## 5. Cookie dan sesi

- Nama cookie sesi saat ini: `session`.
- Atribut: `HttpOnly`, `Secure` di lingkungan HTTPS, `SameSite=Lax`, `Path=/`, tanpa atribut `Domain` (host-only).
- Masa berlaku sesi saat ini 12 jam dan dapat dicabut melalui logout. Nilai refresh token belum diterbitkan backend; konfirmasi kontraknya dengan identity-service.
- Nama, masa berlaku, dan perilaku refresh harus dikonfirmasi ulang bersama pengelola SSO/identity-service.

## 6. Verifikasi lingkungan

1. Isi environment Vercel untuk Preview dan Production melalui dashboard atau `vercel env add`.
2. Pastikan `BACKEND_URL` dapat dijangkau dari Vercel dan menggunakan HTTPS.
3. Daftarkan callback lingkungan pada client SSO sebelum menguji login.
4. Deploy ulang setelah perubahan environment; environment tidak diterapkan pada deployment lama.
5. Uji alur: `/login` → SSO → `/api/auth/callback` → `/api/backend/me` → logout.
6. Periksa log deployment tanpa mencetak token, kode otorisasi, NIK, atau isi dokumen identitas.

Pemeriksaan Vercel pada 14 Desember 2026 menemukan `SSO_REALM_URL` pada Preview/Production dan `DATABASE_URL` hanya pada Production. `SSO_CLIENT_ID` serta `SSO_REDIRECT_URI` kini disimpan sebagai Config; Preview dibatasi ke branch `phase-1-verification`. Nilai realm cocok dengan issuer `satriya`. Tidak ditemukan `BACKEND_URL` atau variabel realm non-ASN bersama. Environment Production `DATABASE_URL` berada pada proyek frontend dan tidak digunakan oleh kode frontend; deployment API Go terpisah masih dibutuhkan. Callback SSO dan Standard Flow client belum dikonfirmasi pada pengelola SSO. Daftar domain proyek tidak menunjukkan domain kustom.

## 7. Checklist sebelum rilis

- [ ] Domain kustom frontend Production ditetapkan; alias Vercel tersedia dan deployment READY.
- [ ] URL backend Preview dan Production tersedia serta memakai HTTPS.
- [ ] Callback SSO terdaftar persis untuk setiap lingkungan; nilai Vercel sudah disiapkan.
- [ ] Client SSO mengaktifkan Standard Flow dan PKCE `S256`.
- [ ] Rahasia hanya tersimpan di environment Vercel/secret manager.
- [ ] CORS backend sesuai kebijakan akses yang disetujui.
- [ ] Cookie sesi memiliki atribut yang benar dan diuji di browser.
- [ ] Log tidak memuat token, kode otorisasi, NIK, atau data identitas sensitif.
