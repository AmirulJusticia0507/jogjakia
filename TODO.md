
# TODO.md — Roadmap Implementasi JogjaKIA

## Phase 1: Foundation, IAM & Citizen Verification

- [ ] Inisialisasi monorepo (`backend` Go + `frontend` Next.js + `docker-compose` PostgreSQL 17).
- [ ] Migrasi DB: `users`, `user_role_assignments`, `wilayah_diy`, `faskes`.
- [ ] Integrasi SSO Pemprov DIY (OIDC) & Google OAuth2.
- [ ] Implementasi endpoint cek NIK ke DTSEN (`FOUND` vs `NOT_FOUND` flow) & upload KTP.
- [ ] Buat dashboard Verifikator untuk approval 4 status (`verified_registered_resident`, dll).
- [ ] Implementasi RBAC Hierarkis (`kia.diy` $\rightarrow$ `kia.kabkota` $\rightarrow$ `kia.faskes` $\rightarrow$ `kia.nakes`).

## Phase 2: Master Subject & Episode Engine

- [ ] Integrasi `people-service` & mekanisme `temp_infant_subject` (bayi tanpa NIK + dukungan kembar)[cite: 1, 4].
- [ ] Implementasi Episode **Catin** (skrining pra-nikah & riwayat imunisasi Td T1–T5)[cite: 3, 5].
- [ ] Implementasi Episode **ANC** (validasi HPHT, HPL otomatis, kalkulator kunjungan K1–K8 + compat K4/K6)[cite: 2, 3].
- [ ] Implementasi transaksi **Persalinan (INC)** yang otomatis menutup ANC dan membuka **PNC** + **Neonatal**[cite: 2, 3].
- [ ] Implementasi Cron Job penutupan otomatis PNC (H+42) dan Neonatal (H+28)[cite: 2].

## Phase 3: Clinical Records, Imunisasi & SATUSEHAT

- [ ] Form dinamis kunjungan ANC (LILA, TFU, DJJ, Triple Eliminasi, TTD), PNC (Vitamin A, KB, Skrining Jiwa), dan Neonatal (SHK, PJB, APGAR)[cite: 3, 4].
- [ ] Modul Imunisasi berbasis kode vaksin KFA & pelaporan KIPI terikat batch imunisasi[cite: 4, 5].
- [ ] Worker asynchronous (Outbox Pattern) untuk pengiriman resource ke SATUSEHAT FHIR R4[cite: 5].
- [ ] Dashboard analitik Dinas Kesehatan DIY & Kab/Kota (indikator K1, K4, K6, K8, cakupan SHK, kematian ibu/bayi)[cite: 2, 4, 5].
