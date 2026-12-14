# Integrasi People-Service untuk JogjaKIA

Dokumen ini merangkum kontrak yang ditemukan dengan membaca `C:\laragon\www\people-service` secara read-only. Repositori People-Service tidak diubah. Rute dan perilaku di bawah mengikuti implementasi/OpenAPI lokal; tetap cocokkan dengan deployment dan grant client sebelum mengaktifkan integrasi.

## API yang tersedia

| Kebutuhan | Implementasi People-Service |
| --- | --- |
| Baca individu dari DTSEN | `GET /individu/:id`, dengan `:id` berupa NIK; response menggabungkan data `anggota_keluarga_core` dan `anggota_keluarga_attribute` |
| Lookup beberapa individu | `POST /individu/lookup`, body `{"nik":["..."]}`, maksimal 1000 NIK; NIK tidak ditemukan dikembalikan dalam `meta.missing` |
| Format respons | Envelope `data`/`meta`; field `data` dipangkas sesuai scope kolom client |
| Content-Type body | Harus tepat `application/vnd.api+json` untuk POST/PUT/PATCH |
| Autentikasi | HMAC-SHA256 per request melalui `X-Client-Id`, `X-Timestamp` (RFC3339), `X-Nonce`, `X-Signature`; signature mencakup method, path+query, SHA-256 body, timestamp, dan nonce |
| Otorisasi | Client perlu approval aktif dan grant endpoint; kolom response dibatasi melalui `client_scope`. Endpoint lookup batch adalah grant-only, bukan endpoint default |
| Audit | Batch lookup mencatat `access_log` per permintaan dan jumlah, bukan NIK yang diminta. Rute detail `GET /individu/:id` meneruskan `:id` ke `key_ref`, sehingga NIK berpotensi tercatat di audit |

Implementasi otentikasi dan pembatasan tersebut terlihat di `internal/middlewares/HmacMiddleware.go`, `internal/middlewares/ScopeMiddleware.go`, `internal/routes/Routes.go`, dan `internal/entities/ClientEndpoint.go`. Skema request/response tersedia di `people-service-openapi.yaml` dan panduan integrasi di README People-Service.

## Batas kontrak untuk Fase 2

- API yang ditemukan adalah layanan akses data DTSEN yang dipartisi per NIK, bukan API lifecycle untuk membuat, mengubah, menggabungkan, atau memisahkan identitas klinis.
- Lookup memerlukan NIK. Ia tidak dapat mencari atau menyelesaikan identitas bayi sementara yang belum memiliki NIK.
- Response menyediakan `id` UUID pada entitas core/attribute, tetapi kontrak yang diperiksa tidak menjanjikan bahwa UUID tersebut merupakan identifier orang permanen lintas rilis ETL atau identifier untuk dipakai sebagai primary key JogjaKIA.
- API tulis individu yang ada mencakup registrasi/koreksi data DTSEN dengan otorisasi tulis khusus; API itu bukan endpoint pemadanan bayi dan tidak boleh dipakai JogjaKIA untuk membuat/mengubah data kependudukan.
- Field tertentu mungkin tidak diterima client bila scope belum diberikan. Nama, NIK, tanggal lahir, dan atribut demografi termasuk data sensitif; minta hanya kolom minimum yang punya dasar akses.
- Batch lookup mengaudit satu baris per permintaan tanpa daftar NIK; ini tidak menjawab individu mana yang pernah diakses. Sebaliknya, rute `GET /individu/:id` mengirim `c.Param("id")` sebagai `key_ref`, yang berarti NIK dapat tercatat di audit. Periksa kebijakan tersebut dan jangan gunakan rute detail untuk integrasi sampai pemilik People-Service memastikan perilaku audit yang berlaku.

## Usulan penggunaan di JogjaKIA

1. Gunakan People-Service hanya untuk pemeriksaan DTSEN yang diminta petugas/pengguna dan diizinkan dasar akses serta scope client.
2. Tempatkan HMAC client di backend JogjaKIA. Jangan pernah kirim secret ke browser, PWA, atau log. Redaksi NIK dan body pada log/proxy tracing.
3. Jika disetujui, pilih `POST /individu/lookup` juga untuk satu NIK agar NIK tidak diletakkan di URL/path. Rute ini memerlukan grant endpoint eksplisit; redaksi body dan `meta.missing` dari log aplikasi, proxy, tracing, serta error report.
4. Petakan hasil ke proses verifikasi JogjaKIA sebagai bukti referensi bertanggal; jangan menjadikan UUID respons sebagai primary key pasien atau menjalankan merge otomatis.
5. Untuk pasien klinis dan bayi tanpa NIK, pertahankan UUID lokal JogjaKIA. Tambahkan identifier People-Service hanya setelah identitas diverifikasi melalui proses resmi; simpan siapa yang memutuskan, kapan, sumber, dan alasan.
6. Jika pencarian tidak ditemukan atau ambigu, lanjutkan jalur peninjauan manual. Jangan membuat klaim penduduk tidak terdaftar hanya dari kegagalan teknis atau scope response yang kosong.

## Prasyarat sebelum integrasi aktif

- Pemilik People-Service menyetujui client JogjaKIA, tujuan pemrosesan, dasar akses, lingkungan/base URL, scope kolom minimum, serta grant `GET /individu/:id` dan/atau `POST /individu/lookup`.
- Kredensial HMAC diterbitkan melalui alur enrollment dan disimpan sebagai secret backend di tiap lingkungan; jangan membaca atau menyalin secret dari file `.env` People-Service.
- Pemilik data menerima batas audit akses per-request atau menyediakan mekanisme audit per individu.
- Pemilik klinis dan pemilik identitas menetapkan cara tinjauan hasil, koreksi, serta hubungan bayi sementara dengan identitas yang diterbitkan kemudian.
- Sebelum produksi, verifikasi perilaku pada endpoint deployment dan data uji resmi; jangan melakukan lookup data penduduk riil sebagai uji konektivitas.

People-Service membuat langkah pemeriksaan DTSEN lebih konkret, tetapi belum menutup kebutuhan kontrak identitas klinis/rekonsiliasi yang tercantum di Fase 2.
