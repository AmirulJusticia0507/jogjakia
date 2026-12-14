# Realm Keycloak Non-ASN JogjaKIA

Status: **template draf, belum diprovisikan**. Berkas di direktori ini bukan bukti bahwa realm, client, atau pengguna sudah dibuat.

Realm non-ASN harus terpisah dari realm SSO ASN `satriya`. Jangan menambahkan warga atau tenaga kesehatan non-ASN ke realm ASN.

## Berkas

- `jogjakia-realm.json` — contoh realm dan public client OIDC dengan Authorization Code + PKCE `S256`.
- Redirect URI template mengarah ke localhost, alias Preview branch `phase-1-infra`, dan alias Production Vercel yang saat ini terdaftar. Ganti bila alias/domain Vercel berubah sebelum realm diimpor.

## Sebelum import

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
- Registrasi mandiri dan OTP belum tersedia.
- Peran realm, mapper klaim, kebijakan sesi, dan MFA verifikator belum final.
- Penyimpanan dokumen KTP dan kontrak DTSEN dibahas di [`../identity-contract.md`](../identity-contract.md).

## Checklist

- [ ] Domain dan callback per lingkungan disetujui.
- [ ] Domain dan callback pada template diverifikasi terhadap domain yang disetujui.
- [ ] TLS dan database persisten aktif.
- [ ] Kebijakan registrasi/MFA ditetapkan.
- [ ] Discovery OIDC dapat diakses.
- [ ] Login uji berhasil dengan PKCE.
- [ ] Rahasia dan kata sandi tidak masuk repositori.
