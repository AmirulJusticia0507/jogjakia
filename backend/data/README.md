# Snapshot kode wilayah Indonesia

`wilayah-indonesia.csv` adalah normalisasi dari mirror komunitas [cahyadsn/wilayah](https://github.com/cahyadsn/wilayah), file sumber [`db/wilayah.sql`](https://raw.githubusercontent.com/cahyadsn/wilayah/master/db/wilayah.sql). Dataset merujuk Kepmendagri No. 300.2.2-2138 Tahun 2025 sebagaimana diubah dengan Kepmendagri No. 300.2.2-2430 Tahun 2025. Header sumber menyebut pembaruan terakhir 13 Februari 2026. Lisensi/atribusi upstream ada di [`LICENSE.wilayah`](LICENSE.wilayah).

Normalisasi menghapus titik dari kode Kemendagri, membentuk `parent_kode` dari segmen kode, dan membiarkan `kode_bps` kosong karena snapshot ini bukan pemetaan kode BPS. SHA-256 snapshot: `0fa2e2704d945468c3085dcaa1f3464fac1822d8c9aa1baf199544adc47b063b`.

Jumlah baris snapshot: 38 provinsi, 514 kabupaten/kota, 7.285 kecamatan, dan 83.762 desa/kelurahan. Tinjau dan verifikasi rilis terbaru dari Kemendagri sebelum mengganti snapshot ini.
