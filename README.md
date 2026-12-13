# GeoTemu

**Peta akses jalan ke posko dan titik penyaluran bantuan sebelum, saat, dan sesudah bencana geologi.**
Karya untuk MAGMA API Hackathon 2026 (PVMBG, Badan Geologi, Kementerian ESDM).

> GeoTemu **bukan** kanal peringatan resmi PVMBG. Status dan rekomendasi bahaya ditampilkan apa adanya dari
> **MAGMA Indonesia, PVMBG** lengkap dengan waktu pembaruannya. Rujuk <https://magma.esdm.go.id> untuk informasi
> dan peringatan resmi.

## Akses cepat untuk juri

| Kebutuhan | Lokasi |
|---|---|
| Aplikasi yang berjalan (demo) | <https://geotemu.my.id> |
| Kode sumber | <https://github.com/HandaruAs/GeoTemu> |
| Akun demo | bagian [Akun demo](#akun-demo) di bawah |

Peran **Masyarakat** tidak perlu login: buka tautan demo, pilih area (Raung atau Semeru). Untuk melihat peran Koordinator
dan Relawan, pakai akun demo.

## Letak bahan pengumpulan

| Bahan yang diminta panitia | Letaknya |
|---|---|
| Kode sumber (lengkap, bisa dijalankan dan dibangun) | `backend/` (Go), `frontend/` (React), `ml/` (Python, riset opsional) |
| Aplikasi yang dapat didemonstrasikan | <https://geotemu.my.id> |
| Dokumentasi singkat aplikasi | berkas ini (`README.md`) |
| Video demonstrasi | tautan di tabel "Akses cepat untuk juri" |
| Daftar komponen, versi, sumber, lisensi | bagian [Komponen dan lisensi](#komponen-dan-lisensi) |
| Hasil pemindaian kerentanan dependensi | bagian [Keamanan](#keamanan) |
| Berkas contoh konfigurasi | `.env.example` dan `frontend/.env.example` |
| Skema database | `backend/migrations/` |
| Salinan respons MAGMA untuk cadangan (berlabel stale) | `backend/data/snapshots/` |
| Analisis paparan bahaya (metode) | `frontend/docs/analisis-paparan.md` |
| Penggunaan asisten AI | bagian [Penggunaan asisten AI](#penggunaan-asisten-ai) |

## Deskripsi

**GeoTemu** mempertemukan warga, relawan, dan koordinator posko pada satu peta akses jalan di kawasan gunung api
(Raung dan Semeru). Aplikasi menampilkan status aktivitas resmi MAGMA, posko, jalur akses, serta titik jalan rusak
yang sudah diverifikasi koordinator.

### Masalah yang diselesaikan

Saat bencana geologi, informasi jalan mana yang masih bisa dilalui tersebar di grup pesan dan laporan lisan. Posko dan
relawan sulit memastikan jalur menuju lokasi penyaluran bantuan, sedangkan warga sulit membedakan laporan yang sudah
diperiksa dari kabar yang belum jelas. GeoTemu menyatukan data bahaya resmi dan laporan lapangan yang terverifikasi.

### Peran dan fitur

| Peran | Fitur utama |
|---|---|
| **Masyarakat** (tanpa login) | Pilih area; lihat status dan rekomendasi MAGMA beserta sumber dan waktu; info posko; peta jalur ke posko dengan label status; peta jalan rusak **terverifikasi** beserta waktu pembaruan. |
| **Relawan** | Mendaftar lewat tautan atau kode QR posko, menunggu verifikasi, lalu login; melihat dan memperbarui status tugas; mengirim laporan jalan rusak (titik di peta, tingkat ringan/sedang/putus, catatan, GPS, foto opsional). |
| **Koordinator** (satu per posko) | Tautan pendaftaran relawan; verifikasi relawan dan perannya; data posko; jalur akses dan lokasi sasaran; verifikasi atau tolak laporan jalan dan ubah status perbaikan; membuat dan menutup incident; membuat tugas pengantaran dengan peringatan bila tujuan berada dekat titik jalan rusak. |

### Cara kerja singkat

1. Backend menarik data MAGMA secara berkala, menyimpannya sementara (cache) beserta waktu ambil, lalu melayani
   frontend lewat API sendiri. Kunci MAGMA hanya ada di server.
2. Relawan mengirim laporan jalan rusak. Laporan **baru tampil ke publik setelah koordinator posko itu memverifikasinya**.
3. Status sebuah jalur dihitung server dari laporan terverifikasi di dekat garis jalur. Label awalnya
   "belum ada laporan kerusakan", dan label itu **bukan** klaim bahwa jalur aman.
4. Saat incident dibuat, cuplikan data MAGMA disalin **oleh server** dari cache-nya. Koordinator tidak dapat mengetik
   atau mengubah isi data bahaya.

## Pemanfaatan API MAGMA

- Autentikasi dan semua permintaan ke MAGMA dilakukan dari **backend**. Token dibaca dari variabel lingkungan atau
  berkas yang tidak masuk repositori. Tidak ada kunci di kode klien.
- Endpoint MAGMA Open API v2 yang dipakai (modul `backend/internal/magma`): `/v2/volcano/list`,
  `/v2/volcano/list/status-date` (tingkat aktivitas), `/v2/volcano/ven/latest` dan `/v2/volcano/ven/filter`
  (notifikasi letusan), `/v2/volcano/var/{kode}` (laporan aktivitas dan rekomendasi), `/v2/earthquake-tsunami/latest`,
  dan `/v2/ground-movement/latest`.
- Setiap tampilan data bahaya memuat sumber **"MAGMA Indonesia, PVMBG"**, waktu pembaruan, dan keterangan bahwa
  aplikasi bukan kanal peringatan resmi.
- Data di cache diberi **penanda stale** bila lewat batas umur (`MAGMA_STALE_AFTER_MINUTES`) dan tidak disajikan
  sebagai data terkini. Bila token ditolak atau batas permintaan tercapai, putaran penarikan dihentikan agar MAGMA
  tidak ditekan terus.
- Status dan rekomendasi MAGMA tidak diubah, diprediksi ulang, atau ditafsirkan ulang. Teks rekomendasi dibersihkan
  dari HTML sebelum ditampilkan.
- Salinan respons MAGMA (diambil dengan `cmd/magma-snapshot`) disimpan di `backend/data/snapshots/` sebagai bahan cadangan.
- Lapisan skenario bahaya pada peta (`ml/`, `frontend/public/scenarios/`) adalah **hasil riset tim** dan diberi label
  riset. Ini bukan prediksi resmi dan bukan KRB resmi.

## Teknologi

| Bagian | Teknologi |
|---|---|
| Backend | Go, Gin, GORM, PostgreSQL 16, JWT (HS256), bcrypt |
| Frontend | React 19, Vite, Tailwind CSS 4, Leaflet, Turf.js, React Router |
| Riset opsional (`ml/`) | Python, FastAPI, scikit-learn, Shapely |
| Hosting | VPS Ubuntu 24.04, nginx, Let's Encrypt (HTTPS), systemd |

## Petunjuk instalasi (lokal)

Prasyarat: Go (sesuai `backend/go.mod`), Node.js 20+, PostgreSQL 16.

```powershell
# 1) Database kosong bernama geotemu, lalu salin konfigurasi
Copy-Item .env.example backend\.env
# Isi backend\.env: DATABASE_URL, JWT_SECRET (>= 32 karakter acak), COORDINATOR_INVITE_CODE,
# MAGMA_APP_ID, MAGMA_SECRET_KEY (kredensial MAGMA milik Anda sendiri)

# 2) Migrasi skema (hanya development + database localhost)
cd backend
go run ./cmd/migrate

# 3) Login MAGMA sekali (paling banyak 1x per jam), token disimpan ke berkas lokal
go run ./cmd/magma-login

# 4) Akun demo (opsional): set GEOTEMU_DEMO_COORDINATOR_PASSWORD dan GEOTEMU_DEMO_VOLUNTEER_PIN
go run ./cmd/seed-demo

# 5) Jalankan backend (port 8080)
go run ./cmd/server

# 6) Frontend (terminal lain)
cd ..\frontend
Copy-Item .env.example .env
npm install
npm run dev        # http://localhost:5173
```

Produksi: `npm run build` menghasilkan `frontend/dist` yang disajikan nginx, dengan `/api/` diteruskan ke
`127.0.0.1:8080`. Backend dijalankan dengan `APP_ENV=production` dan menolak start bila `JWT_SECRET` atau
`COORDINATOR_INVITE_CODE` tidak diisi.

Pengujian: `cd backend && go vet ./... && go test ./...` dan `cd frontend && npm test`. Sebagian tes integrasi database
dilewati bila `TEST_DATABASE_URL` kosong.

## Akun demo

Alamat demo: <https://geotemu.my.id>. Pilih peran **Koordinator** atau **Relawan** di bilah atas aplikasi, lalu
masuk dengan email dan kata sandi di bawah.

| Peran | Email | Kata sandi |
|---|---|---|
| Koordinator (Posko demo, Semeru) | `koordinator@geotemu.id` | lihat kolom demonstrasi pada formulir pengumpulan |
| Relawan | `nency.relawan@geotemu.id` | lihat kolom demonstrasi pada formulir pengumpulan |
| Relawan | `raka.logistik@geotemu.id` | sama dengan relawan di atas |

Kata sandi sengaja tidak ditulis di repositori, sesuai ketentuan teknis panitia (tidak boleh ada kata sandi di kode
sumber dan riwayat repositori). Titik posko demo berada di SMPN 02 Pronojiwo, Lumajang. Status operasional posko itu
**tidak terverifikasi** dan hanya contoh.

## Keamanan

- Tidak ada secret di kode dan riwayat git. Pemeriksaan riwayat seluruh cabang pada 13 Desember 2026 tidak menemukan
  berkas `.env`, token MAGMA, maupun nilai kunci. Contoh konfigurasi tersedia di `.env.example`.
- HTTPS untuk aplikasi yang didemonstrasikan (Let's Encrypt). CORS dibatasi ke domain aplikasi.
- Kata sandi disimpan dengan bcrypt. Isolasi antarposko: `posko_id` selalu diambil dari token, dan data posko lain
  dijawab 404. Relawan baru tidak bisa login sebelum diverifikasi koordinator.
- Unggah foto laporan: maksimal 2 MB, hanya JPG/PNG/WEBP (dicek dari isi berkas), nama berkas diacak, hanya
  koordinator pemilik yang boleh melihat. Semua fungsi unggah dan administrasi memerlukan login.
- Pembatasan laju 20 permintaan/detik per IP; body JSON maksimal 64 KB dan field tak dikenal ditolak.
- Penarikan MAGMA memakai cache dan jeda antarpermintaan, tidak ada polling di bawah 3 detik.

### Hasil pemindaian dependensi (13 Desember 2026)

| Alat | Cakupan | Hasil |
|---|---|---|
| `npm audit` (via `npm install`) | `frontend/` (202 paket) | 0 kerentanan |
| `govulncheck ./...` | `backend/` | **[ISI: hasil govulncheck]** |

## Komponen dan lisensi

Versi mengikuti `backend/go.mod`, `frontend/package.json` (terkunci di `package-lock.json`), dan
`ml/requirements.txt`.

**Backend (Go)**

| Komponen | Versi | Sumber | Lisensi |
|---|---|---|---|
| Gin | v1.12.0 | github.com/gin-gonic/gin | MIT |
| gin-contrib/cors | v1.7.11 | github.com/gin-contrib/cors | MIT |
| golang-jwt/jwt | v5.4.0 | github.com/golang-jwt/jwt | MIT |
| pgx | v5.10.0 | github.com/jackc/pgx | MIT |
| GORM + driver PostgreSQL | v1.31.2 / v1.6.3 | gorm.io | MIT |
| godotenv | v1.5.1 | github.com/joho/godotenv | MIT |
| golang.org/x/crypto | v0.58.0 | golang.org/x/crypto | BSD-3-Clause |
| golang.org/x/time | v0.16.0 | golang.org/x/time | BSD-3-Clause |

Dependensi tidak langsung tercantum lengkap di `backend/go.mod` dan `backend/go.sum`.

**Frontend (JavaScript)**

| Komponen | Versi | Sumber | Lisensi |
|---|---|---|---|
| React, React DOM | ^19.3.1 | npm | MIT |
| React Router DOM | ^7.18.7 | npm | MIT |
| Leaflet | ^1.9.4 | npm | BSD-2-Clause |
| Turf.js (`@turf/*`) | ^7.5.1 | npm | MIT |
| motion | ^15.0.2 | npm | MIT |
| GSAP | ^3.15.1 | npm | Lisensi standar GSAP ("no charge"), bukan OSI |
| Tailwind CSS, `@tailwindcss/vite` | ^4.3.5 | npm | MIT |
| Vite, `@vitejs/plugin-react` | ^8.4.0 / ^6.3.0 | npm | MIT |
| ESLint dan pluginnya | ^10.15.0 | npm | MIT |
| Font Plus Jakarta Sans | – | github.com/tokotype/PlusJakartaSans | SIL OFL 1.1 (`frontend/src/assets/brand/FONT-LICENSE.txt`) |

**Riset (`ml/`, Python)**

| Komponen | Versi | Sumber | Lisensi |
|---|---|---|---|
| FastAPI | >=0.115,<1 | PyPI | MIT |
| Uvicorn | >=0.30,<1 | PyPI | BSD-3-Clause |
| scikit-learn | >=1.5,<2 | PyPI | BSD-3-Clause |
| Shapely | >=2.1,<3 | PyPI | BSD-3-Clause |

**Infrastruktur**: PostgreSQL 16 (PostgreSQL License), nginx 1.24 (BSD-2-Clause), Certbot 2.9 (Apache-2.0), Ubuntu 24.04 LTS.

**Data dan layanan eksternal**

| Layanan / data | Penggunaan | Lisensi / ketentuan |
|---|---|---|
| MAGMA Open API v2 (PVMBG) | Sumber data bahaya (lewat backend) | Ketentuan penyedia; kunci milik tim hackathon |
| OpenStreetMap (tile standar) | Peta dasar | ODbL, atribusi "© OpenStreetMap contributors" |
| OpenTopoMap | Peta dasar topografi opsional | CC-BY-SA, atribusi sesuai situs penyedia |
| EOX Sentinel-2 cloudless | Citra latar opsional | Ketentuan EOX; periksa lisensi per tahun citra |

Tidak ada logo PVMBG, Badan Geologi, atau Kementerian ESDM yang dipakai pada aplikasi.

## Penggunaan asisten AI

Tim memakai asisten AI selama pengembangan: **Claude (Anthropic)** untuk perencanaan, peninjauan kode, penulisan sebagian
modul backend (verifikasi relawan, jalur akses dan lokasi sasaran), alat `cmd/magma-snapshot`, serta penyusunan dokumen
ini; dan sebuah **agen pengkode lokal** untuk menjalankan tugas yang sudah ditinjau pada repositori. Seluruh keluaran AI
ditinjau, diuji, dan dipasang oleh anggota tim, yang bertanggung jawab atas kebenaran, keamanan, dan kepatuhan lisensinya.

## Tim

| Nama | Peran |
|---|---|
| Handaru Ario Seto | Backend |
| Krisna Panca Dewa | Backend |
| Yoga Dwi Putra Bagus | Frontend |
| Nency Elvaretta | Frontend |

Nama tim: **[ISI]**. Asal perguruan tinggi: **[ISI]**.
