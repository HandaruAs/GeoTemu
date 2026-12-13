# Analisis paparan GeoTemu

HUD kanan menghitung perpotongan lapisan yang sedang dipilih dengan posko dan rute publik yang berhasil dimuat untuk kawasan itu. Tidak ada data jalan, desa, atau posko tambahan yang dibuat otomatis.

## Geometri acuan

- Awan panas: poligon skenario yang sama dengan lapisan peta. Label riset / transfer dipertahankan; bukan prediksi atau KRB resmi.
- Lava dan lahar: poligon historis yang sedang dipilih, beserta label sumber dan perkiraan digitasi.
- Abu dan radius batu pijar: pendekatan lingkaran geodesik 128 sisi mengikuti pusat serta radius pada peta. Lingkaran acuan abu tidak membuktikan seluruh area terpapar abu.
- Guguran pijar yang hanya berupa garis dan gas yang hanya berupa titik tidak diberi area buatan. Hasil analisis ditandai belum tersedia.
- Gas dengan satu poligon sumber dapat dianalisis terhadap poligon itu; interpretasinya tetap mengikuti deskripsi sumber, bukan peta konsentrasi gas baru.

## Perhitungan

`src/data/hazardExposure.js` memakai modul Turf: titik-dalam-poligon (termasuk batas dan mempertimbangkan lubang), pemotongan garis pada batas, serta klasifikasi titik tengah setiap hasil potong. Cara ini menangkap rute yang kedua ujungnya berada di luar. Panjang garis dihitung dalam kilometer dan luas geodesik dalam km². Nilai ini bisa berbeda dari luas pada sumber yang menggunakan proyeksi atau metode lain.

Rute yang hanya menyentuh batas dicatat tersendiri dengan panjang di dalam nol. Persentase per rute adalah panjang dalam/pada batas dibagi panjang keseluruhan rute. ID ganda dihitung sekali. Geometri tidak valid dilewati dan jumlahnya ditampilkan; kegagalan data tidak disamakan dengan nol paparan.

Garis kuning menunjukkan segmen hasil potong. Lingkar kuning menandai posko yang beririsan. Tombol pada daftar memfokuskan peta ke objek, tanpa mengubah status operasional atau laporan jalan. Sorotan dihapus saat bahaya diganti atau ditutup.

## Batas interpretasi

Tidak beririsan bukan bukti aman. Beririsan bukan bukti jalan putus atau posko tidak aman. Analisis tidak menyatakan kondisi lapangan, jumlah penduduk, probabilitas kejadian, ataupun cakupan seluruh jaringan jalan. Batas desa belum terhubung. Data posko/rute mengikuti pemuatan sesi; belum ada jaminan pembaruan waktu nyata.

## Verifikasi

Jalankan `npm test`, `npm run lint`, dan `npm run build` dari direktori frontend. Tes spasial mencakup lintasan luar–dalam–luar, lubang, batas, multipoligon, sentuhan sudut, rute sepenuhnya di dalam, duplikasi ID, data kosong, serta koordinat/geometri tidak valid.
