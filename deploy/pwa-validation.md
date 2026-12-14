# Validasi PWA

Status: hasil pengujian 14 Desember 2026 pada Chromium. Validasi perangkat fisik dan browser non-Chromium belum dilakukan.

## 1. Lingkup dan metode

Pengujian dijalankan dengan browser sungguhan (Chromium yang dipin oleh runner browser), bukan pembacaan kode. Skrip `deploy/pwa-check.mjs` menggerakkan browser dan mengembalikan laporan JSON. Offline disimulasikan dengan memutus koneksi konteks browser, lalu menavigasi ke halaman baru.

Yang diuji:

1. Manifest dideklarasikan, dapat diambil, dan berbentuk dapat dipasang.
2. Setiap ikon yang dideklarasikan benar-benar dimuat sebagai gambar.
3. Service worker mendaftar, aktif, dan mengendalikan halaman.
4. Navigasi saat offline jatuh ke halaman offline yang di-cache.
5. Tidak ada route `/api`, `/auth`, atau login yang tersimpan di Cache Storage.
6. Tidak ada overflow horizontal pada lebar ponsel/tablet umum.

Perintah:

```powershell
node <browser-automation>/browser.mjs http://localhost:3000 --script deploy/pwa-check.mjs
node <browser-automation>/browser.mjs https://frontend-murex-three-60.vercel.app --script deploy/pwa-check.mjs
```

## 2. Hasil

| Pemeriksaan | Lokal `localhost:3000` | Production `frontend-murex-three-60.vercel.app` |
| --- | --- | --- |
| Manifest | Lulus | Lulus |
| Ikon | Lulus | Lulus |
| Service worker | Lulus | Lulus |
| Fallback offline | Lulus | Lulus |
| Cache data sensitif | Lulus | Lulus |
| Layout responsif | Lulus | Lulus |
| **Total** | **6/6** | **6/6** |

Bukti rinci:

- Manifest: `application/manifest+json`, `display=standalone`, `start_url=/`, `name`/`short_name` terisi, ikon `192x192:any`, `512x512:any`, dan `512x512:maskable` semuanya `200` dengan tipe `image/*`.
- Service worker: `scope` sesuai origin, status `activated`, dan `navigator.serviceWorker.controller` benar setelah muat ulang kedua.
- Offline: judul halaman menjadi `JogjaKIA — Sedang offline` dengan pesan yang meminta menyambungkan kembali perangkat; tidak ada data pasien yang ditampilkan.
- Cache: hanya `jogjakia-shell-v1`; tidak ada path `/api/`, `/auth/`, atau login di Cache Storage.
- Responsif: lebar 360, 375, 390, dan 768 px tanpa overflow (`scrollWidth == clientWidth`) dan konten tetap ter-render.

## 3. Yang belum divalidasi

Pengujian ini membuktikan perilaku di Chromium headless dengan emulasi viewport, bukan pada perangkat nyata. Hal berikut masih perlu diuji pada perangkat dan browser target sebelum rilis:

- Pemasangan nyata: "Add to Home Screen" di iOS Safari dan pembuatan WebAPK di Android Chrome.
- Perilaku offline di iOS Safari, yang memiliki kebijakan cache dan service worker berbeda.
- Browser non-Chromium (Firefox, Safari desktop) bila masuk matriks dukungan.
- Tampilan dan orientasi pada perangkat fisik, termasuk notch/area aman dan mode gelap.
- Pembaruan service worker saat rilis versi baru pada klien yang sudah memasang PWA.

Matriks perangkat/browser target belum ditetapkan pemilik layanan, sehingga butir TODO "Validasi pengalaman PWA pada perangkat dan browser target" belum dapat ditutup sepenuhnya.
