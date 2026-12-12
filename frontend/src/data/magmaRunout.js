const report = (slug) => `https://vsi.esdm.go.id/press-release/${slug}`;

// Coordinates of the volcano source in the MAGMA activity reports.
export const magmaRunoutCenters = { raung: [-8.125, 114.042], semeru: [-8.108, 112.92] };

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
      hazard: "Guguran lava pijar",
      date: "Laporan 3 November 2025",
      fromKm: 2,
      toKm: 2.5,
      direction: "Tenggara, Besuk Kobokan",
      source: report("peningkatan-guguran-lava-pijar-di-gunung-semeru-jawa-timur"),
    },
    {
      hazard: "Guguran lava pijar",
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
