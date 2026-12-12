# Rekomendasi posko GeoTemu

Jalankan layanan Python dari direktori `ml`.

```powershell
python -m pip install -r requirements.txt
$env:GEOTEMU_ROUTING_DEMO = "1"
python -m uvicorn main:app --host 127.0.0.1 --port 8091
```

Jalankan backend Go dengan `GEOTEMU_ROUTING_DEMO=1` dalam mode development untuk mengaktifkan simulasi Raung. Konfigurasi `GEOTEMU_ML_URL` di Go memakai `http://127.0.0.1:8091` secara bawaan. Di layar Koordinator, pilih **Jalankan simulasi ML** dan konfirmasi penutupan Jalur Timur.

Untuk data lapangan, isi `GEOTEMU_TRAINING_CSV` pada proses Python dengan path CSV berkolom `distance_km,nearby_closures,delivered`. Satu baris mewakili satu percobaan pengantaran. Gunakan `1` untuk sampai dan `0` untuk gagal. Catat panjang rute dan jumlah titik penutupan dalam radius 250 m sebelum keberangkatan. Pisahkan pengujian berdasarkan kejadian atau waktu dan evaluasi model sebelum dipakai. Model dilatih saat FastAPI mulai.

Backend membaca posko berstatus buka, rute GeoJSON LineString yang bermula dekat titik berangkat dan berakhir dekat posko, serta laporan jalan terverifikasi. Titik penutupan dalam jarak 40 m dari garis mengeluarkan kandidat dari peringkat. Kandidat memakai jalur akses yang tersimpan dan memerlukan peninjauan petugas terhadap arahan resmi MAGMA.

## Riset arsip notifikasi letusan

`collect_magma.py` mengambil seluruh halaman untuk Raung dan Semeru dalam periode yang diminta. Pengunduhan bisa dilanjutkan dengan perintah yang sama. Simpan arsip dan model di luar repositori.

```powershell
$geoData = Join-Path $env:LOCALAPPDATA "GeoTemu-local"
python collect_magma.py 2026-10-01 2026-12-11 "$geoData/magma-archive"
python train_magma.py 2026-10-01 2026-12-11 "$geoData/magma-archive" "$geoData/volcano-risk.json"
$env:GEOTEMU_RISK_JSON = Join-Path $geoData "volcano-risk.json"
python -m uvicorn main:app --host 127.0.0.1 --port 8091
```

Model memakai jumlah notifikasi satu, tujuh, dan empat belas hari terakhir. Targetnya adalah kemunculan minimal satu notifikasi dalam tujuh hari berikutnya. Pengujian memakai periode setelah data latihan, dengan jeda untuk mencegah label latihan melintasi awal periode uji. Skor Brier yang lebih kecil menunjukkan hasil yang lebih baik. Pembandingnya adalah tingkat kejadian pada periode pelatihan dan aturan apakah ada notifikasi pada tujuh hari terakhir.

Peta menampilkan skor per gunung sebagai hasil riset. Data pelatihan merekam publikasi notifikasi. Untuk keputusan lapangan, gunakan laporan dan pembatasan resmi PVMBG.

## Titik zonasi dampak erupsi

```powershell
$geoData = Join-Path $env:LOCALAPPDATA "GeoTemu-local"
python collect_magma_zones.py "$geoData/magma-zones"
$env:GEOTEMU_MAGMA_ZONES = Join-Path $geoData "magma-zones"
```

Setel variabel tersebut sebelum menjalankan FastAPI. Pengumpul meminta klasifikasi MAGMA di koordinat yang tercantum di skrip. Peta menampilkan titik yang diklasifikasikan oleh MAGMA, beserta tingkat KRB dan keterangan resmi. Posisi titik sampel dipilih oleh GeoTemu dan kelasnya berasal dari MAGMA. Batas area di antara titik belum diketahui.

