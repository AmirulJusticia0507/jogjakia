
```
├── docs/
│   ├── README.md
│   ├── ARCHITECTURE.md
│   ├── DESIGN.md
│   ├── AGENTS.md
│   ├── SKILLS.md
│   └── TODO.md
├── backend/                  # Golang (Go 1.23+, Fiber/Echo/Chi, sqlc/GORM, Goose)
├── frontend/                 # Next.js 15+ (App Router, TypeScript, Tailwind, Shadcn UI)
└── deploy/                   # Docker Compose, Nginx, CI/CD GitLab
```



# JogjaKIA (Srikandi-KIA Core) — Sistem EMR Kesehatan Ibu & Anak DIY

Platform Electronic Medical Record (EMR) terstandar HL7 FHIR R4 (SATUSEHAT) untuk pencatatan berkelanjutan kesehatan Calon Pengantin (Catin), Ibu Hamil (ANC), Persalinan (INC), Ibu Nifas (PNC), dan Bayi Baru Lahir (Neonatal) di wilayah Daerah Istimewa Yogyakarta[cite: 1, 5].

## Fitur Utama

1. **Otentikasi Hibrida & Verifikasi Berlapis**
   - **ASN Pemprov DIY**: Login via SSO Pemprov DIY (bypass verifikasi identitas, langsung eligible untuk assignment role).
   - **Non-ASN (Citizen / Nakes Swasta / Kader)**: Login via Google OAuth2 $\rightarrow$ pencocokan NIK ke **DTSEN** $\rightarrow$ unggah KTP & No. HP $\rightarrow$ persetujuan verifikator dengan 4 klasifikasi status domisili/kependudukan.
2. **Delegasi Role Hierarkis (RBAC Berjenjang)**
   - `kia.diy` $\rightarrow$ menetapkan `kia.kabkota`
   - `kia.kabkota` $\rightarrow$ menetapkan `kia.faskes`
   - `kia.faskes` $\rightarrow$ menetapkan `kia.nakes`
3. **Clinical Episode of Care Engine (FHIR R4 Aligned)**
   - Pemisahan *General Encounter* (kunjungan biasa) dan *Episode-bound Encounter*[cite: 1, 5].
   - Dukungan 4 siklus utama: **Pre-Conception / Catin**, **ANC (Kehamilan: K1–K8)**, **PNC (Nifas: KF1–KF4)**, dan **Neonatal (Bayi 0–28 hari: KN1–KN3)**[cite: 1, 2, 5].
   - Otomatisasi transisi episode saat persalinan (menutup ANC, membuka PNC ibu & Neonatal bayi secara bersamaan) serta penutupan otomatis H+42 (PNC) dan H+28 (Neonatal).

## Tech Stack

- **Backend**: Go (Golang 1.23+), Clean Architecture, REST API, JWT + OAuth2/OIDC
- **Frontend**: Next.js (App Router), TypeScript, Tailwind CSS, TanStack Query, Zod
- **Database**: PostgreSQL 17 (JSONB untuk ekstensi FHIR Observation, Relational untuk Episode & Audit)
- **Integrasi Eksternal**: SSO DIY, DTSEN API, People-Service (Kependudukan), SATUSEHAT FHIR R4[cite: 1, 5]
