# Spesifikasi Domain dan Integrasi

Dokumen ini merangkum kebutuhan pemetaan dan aturan domain yang direncanakan. Kode klinis, terminologi, dan kontrak SATUSEHAT harus diverifikasi terhadap spesifikasi resmi yang berlaku sebelum digunakan.

## 1. Pemetaan HL7 FHIR R4 / SATUSEHAT

- Episode `CATIN`, `ANC`, `PNC`, dan `NEONATAL` dipetakan ke resource FHIR `EpisodeOfCare` dengan sistem dan kode terminologi yang disetujui.
- Encounter yang terikat episode dipetakan ke FHIR `Encounter` dengan referensi ke `EpisodeOfCare` terkait.
- Hasil pemeriksaan seperti Hb, skrining HIV/sifilis/hepatitis B, SHK, dan PJB dapat dipetakan ke `Observation` menggunakan terminologi yang berlaku, misalnya LOINC atau SNOMED CT bila sesuai.
- Bayi sementara dipetakan ke identitas `Patient` yang sesuai dengan kontrak integrasi serta relasi ibu-anak melalui resource FHIR yang ditetapkan. Penggunaan identifier sementara dan `RelatedPerson` harus dikonfirmasi terhadap profil SATUSEHAT.
- Pengiriman dilakukan melalui outbox agar kegagalan integrasi dapat dicoba ulang tanpa menghilangkan catatan lokal.

## 2. Aturan kalkulasi episode klinis

### ANC — standar enam kontak dan kode tambahan proyek

Pedoman Kementerian Kesehatan yang ditelaah menetapkan pelayanan minimal enam kali: 1 kali trimester 1 (0–12 minggu), 2 kali trimester 2 (>12–24 minggu), dan 3 kali trimester 3 (>24 minggu sampai persalinan). Kunjungan dokter minimal 2 kali, pada trimester 1 dan trimester 3. Karena spesifikasi JogjaKIA juga meminta kode sampai K8, backend memetakan enam kontak standar menjadi K1–K6; K7–K8 hanya diberikan untuk kunjungan trimester 3 tambahan yang mencantumkan alasan. K7–K8 adalah perluasan pencatatan JogjaKIA, bukan jumlah minimal nasional.

Implementasi memakai hari gestasi dari HPHT: hari 0–84 untuk K1, hari 85–168 untuk K2/K3, dan hari 169 hingga persalinan untuk K4–K6. Satu kode hanya diberikan sekali dalam episode; kunjungan tambahan pada trimester 3 perlu alasan. Tanggal HPHT yang dikoreksi, keterlambatan kunjungan, duplikasi historis, dan penetapan dokter pada K5 belum memiliki alur peninjauan/validasi dan masih perlu disahkan pemilik klinis.

Kode historis K4/K6 perlu definisi data lama sebelum agregasi kompatibilitas dibuat; kode sumber tidak boleh diubah oleh agregasi.

### PNC dan Neonatal

Rancangan interval kunjungan:

- **PNC:** KF1 (6 jam–2 hari), KF2 (3–7 hari), KF3 (8–28 hari), KF4 (29–42 hari).
- **Neonatal:** KN1 (6–48 jam), KN2 (3–7 hari), KN3 (8–28 hari).

Kode kunjungan dihitung backend berdasarkan waktu lahir dan tanggal/waktu kunjungan dalam zona `Asia/Jakarta`. Implementasi KF1 menggunakan batas minimum 6 jam dan maksimum 48 jam; KF2–KF4 dan KN2–KN3 memakai umur hari sesuai rentang di atas, sedangkan KN1 memakai rentang 6–48 jam. Kunjungan di antara interval atau di luar jendela menerima encounter tanpa kode episode otomatis.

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

## 5. Sumber resmi yang ditelaah (14 Desember 2026)

- [Permenkes No. 21 Tahun 2021, Pelayanan Kesehatan Masa Sebelum Hamil, Masa Hamil, Persalinan, dan Masa Sesudah Melahirkan](https://jdih.kemkes.go.id/storage/documents/pdfs/2021permenkes021.pdf) — distribusi ANC K1–K6, kebutuhan dokter, dan skrining status tetanus.
- [Pedoman Puskesmas Klaster 2, Kemenkes](https://renbut.kemkes.go.id/regulasi/Pedoman%20Puskesmas%20Klaster%202.pdf) — ANC, KF, KN, dan imunisasi tetanus ibu hamil.
- [Pedoman Puskesmas Klaster 3, Kemenkes](https://renbut.kemkes.go.id/regulasi/Pedoman%20Puskesmas%20Klaster%203.pdf) — pemeriksaan Catin, privasi hasil, dan penilaian status tetanus.
- [Kepmenkes No. 84 Tahun 2026, Kemenkes](https://kesprimkom.kemkes.go.id/assets/uploads/contents/others/2026kepmenkes084.pdf) — pemeriksaan Catin dan tindak lanjut status imunisasi tetanus pada program CKG.
- [Terminologi imunisasi SATUSEHAT](https://satusehat.kemkes.go.id/platform/docs/id/terminology/lampiran-terminologi/imunisasi-new) — referensi kode KFA produk Td yang ditanam di migrasi JogjaKIA.

Jadwal imunisasi Td individual tetap harus ditentukan dari status T dan riwayat dosis; sistem tidak boleh menyimpulkan dosis hanya dari status calon pengantin.
