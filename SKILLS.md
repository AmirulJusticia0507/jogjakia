# Spesifikasi Domain dan Integrasi

Dokumen ini merangkum kebutuhan pemetaan dan aturan domain yang direncanakan. Kode klinis, terminologi, dan kontrak SATUSEHAT harus diverifikasi terhadap spesifikasi resmi yang berlaku sebelum digunakan.

## 1. Pemetaan HL7 FHIR R4 / SATUSEHAT

- Episode `CATIN`, `ANC`, `PNC`, dan `NEONATAL` dipetakan ke resource FHIR `EpisodeOfCare` dengan sistem dan kode terminologi yang disetujui.
- Encounter yang terikat episode dipetakan ke FHIR `Encounter` dengan referensi ke `EpisodeOfCare` terkait.
- Hasil pemeriksaan seperti Hb, skrining HIV/sifilis/hepatitis B, SHK, dan PJB dapat dipetakan ke `Observation` menggunakan terminologi yang berlaku, misalnya LOINC atau SNOMED CT bila sesuai.
- Bayi sementara dipetakan ke identitas `Patient` yang sesuai dengan kontrak integrasi serta relasi ibu-anak melalui resource FHIR yang ditetapkan. Penggunaan identifier sementara dan `RelatedPerson` harus dikonfirmasi terhadap profil SATUSEHAT.
- Pengiriman dilakukan melalui outbox agar kegagalan integrasi dapat dicoba ulang tanpa menghilangkan catatan lokal.

## 2. Aturan kalkulasi episode klinis

### ANC — delapan kunjungan

Rancangan distribusi kunjungan:

- Trimester 1 (0–12 minggu): K1, dengan pemeriksaan dokter dan USG sesuai ketentuan klinis.
- Trimester 2 (13–27 minggu): K2 dan K3.
- Trimester 3 (28 minggu hingga persalinan): K4–K8; pemeriksaan dokter dan USG direncanakan pada K5.

> Kode K1–K8 dihitung backend secara deterministik berdasarkan HPHT dan tanggal kunjungan. Aturan batas minggu, koreksi HPHT, kunjungan terlambat, dan kunjungan berulang harus dirinci bersama pemilik klinis. Jika laporan historis memerlukannya, sediakan agregasi kompatibilitas K4 dan K6 tanpa mengubah kode klinis sumber.

### PNC dan Neonatal

Rancangan interval kunjungan:

- **PNC:** KF1 (6 jam–2 hari), KF2 (3–7 hari), KF3 (8–28 hari), KF4 (29–42 hari).
- **Neonatal:** KN1 (6–48 jam), KN2 (3–7 hari), KN3 (8–28 hari).

Kode kunjungan dihitung backend berdasarkan waktu lahir dan tanggal/waktu kunjungan. Zona waktu dan batas interval harus didefinisikan konsisten.

## 3. Integritas domain

- Backend menjadi sumber penentuan kode kunjungan; frontend tidak mengirim kode K/KF/KN sebagai input bebas.
- Catatan KIPI wajib memiliki foreign key `immunization_id` yang valid.
- Penutupan episode ANC karena persalinan serta pembukaan episode PNC dan Neonatal harus dilakukan dalam satu transaksi database.
- Aturan akses dan kelayakan penetapan peran dirinci di [AGENTS.md](AGENTS.md).

## 4. Hal yang perlu divalidasi

- Versi profil FHIR/SATUSEHAT dan terminologi yang diwajibkan untuk tiap resource.
- Aturan klinis resmi untuk jadwal ANC, PNC, Neonatal, serta layanan wajib.
- Penanganan lahir mati, kehilangan kehamilan, kematian ibu/bayi, dan perpindahan fasilitas.
- Ketentuan privasi, persetujuan, dan batas akses terhadap identitas maupun data klinis.
