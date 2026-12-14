# JogjaKIA (Srikandi-KIA Core)

Sistem rekam medis elektronik (EMR) untuk pencatatan berkelanjutan kesehatan ibu dan anak di Daerah Istimewa Yogyakarta (DIY). Rancangan ini mencakup layanan calon pengantin (Catin), kehamilan (ANC), persalinan (INC), masa nifas (PNC), dan neonatal, dengan integrasi HL7 FHIR R4 untuk SATUSEHAT.

> **Status dokumen:** dokumen ini menjelaskan rancangan sistem. Rincian integrasi eksternal, aturan klinis, serta skema data perlu divalidasi terhadap spesifikasi resmi sebelum implementasi.

## Dokumentasi

- [Arsitektur sistem](ARCHITECTURE.md)
- [Desain data dan domain](DESIGN.md)
- [Aturan rekayasa dan invariant domain](AGENTS.md)
- [Spesifikasi integrasi dan aturan klinis](SKILLS.md)
- [Konfigurasi lingkungan](deploy/environments.md)
- [Kontrak identitas dan verifikasi](deploy/identity-contract.md)
- [Roadmap implementasi](TODO.md)

## Fitur utama

### Autentikasi dan verifikasi

- ASN Pemerintah DIY masuk melalui SSO/OIDC Pemprov DIY (realm `satriya`).
- Pengguna non-ASN akan memakai realm Keycloak JogjaKIA yang dikelola terpisah; realm ini belum diprovisikan. Verifikasi identitas melalui NIK, DTSEN, dokumen KTP, dan nomor telepon tetap dilakukan sebagai proses tersendiri.
- Verifikator menetapkan status kependudukan dan kecocokan DTSEN.
- Form pengajuan verifikasi menyediakan autocomplete domisili provinsi sampai desa/kelurahan. Pengguna dapat memilih manual atau memakai lokasi perangkat untuk saran reverse-geocoding; koordinat tidak disimpan, sedangkan desa/kelurahan yang dipilih bersifat opsional dan hanya menjadi konteks verifikator.

### Penetapan peran berjenjang

- `kia.diy` menetapkan `kia.kabkota`.
- `kia.kabkota` menetapkan `kia.faskes` pada wilayahnya.
- `kia.faskes` menetapkan `kia.nakes` pada fasilitasnya.

### Episode layanan klinis

Sistem membedakan kunjungan reguler dari kunjungan yang terikat episode. Siklus layanan yang dirancang meliputi Catin, ANC (K1–K8), PNC (KF1–KF4), dan Neonatal (KN1–KN3). Kunjungan episode dihitung oleh backend berdasarkan tanggal klinis terkait. Transisi persalinan dirancang untuk menutup ANC serta membuka episode PNC dan Neonatal secara atomik.

## Teknologi yang direncanakan

- **Backend:** Go 1.23+, REST API, Clean Architecture, JWT, dan OAuth2/OIDC.
- **Frontend:** Next.js App Router sebagai Progressive Web App (PWA), TypeScript, Tailwind CSS, TanStack Query, dan Zod.
- **Database:** PostgreSQL 17, dengan JSONB untuk data ekstensi terstruktur dan tabel relasional untuk episode serta audit.
- **Deployment frontend:** Vercel.
- **Integrasi:** SSO DIY, DTSEN, People-Service, object storage, dan SATUSEHAT FHIR R4.

Rancangan PWA mencakup manifest, ikon aplikasi, pengalaman instalasi, dan strategi cache yang aman untuk data kesehatan. Jalur ASN menggunakan redirect OIDC dengan PKCE; autentikasi dan token exchange berjalan di server, sedangkan sesi disimpan sebagai cookie HttpOnly. Deployment Vercel mencakup konfigurasi environment per lingkungan serta domain dan callback autentikasi. Rincian operasional ada di [arsitektur sistem](ARCHITECTURE.md#6-pwa-dan-deployment-vercel).

**Deployment `main`:** [JogjaKIA di Vercel](https://jogjakia-git-main-amirulputra0507-9703s-projects.vercel.app). Login SSO menunggu environment Vercel, backend API, dan callback yang didaftarkan pada SSO.

## Struktur repositori

```text
.
├── backend/     # layanan API Go
├── frontend/    # aplikasi Next.js PWA
├── deploy/      # panduan deployment layanan pendukung
├── docker-compose.yml
├── frontend/vercel.json
├── readme.md
├── ARCHITECTURE.md
├── DESIGN.md
├── AGENTS.md
├── SKILLS.md
└── TODO.md
```
