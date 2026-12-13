const report = (slug) => `https://vsi.esdm.go.id/press-release/${slug}`;

// Coordinates of the volcano source in the MAGMA activity reports.
export const magmaRunoutCenters = { raung: [-8.125, 114.042], semeru: [-8.108, 112.92] };

export const incandescentAvalancheHazard = "Guguran lava pijar";

export const hotRockRadiusReferences = {
  raung: {
    meters: 3000,
    center: [-8.119, 114.056],
    source: "Acuan KRB PVMBG",
    description: "Lingkaran KRB III pada peta PVMBG mencakup potensi lontaran batu pijar dan hujan abu lebat.",
    url: "https://geologi.esdm.go.id/media-center/laporan-khusus-aktivitas-gunungapi-raung-jawa-timur-tanggal-20-juni-2025",
    label: "Peta PVMBG · Lampiran 2, 20 Juni 2025",
  },
  semeru: {
    meters: 5000,
    center: magmaRunoutCenters.semeru,
    source: "Acuan rekomendasi PVMBG",
    description: "PVMBG menetapkan radius pembatasan 5 km dari kawah atau puncak karena potensi lontaran batu pijar pada laporan 25 November 2026.",
    url: "https://rri.co.id/regional/2924000/gunung-semeru-meletus-lagi-pvmbg-beberkan-wilayah-yang-masuk-zona-bahaya",
    label: "Keterangan PVMBG · 25 November 2026",
  },
};

export const incandescentAvalancheEvidence = {
  semeru: {
    // WGS84 forward geodesic from the MAGMA summit coordinate at 135°, 2,000 and 2,500 m.
    axis: [magmaRunoutCenters.semeru, [-8.120787, 112.932832], [-8.123984, 112.936040]],
    legend: "Acuan arah luncur · Besuk Kobokan",
    title: "Besuk Kobokan · 2–2,5 km dari puncak",
    description: "Garis putus-putus menunjukkan arah umum tenggara. Bagian tebal menandai rentang jarak yang dilaporkan. Lintasan dan lebar guguran belum dipetakan dalam laporan ini.",
    source: report("peningkatan-guguran-lava-pijar-di-gunung-semeru-jawa-timur"),
    sourceLabel: "Laporan MAGMA · 3 November 2025",
  },
  raung: {
    legend: "Batas guguran belum tersedia",
    title: "Batas guguran belum tersedia",
    description: "Laporan 20 Juni 2025 mencatat sinar api dari kawah dan anomali panas. Laporan tersebut belum memberi arah, jarak luncur, atau batas guguran lava pijar.",
    source: report("aktivitas-gunungapi-raung-jawa-timur-tanggal-20-juni-2025"),
    sourceLabel: "Laporan MAGMA · 20 Juni 2025",
  },
};

// Documented measurements. The reports also contain recommended restrictions,
// which are separate from these observed distances.
export const magmaRunout = {
  semeru: [
    {
      hazard: "Awan panas",
      date: "18 Juli 2026",
      fromKm: 3.5,
      toKm: 3.5,
      direction: "Tenggara",
      source: report("kejadian-awan-panas-guguran-di-g-semeru-jawa-timur-18-juli-2026"),
    },
    {
      hazard: "Awan panas",
      date: "19 Juni 2026",
      fromKm: 4.5,
      toKm: 4.5,
      direction: "Tenggara",
      source: report("kejadian-awan-panas-guguran-di-g-semeru-jawa-timur"),
    },
    {
      hazard: "Awan panas",
      date: "14 Februari 2026",
      fromKm: 6,
      toKm: 6,
      direction: "Tenggara",
      source: report("kejadian-awan-panas-guguran-di-g-semeru-jawa-timur-periode-1-sampai-14-februari-2026"),
    },
    {
      hazard: incandescentAvalancheHazard,
      date: "Laporan 3 November 2025",
      fromKm: 2,
      toKm: 2.5,
      direction: "Tenggara, Besuk Kobokan",
      source: report("peningkatan-guguran-lava-pijar-di-gunung-semeru-jawa-timur"),
    },
    {
      hazard: incandescentAvalancheHazard,
      date: "10 Juni 2024",
      fromKm: 1,
      toKm: 2.5,
      direction: "Besuk Kobokan",
      source: report("press-release-guguran-lava-pijar-g-semeru-jawa-timur"),
    },
    {
      hazard: "Lahar",
      date: "29 November 2025",
      fromKm: 17,
      toKm: 17,
      direction: "Koridor Besuk Kobokan",
      source: report("penurunan-tingkat-aktivitas-gunungapi-semeru-jawa-timur-tanggal-29-november-2025"),
      advisory: true,
    },
  ],
};
