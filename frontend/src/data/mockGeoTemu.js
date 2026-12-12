export const WILAYAH_LIST = [
  {
    id: "raung",
    nama: "Kawasan Gunung Raung — Jember/Bondowoso",
    gunung: "Gunung Raung",
    lokasi: "Jember dan Bondowoso, Jawa Timur",
    center: [-8.125, 113.98],
    zoom: 12,
  },
  {
    id: "semeru",
    nama: "Kawasan Gunung Semeru — Lumajang",
    gunung: "Gunung Semeru",
    lokasi: "Lumajang, Jawa Timur",
    center: [-8.1077, 112.9223],
    zoom: 12,
  },
];

export const MAGMA_DATA_BY_AREA = {
  raung: {
    status: "Level II (Waspada)",
    rekomendasi:
      "Masyarakat dan pengunjung/wisatawan tidak mendekati pusat erupsi di kawah puncak dalam radius 3 km dan tidak menuruni kaldera maupun bermalam di kawasan kawah.",
    updatedAt: "11 Des 2026, 19:30 WIB",
    sumber: "MAGMA Indonesia, PVMBG",
    catatanSaatKejadian:
      "Terpantau peningkatan kegempaan vulkanik dangkal; ikuti arahan posko dan pantau pembaruan resmi.",
    catatanPascaKejadian:
      "Waspada potensi hujan abu dan banjir lahar hujan pada aliran sungai berhulu di puncak bila terjadi hujan lebat.",
  },
  semeru: {
    status: "Level III (Siaga)",
    rekomendasi:
      "Dilarang melakukan aktivitas apa pun di sektor tenggara di sepanjang Besuk Kobokan sejauh 13 km dari puncak serta tidak beraktivitas pada jarak 500 m dari tepi sungai.",
    updatedAt: "11 Des 2026, 19:15 WIB",
    sumber: "MAGMA Indonesia, PVMBG",
    catatanSaatKejadian:
      "Awan panas guguran berpotensi terjadi sewaktu-waktu; segera menjauh dari jalur luncuran.",
    catatanPascaKejadian:
      "Periksa jalur alternatif sebelum distribusi logistik dan hindari lintasan lahar hujan.",
  },
};

export const POSKO_LIST = [
  {
    id: "posko-1",
    areaId: "raung",
    nama: "Posko Utama Sumberwringin",
    lokasi: "Jl. Raya Sumberwringin No. 14, Bondowoso",
    kontak: "0812-3456-7890",
    status: "Buka",
    lat: -8.1195,
    lng: 113.972,
    jalurAman: ["Jalur Utama Bondowoso - Sumberwringin", "Jalur Alternatif Sukosari"],
    jalurAmanCoords: [
      [-8.065, 113.925],
      [-8.095, 113.95],
      [-8.1195, 113.972],
    ],
  },
  {
    id: "posko-2",
    areaId: "raung",
    nama: "Posko Pendukung Sempol",
    lokasi: "Balai Desa Sempol, Kec. Ijen",
    kontak: "0813-9876-5432",
    status: "Tutup",
    jalurAman: ["Jalur Kalisat - Sempol (pantau jarak aman)"],
  },
  {
    id: "posko-3",
    areaId: "semeru",
    nama: "Posko Terpadu Candipuro",
    lokasi: "Kec. Candipuro, Kab. Lumajang",
    kontak: "0821-4455-6677",
    status: "Buka",
    jalurAman: ["Jalur Pronojiwo - Candipuro Utara"],
  },
];

export const JALAN_RUSAK_TERVERIFIKASI = [
  {
    id: "jr-1",
    areaId: "raung",
    lokasi: "Ruas Jl. Kajarkuning - Sumberwringin (KM 4.2)",
    lat: -8.1285,
    lng: 113.9842,
    tingkat: "Terputus Sebagian",
    statusPerbaikan: "Rusak",
    catatan: "Material longsor menutup setengah badan jalan, kendaraan roda 4 perlu hati-hati.",
    updatedAt: "11 Des 2026, 18:45 WIB",
  },
];

export const TUGAS_RELAWAN_MOCK = [
  {
    id: "tgs-1",
    judul: "Distribusi Air Bersih & Masker ke Posko Utama Sumberwringin",
    rutePilihan: "Lewat Jalur Utama Bondowoso - Sumberwringin; hindari Ruas Kajarkuning KM 4.2.",
    status: "Ditugaskan",
  },
  {
    id: "tgs-2",
    judul: "Asesmen Visual Akses Jalan Desa Sekitar Posko",
    rutePilihan: "Gunakan Jalur Alternatif Sukosari dan laporkan jika ada titik baru.",
    status: "Sedang Berjalan",
  },
];
