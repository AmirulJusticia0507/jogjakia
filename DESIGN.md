
---

### 5. `DESIGN.md`

```markdown
# Database Schema & Domain Design — JogjaKIA

## 1. Skema Tabel Utama (PostgreSQL)

### A. IAM, Verifikasi & Hierarki Role
- `users`: `id (UUID)`, `email`, `user_type (ASN_DIY | CITIZEN)`, `sso_nip`, `google_sub`, `nik`, `full_name`, `phone_number`, `dtsen_found (BOOLEAN)`, `dtsen_payload (JSONB)`, `ktp_file_url`, `verification_status`, `verified_by`, `verified_at`, `created_at`.
- `user_role_assignments`: `id (UUID)`, `user_id`, `role_code (kia.diy | kia.kabkota | kia.faskes | kia.nakes)`, `scope_type (PROVINCE | KABKOTA | FASKES)`, `scope_id (VARCHAR)`, `assigned_by`, `is_active`, `created_at`.
  - *Constraint*: `assigned_by` wajib memiliki role satu tingkat di atas `role_code` pada wilayah induk yang sesuai.

### B. Subject & Episode of Care
- `subjects`: `id (UUID)`, `people_service_ref_id`, `nik (NULLABLE untuk bayi baru lahir)`, `is_temporary_infant (BOOLEAN)`, `mother_subject_id (NULLABLE)`, `birth_order (INT)`, `full_name`, `birth_date`, `sex`[cite: 1, 4].
- `episodes_of_care`: `id (UUID)`, `subject_id`, `parent_episode_id (NULLABLE, misal PNC/Neonatal merujuk ke ANC)`, `episode_type (CATIN | ANC | PNC | NEONATAL)`, `status (ACTIVE | FINISHED | CANCELLED)`, `closure_reason (DELIVERY | ABORTUS | MATERNAL_DEATH | INFANT_DEATH | MOVED | AUTO_EXPIRED)`, `start_date`, `expected_end_date`, `actual_end_date`, `clinical_baseline (JSONB: HPHT, HPL, GPA, BB_awal, TB, IMT, status_Td)`[cite: 1, 2, 3].

### C. Kunjungan (Encounter) & Kejadian Klinis
- `encounters`: `id (UUID)`, `subject_id`, `episode_id (NULLABLE)`, `faskes_id`, `nakes_user_id`, `visit_date`, `encounter_category (REGULAR | EPISODE_BOUND)`, `auto_visit_code (K1..K8 | KF1..KF4 | KN1..KN3 | DELIVERY | NULL)`, `vital_signs (JSONB)`, `clinical_notes`[cite: 1, 2, 3, 4].
- `immunizations`: `id (UUID)`, `subject_id`, `encounter_id`, `vaccine_kfa_code`, `dose_number`, `batch_number`, `administered_date`, `faskes_id`[cite: 4, 5].
- `kipi_events`: `id (UUID)`, `immunization_id` *(wajib terikat 1 imunisasi)*, `encounter_id`, `symptoms (JSONB)`, `severity`, `onset_date`[cite: 4].
- `satusehat_outbox`: `id (UUID)`, `resource_type (EpisodeOfCare | Encounter | Observation | Immunization | RelatedPerson)`, `local_entity_id`, `fhir_payload (JSONB)`, `sync_status`, `retry_count`[cite: 5].

## 2. Desain UX / UI Frontend (Next.js)
1. **Onboarding & Gatekeeper Screen**:
   - Jika `verification_status == UNVERIFIED`: Tampilkan stepper 2 langkah (Step 1: Cek NIK DTSEN $\rightarrow$ Step 2: Konfirmasi Data/Isi Form Manual + Upload KTP & HP).
   - Jika `PENDING_VERIFICATION`: Tampilkan status antrean verifikasi.
2. **Workspace Nakes (Clinical Timeline View)**:
   - Kartu pasien menampilkan **Pita Siklus Hidup (Lifecycle Ribbon)**: `Catin` $\rightarrow$ `ANC (K1–K8)` $\rightarrow$ `Persalinan` $\rightarrow$ `PNC (KF1–KF4)` & `Neonatal (KN1–KN3)`.
   - Indikator progres kunjungan wajib (misal: K1 Trimester 1 [USG Dokter], K5 Trimester 3 [USG Dokter], SHK 48–72 jam, HbO < 24 jam) ditampilkan sebagai *smart checklist* non-blocking agar tidak menghambat pencatatan kondisi darurat di lapangan[cite: 2, 4].
```
