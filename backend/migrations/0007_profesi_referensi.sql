-- Referensi profesi tenaga kesehatan yang dipublikasikan endpoint healthcare-be /profesi.
CREATE TABLE ref_profesi (
    kode     text PRIMARY KEY,
    nama     text NOT NULL,
    kelompok text NOT NULL,
    urutan   integer NOT NULL,
    aktif    boolean NOT NULL DEFAULT true
);

INSERT INTO ref_profesi (kode, nama, kelompok, urutan, aktif) VALUES
    ('bidan', 'Bidan', 'Tenaga kebidanan', 10, true),
    ('dokter', 'Dokter', 'Tenaga medis', 20, true),
    ('dokter_sp_og', 'Dokter Spesialis Obstetri dan Ginekologi', 'Tenaga medis', 21, true),
    ('dokter_sp_a', 'Dokter Spesialis Anak', 'Tenaga medis', 22, true),
    ('dokter_spesialis', 'Dokter Spesialis Lain', 'Tenaga medis', 23, true),
    ('dokter_gigi', 'Dokter Gigi', 'Tenaga medis', 24, true),
    ('perawat', 'Perawat', 'Tenaga keperawatan', 30, true),
    ('nutrisionis', 'Nutrisionis / Dietisien', 'Tenaga gizi', 40, true),
    ('atlm', 'Ahli Teknologi Laboratorium Medik', 'Tenaga keteknisian medis', 50, true),
    ('apoteker', 'Apoteker', 'Tenaga kefarmasian', 60, true),
    ('tenaga_teknis_farmasi', 'Tenaga Vokasi Farmasi', 'Tenaga kefarmasian', 61, true),
    ('kesmas', 'Tenaga Kesehatan Masyarakat', 'Tenaga kesehatan masyarakat', 70, true),
    ('psikolog_klinis', 'Psikolog Klinis', 'Tenaga psikologi klinis', 80, true),
    ('lainnya', 'Tenaga Kesehatan Lain', 'Lainnya', 99, true);
