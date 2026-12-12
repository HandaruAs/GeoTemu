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
