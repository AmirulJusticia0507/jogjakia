# JogjaKIA (Srikandi-KIA Core)

Sistem rekam medis elektronik (EMR) untuk pencatatan berkelanjutan kesehatan ibu dan anak di Daerah Istimewa Yogyakarta (DIY). Rancangan ini mencakup layanan calon pengantin (Catin), kehamilan (ANC), persalinan (INC), masa nifas (PNC), dan neonatal, dengan integrasi HL7 FHIR R4 untuk SATUSEHAT.

> **Status dokumen:** dokumen ini menjelaskan rancangan sistem. Rincian integrasi eksternal, aturan klinis, serta skema data perlu divalidasi terhadap spesifikasi resmi sebelum implementasi.

## Dokumentasi

- [Arsitektur sistem](ARCHITECTURE.md)
- [Desain data dan domain](DESIGN.md)
- [Aturan rekayasa dan invariant domain](AGENTS.md)
- [Spesifikasi integrasi dan aturan klinis](SKILLS.md)
- [Roadmap implementasi](TODO.md)

## Fitur utama

### Autentikasi dan verifikasi

- ASN Pemerintah DIY masuk melalui SSO/OIDC.
- Pengguna non-ASN masuk melalui Google OAuth2, lalu mengajukan verifikasi identitas melalui pemeriksaan NIK, DTSEN, dokumen KTP, dan nomor telepon.
- Verifikator menetapkan status kependudukan dan kecocokan DTSEN.

### Penetapan peran berjenjang

- `kia.diy` menetapkan `kia.kabkota`.
- `kia.kabkota` menetapkan `kia.faskes` pada wilayahnya.
- `kia.faskes` menetapkan `kia.nakes` pada fasilitasnya.

### Episode layanan klinis

Sistem membedakan kunjungan reguler dari kunjungan yang terikat episode. Siklus layanan yang dirancang meliputi Catin, ANC (K1–K8), PNC (KF1–KF4), dan Neonatal (KN1–KN3). Kunjungan episode dihitung oleh backend berdasarkan tanggal klinis terkait. Transisi persalinan dirancang untuk menutup ANC serta membuka episode PNC dan Neonatal secara atomik.

## Teknologi yang direncanakan

- **Backend:** Go 1.23+, REST API, Clean Architecture, JWT, dan OAuth2/OIDC.
- **Frontend:** Next.js App Router, TypeScript, Tailwind CSS, TanStack Query, dan Zod.
- **Database:** PostgreSQL 17, dengan JSONB untuk data ekstensi terstruktur dan tabel relasional untuk episode serta audit.
- **Integrasi:** SSO DIY, DTSEN, People-Service, object storage, dan SATUSEHAT FHIR R4.

## Struktur repositori

```text
.
├── readme.md
├── ARCHITECTURE.md
├── DESIGN.md
├── AGENTS.md
├── SKILLS.md
├── TODO.md
├── backend/     # layanan Go
├── frontend/    # aplikasi Next.js
└── deploy/      # konfigurasi deployment
```
