
# SKILLS.md — Domain & Technical Specification

## 1. HL7 FHIR R4 / SATUSEHAT Mapping Skill

- Mapping `episodes_of_care` (ANC, PNC, NEONATAL, CATIN) $\rightarrow$ FHIR `EpisodeOfCare` dengan coding standard Kemenkes[cite: 5].
- Mapping `encounters` $\rightarrow$ FHIR `Encounter` yang mereferensikan `EpisodeOfCare.id` (jika `EPISODE_BOUND`)[cite: 1, 5].
- Mapping pemeriksaan lab (Hb, Triple Eliminasi HIV/Sifilis/HepB, SHK, PJB) $\rightarrow$ FHIR `Observation` dengan kode LOINC/SNOMED[cite: 3, 4, 5].
- Mapping bayi baru lahir $\rightarrow$ FHIR `Patient` (temporary identifier) + `RelatedPerson` (hubungan ibu-anak)[cite: 4, 5].

## 2. Clinical Rules Engine Skill

- **Kalkulasi ANC (Revisi 8 Kunjungan)**:
  - Trimester 1 (0–12 minggu): K1 (wajib dokter + USG)[cite: 2]
  - Trimester 2 (13–27 minggu): K2, K3[cite: 2]
  - Trimester 3 (28 minggu–lahir): K4, K5 (wajib dokter + USG), K6, K7, K8[cite: 2]
  - Tetap menyediakan query agregasi `K4_COMPAT` dan `K6_COMPAT` untuk pelaporan historis SIMKIA[cite: 2].
- **Kalkulasi Nifas (PNC) & Neonatal**:
  - KF1 (6 jam–2 hari), KF2 (3–7 hari), KF3 (8–28 hari), KF4 (29–42 hari)[cite: 4].
  - KN1 (6–48 jam), KN2 (3–7 hari), KN3 (8–28 hari)[cite: 4].
