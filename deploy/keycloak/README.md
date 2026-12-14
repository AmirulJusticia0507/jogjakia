# Realm Keycloak Non-ASN JogjaKIA

Status: **template draf untuk provisioning produksi, dengan instance lokal yang sudah diverifikasi**. Realm `jogjakia` berhasil diimpor ke Keycloak 26.5.7 lokal melalui profil Compose `keycloak`; discovery, Authorization Code + PKCE, dan pertukaran sesi non-ASN sudah diuji. Berkas di direktori ini belum diterapkan pada lingkungan bersama dan bukan bukti bahwa domain, TLS, database, atau kebijakan produksi sudah siap.

Realm non-ASN harus terpisah dari realm SSO ASN `satriya`. Jangan menambahkan warga atau tenaga kesehatan non-ASN ke realm ASN.

## Berkas

- `jogjakia-realm.json` — realm dan public client OIDC dengan Authorization Code + PKCE `S256`.
- Redirect URI template masih memuat localhost, alias Preview `phase-1-infra`, dan alias Production pendek `jogjakia-amirulputra0507-9703s-projects.vercel.app`. Alias branch `phase-1-verification` dan URL publik `frontend-murex-three-60.vercel.app` belum ada di template. Ganti seluruh origin sebelum import; jangan menganggap URI di template sebagai domain final.

Audit Vercel 14 Desember 2026 menemukan 0 domain kustom. Alias branch `main`, `phase-1-verification`, dan `phase-1-infra` mengembalikan `302` ke `vercel.com/sso-api` (Vercel Deployment Protection), sedangkan `https://frontend-murex-three-60.vercel.app` mengembalikan `200`. Origin callback yang terlindungi tidak dapat dipakai untuk login OAuth karena browser akan berhenti di login Vercel.

Nilai callback ASN yang tersimpan di Vercel saat ini menunjuk `phase-1-veri` (Preview) dan `git-main` (Production), sedangkan template non-ASN masih memakai `phase-1-infra` dan alias Production pendek. Keduanya harus diselaraskan dengan origin final sebelum import; jangan mengimpor template apa adanya.

## Pengembangan lokal

Dari root repositori:

```powershell
$env:POSTGRES_PASSWORD = "change-me-for-local-development"
$env:KEYCLOAK_ADMIN_PASSWORD = "change-me-for-local-keycloak"
docker compose --profile keycloak up -d keycloak
```

Issuer lokal adalah `http://localhost:8182/realms/jogjakia`. Verifikasi:

```powershell
curl.exe http://localhost:8182/realms/jogjakia/.well-known/openid-configuration
```

Jalankan backend dengan `NON_ASN_SSO_REALM_URL=http://localhost:8182/realms/jogjakia` dan `NON_ASN_SSO_CLIENT_ID=jogjakia-web`, lalu frontend dengan `NON_ASN_SSO_*` yang sama serta `NON_ASN_SSO_REDIRECT_URI=http://localhost:3000/api/auth/callback`.

Pengguna uji lokal dibuat melalui Admin REST atau konsol admin. **Jangan menyimpan kata sandi uji di repositori.** Buat pengguna baru per mesin pengembang, lalu masuk melalui `/api/auth/login?provider=non-asn`. Akun akan dibuat sebagai `NON_ASN` berstatus `unverified` dan diarahkan ke `/verifikasi`. Data realm lokal berada di volume Docker `keycloak_data`; hapus volume untuk mengulang import.

## Sebelum import ke lingkungan bersama

Client harus menyediakan klaim `sub` dan `name` di UserInfo; `email` opsional. Backend mencocokkan `aud` atau `azp` dengan client ID.

1. Tetapkan domain frontend, URL backend, dan callback per lingkungan (lihat [`../environments.md`](../environments.md)).
2. Siapkan Keycloak dengan TLS, database khusus, backup, dan secret admin di luar repositori.
3. Verifikasi host pada `redirectUris`, `webOrigins`, dan `post.logout.redirect.uris` terhadap domain resmi yang dipilih.
4. Konfirmasi kebijakan registrasi, verifikasi email/telepon, MFA untuk verifikator, dan pemulihan akun.
5. Pastikan client tidak mengaktifkan implicit flow atau direct access grant.

## Import melalui kcadm

```bash
kcadm.sh config credentials \
  --server https://<keycloak-host>/ \
  --realm master \
  --user <admin>

kcadm.sh create realms -f jogjakia-realm.json
```

Alternatif: gunakan **Import realm** pada admin console Keycloak.

## Setelah import

1. Buat pengguna awal secara manual atau melalui alur yang disetujui; jangan menyimpan kata sandi contoh di repositori.
2. Tetapkan peran aplikasi melalui layanan RBAC JogjaKIA, bukan melalui klaim realm yang belum disepakati.
3. Verifikasi discovery:

   ```bash
   curl https://<keycloak-host>/realms/jogjakia/.well-known/openid-configuration
   ```

4. Uji Authorization Code + PKCE dengan callback yang terdaftar.
5. Catat issuer, client ID, dan callback pada environment frontend/backend.

## Belum ditetapkan

- Klaim NIP tidak relevan untuk non-ASN; klaim identitas minimum masih perlu disepakati.
- Registrasi mandiri, verifikasi email, OTP telepon, dan pemulihan akun belum tersedia. Usulan kebijakan ada di [`../identity-contract.md`](../identity-contract.md) bagian 2.1.1.
- Peran realm, mapper klaim, kebijakan sesi, dan MFA verifikator belum final.
- SMTP untuk verifikasi email dan gateway SMS untuk OTP belum tersedia.
- Penyimpanan dokumen KTP dan kontrak DTSEN dibahas di [`../identity-contract.md`](../identity-contract.md).

## Checklist

- [x] Discovery OIDC dapat diakses pada instance lokal.
- [x] Login uji berhasil dengan PKCE pada instance lokal.
- [x] Rahasia dan kata sandi uji tidak masuk repositori.
- [ ] Domain dan callback per lingkungan bersama disetujui.
- [ ] Domain dan callback pada template diverifikasi terhadap domain yang disetujui.
- [ ] Origin callback tidak terlindungi Vercel Deployment Protection.
- [ ] TLS dan database persisten aktif di lingkungan bersama.
- [ ] Registrasi, verifikasi email, OTP, MFA, dan pemulihan akun ditetapkan.
- [ ] SMTP dan gateway SMS tersedia bila kebijakan memerlukannya.
- [ ] Subject admin awal dan prosedur bootstrap disetujui.