Untuk melatih model jejak dampak, diperlukan kejadian bertanggal dengan tipe bahaya dan lokasi terdampak yang terverifikasi. Koordinat kawah dalam notifikasi letusan menyatakan lokasi sumber. Audit data dan verifikasi koordinat mengikuti panduan [Exploratory Data Analysis](https://github.com/K-Dense-AI/scientific-agent-skills/tree/main/skills/exploratory-data-analysis) dan [GeoPandas](https://github.com/K-Dense-AI/scientific-agent-skills/tree/main/skills/geopandas) dari K-Dense.

## Pengolahan medan Semeru

```powershell
python -m pip install "rasterio>=1.4,<2" "pyproj>=3.7,<4" "matplotlib>=3.10,<4" "numpy>=2"
python terrain_semeru.py "D:/MAGMA HACK/Terrain Semeru/DEMNAS-Semeru.tif" "D:/MAGMA HACK/Terrain Semeru"
```

Ambil GeoTIFF DEMNAS dari layanan [BIG](https://geoservices.big.go.id/raster/rest/services/DEMNAS/DEM_Indonesia/ImageServer) dengan cakupan `112.85,-8.35,113.14,-8.05` dalam WGS 84, keluaran EPSG:32749, dan ukuran grid 1280 × 1340. Skrip menghasilkan kemiringan dalam derajat, akumulasi luas hulu dalam km², jaringan jalur drainase GeoJSON, pratinjau peta, dan metadata sumber. Ambang jaringan bawaan adalah 0,8 km² luas hulu per sel.

Jaringan ini menggambarkan arah drainase dari DEM. Untuk pemodelan awan panas, kombinasikan dengan kondisi sumber erupsi dan gunakan jejak kejadian terukur sebagai data pembanding.

## Skenario historis awan panas Semeru

Unduh arsip SHP dari [Sentinel Asia · EOS-RS, 5 Desember 2021](https://sentinel-asia.org/EO/2021/article20211204ID.html). Arsip menunjukkan area yang kemungkinan terdampak menurut citra radar. Skrip memakai poligon DN=1, memotongnya ke sektor tenggara dalam UTM 49S, lalu membatasi jangkauan dengan lingkar jarak dari sumber erupsi. Jarak rujukan berasal dari laporan kejadian MAGMA/PVMBG. Area skenario adalah potongan jejak 2021, sehingga bentuk untuk kejadian lain dapat berbeda.

```powershell
python -m pip install "shapely>=2.1,<3" "pyshp>=3,<4"
python simulate_semeru.py "D:/MAGMA HACK/Terrain Semeru/DEMNAS-Semeru.tif" "D:/MAGMA HACK/Terrain Semeru/EOS-Semeru-2021-SHP.zip" "D:/MAGMA HACK/Terrain Semeru"
Copy-Item "D:/MAGMA HACK/Terrain Semeru/skenario-awan-panas-semeru.geojson" "../frontend/public/scenarios/semeru-apg.geojson"
```

Pemilihan sektor mengikuti pola tenggara yang ditemukan [studi Sentinel Semeru](https://jurnal-geofisika.or.id/index.php/jurnal-geofisika/article/view/565). Pemodelan probabilistik aliran memerlukan input fisik dan validasi lain, seperti di [studi simulasi awan panas Aluto](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/2023JB028645).

## Pelatihan model endapan awan panas Semeru

`train_semeru_apg.py` melatih pengklasifikasi scikit-learn menggunakan grid DEMNAS, kemiringan, dan akumulasi drainase pada resolusi 100 m. Labelnya merupakan digitasi perkiraan dari peta endapan 2020, 2021, dan 2022 pada Figur 3A–C [Nareswari dkk.](https://doi.org/10.55981/risetgeotam.2026.1456). Setiap putaran uji menyisihkan seluruh grid suatu kejadian. Sebagai pembanding, skrip mengukur irisan dengan gabungan jejak kejadian yang tersedia pada putaran latihan.

```powershell
$terrain = "D:/MAGMA HACK/Terrain Semeru"
$output = Join-Path $terrain "ML APG Semeru"
python train_semeru_apg.py $terrain (Join-Path $output "label-endapan-brin.geojson") (Join-Path $terrain "Arsip APG MAGMA/pengamatan-apg-semeru.csv") 2025-11-19 $output
```

Jarak luncur diberikan sebagai input skenario. Contoh 19 November 2025 memakai angka observasi MAGMA 13,8 km. Rentang label versi ini adalah 11–16 km. Hasilnya adalah artefak `.joblib`, laporan evaluasi JSON, dan GeoJSON estimasi endapan. Buka GeoJSON di GIS untuk peninjauan riset. Penentuan rute lapangan mengikuti arahan PVMBG dan verifikasi petugas.

Tambahkan `--historical-prior` untuk merata-ratakan skor model medan dan gabungan jejak historis yang diperhalus pada skala 100 m. Pada tiap putaran uji, gabungan hanya memakai jejak dari kejadian latihan. Gunakan direktori keluaran terpisah untuk membandingkan kedua versi pada data yang sama.

`audit_semeru_optical.py` memotong citra Sentinel-2 L2A dan membandingkan perubahan indeks NBR pada bagian yang lolos pemeriksaan awan dan bayangan. Audit menghasilkan pratinjau, GeoTIFF perubahan spektral, dan laporan keterbacaan citra. Pemeriksaan spasial memakai sektor tenggara dan jarak luncur yang dilaporkan untuk menentukan area tinjauan.

```powershell
$audit = "D:/MAGMA HACK/Terrain Semeru/Pencocokan APG/Sentinel Juli 2026"
python audit_semeru_optical.py 2026-07-18T06:21 $audit 2026-07-08 2026-07-13 2026-07-18 2026-07-20 --runout-km 3.5
```

## Paparan bahaya untuk rute

`build_lahar_corridor.py` membangun koridor lahar dari jaringan drainase, lalu `hazard_layers.py` menghitung paparan rute terhadap koridor itu dan terhadap skenario awan panas. Artefaknya disimpan di luar repositori dan dibaca lewat `GEOTEMU_HAZARD_DIR`.

```powershell
$geoData = Join-Path $env:LOCALAPPDATA "GeoTemu-local"
$terrain = Join-Path $geoData "terrain-semeru"
python build_lahar_corridor.py (Join-Path $terrain "jalur-lembah-semeru.geojson") (Join-Path $terrain "koridor-lahar-semeru.geojson") --metadata (Join-Path $terrain "metadata-medan.json")

$hazard = Join-Path $geoData "hazard"
New-Item -ItemType Directory -Force -Path $hazard | Out-Null
Copy-Item (Join-Path $terrain "koridor-lahar-semeru.geojson") $hazard
Copy-Item "../frontend/src/data/semeruApgMlV2.json" (Join-Path $hazard "semeru-apg-ml-v2.geojson")
$env:GEOTEMU_HAZARD_DIR = $hazard
```

`GET /hazard/{area}` mengembalikan metadata lapisan beserta sumber dan keterbatasannya. `POST /route-exposure` menerima `{"area": "semeru", "routes": [{"line": [[lintang, bujur], ...]}]}` dan mengembalikan panjang rute di dalam setiap lapisan. Tanpa `GEOTEMU_HAZARD_DIR`, `/hazard` mengembalikan 503 dan `/route-exposure` mengembalikan lapisan kosong dengan nama lapisan yang gagal dimuat di `missing`, sehingga endpoint lain tetap berjalan. Kawasan tanpa lapisan terkonfigurasi (Raung) mengembalikan 503 pada kedua endpoint, supaya paparan kosong tidak terbaca sebagai tidak ada bahaya.

`/score` mengembalikan `source: "aturan"` selama `GEOTEMU_TRAINING_CSV` belum diisi. Skor aturan `1 / (1 + distance_km / 10 + nearby_closures)` hanya dipakai untuk mengurutkan dan bukan peluang terukur.

Backend mengurutkan kandidat rute berdasarkan porsi lahar, dikelompokkan per 5 poin persen karena lebar koridor 150 m adalah asumsi, lalu jarak, lalu skor. Laporan jalan terverifikasi dalam 40 m tetap mengeluarkan rute dari daftar. Angka paparan adalah perkiraan geometri, bukan kondisi jalan; penentuan rute lapangan mengikuti arahan PVMBG dan verifikasi petugas.
