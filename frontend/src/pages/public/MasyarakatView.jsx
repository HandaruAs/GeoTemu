export default function MasyarakatView({
  fase,
  setFase,
  poskoList = [],
  poskosLoaded = false,
  poskosError = null,
  jalanRusakList = [],
  accessRoutes = [],
  safeZones = [],
  magma = null,
  notice = null,
  accessRoutesError,
  roadReportsError,
}) {
  const jalurAmanSemua = [
    ...accessRoutes.map((route) => ({
      id: `route-${route.id}`,
      jalur: route.name,
      poskoNama:
        route.status_label ||
        (route.kind === "main" ? "Jalur utama" : "Jalur alternatif"),
    })),
    ...poskoList.flatMap((p) =>
      (p.jalurAman || []).map((jalur, idx) => ({
        id: `${p.id}-${idx}`,
        jalur,
        poskoNama: p.nama,
      }))
    ),
  ];

  const wilayahAmanTerverifikasi = [
    ...safeZones.map((zone, idx) => ({
      id: zone.id ?? `safe-zone-${idx}`,
      nama: zone.name || zone.nama || "Wilayah Aman Terverifikasi",
      keterangan:
        zone.notes ||
        zone.keterangan ||
        "Dinyatakan aman oleh koordinator untuk ditempati/diakses.",
      status: zone.status || "Aman Ditempati",
    })),
    ...poskoList
      .filter((p) => p.status === "Buka")
      .map((p) => ({
        id: `posko-aman-${p.id}`,
        nama: p.nama,
        keterangan: `${p.lokasi}${p.stok ? ` · Logistik: ${p.stok}` : ""}`,
        status: "Posko Aktif / Aman",
      })),
  ];

  const dampakSaatKejadian =
    notice?.catatanSaatKejadian ||
    notice?.rekomendasi ||
    "Pantau ruas jalan terdampak/rusak terverifikasi dan hindari zona bahaya yang ditetapkan.";

  const dampakPascaKejadian =
    notice?.catatanPascaKejadian ||
    notice?.rekomendasi ||
    "Perhatikan dampak lanjutan (seperti potensi banjir lahar, abu, atau akses bertahap) dan tempati hanya lokasi yang telah diverifikasi aman.";

  return (
    <div className="space-y-3">
      {/* Situasi Kejadian */}
      <div className="geotemu-map-card">
        <div className="flex items-center justify-between gap-2">
          <h2 className="text-base font-extrabold text-slate-900">
            Situasi Kejadian
          </h2>
          <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-[11px] font-semibold text-slate-600">
            Info Publik (Baca)
          </span>
        </div>

        <div className="mt-3.5 grid grid-cols-3 gap-1.5 rounded-xl bg-slate-100 p-1 text-xs font-bold sm:text-sm">
          {[
            { id: "sebelum", label: "Sebelum" },
            { id: "saat", label: "Saat" },
            { id: "setelah", label: "Setelah" },
          ].map((item) => (
            <button
              key={item.id}
              type="button"
              aria-pressed={fase === item.id}
              onClick={() => setFase(item.id)}
              className={`cursor-pointer rounded-lg py-2 transition ${
                fase === item.id
                  ? "bg-red-600 text-white shadow-2xs"
                  : "text-slate-700 hover:bg-white hover:text-slate-900"
              }`}
            >
              {item.label}
            </button>
          ))}
        </div>

        {/* Ringkasan sesuai fase */}
        {fase === "sebelum" && (
          <div className="mt-3 rounded-xl border border-amber-200 bg-amber-50/80 p-3 text-xs text-amber-950">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="font-extrabold">
                Level / Status: {magma?.status || "Status Terpantau MAGMA"}
              </span>
              {magma?.updatedAt && (
                <span className="text-[11px] text-amber-800">
                  Update: {magma.updatedAt}
                </span>
              )}
            </div>
            <p className="mt-1.5 leading-relaxed text-amber-900">
              <strong>Rekomendasi Resmi:</strong>{" "}
              {magma?.rekomendasi ||
                "Ikuti arahan resmi PVMBG/MAGMA, siapkan jalur evakuasi, dan pantau pembaruan status kawasan."}
            </p>
          </div>
        )}

        {fase === "saat" && (
          <div className="mt-3 rounded-xl border border-red-200 bg-red-50/80 p-3 text-xs text-red-950">
            <p className="font-extrabold">Dampak & Efek Kejadian Saat Ini</p>
            <p className="mt-1 leading-relaxed text-red-900">
              {dampakSaatKejadian}
            </p>
            <p className="mt-1.5 text-[11px] font-semibold text-red-800">
              Titik jalan rusak/terdampak yang tampil di bawah telah melalui verifikasi koordinator.
            </p>
          </div>
        )}

        {fase === "setelah" && (
          <div className="mt-3 rounded-xl border border-emerald-200 bg-emerald-50/80 p-3 text-xs text-emerald-950">
            <p className="font-extrabold">Dampak Lanjutan & Pemulihan</p>
            <p className="mt-1 leading-relaxed text-emerald-900">
              {dampakPascaKejadian}
            </p>
            <p className="mt-1.5 text-[11px] font-semibold text-emerald-800">
              Gunakan titik/wilayah aman yang sudah ditetapkan koordinator sebagai acuan penempatan/akses.
            </p>
          </div>
        )}

        {accessRoutesError && (
          <p
            role="status"
            className="mt-2.5 w-full rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs font-medium text-red-700"
          >
            Data jalur belum dapat dimuat dari server.
          </p>
        )}
      </div>

      {/* Wilayah & Tempat Aman Terverifikasi (menonjol pada fase Setelah) */}
      {fase === "setelah" && (
        <div className="geotemu-map-card">
          <div className="flex items-center justify-between gap-2">
            <h3 className="text-base font-extrabold text-slate-900">
              Wilayah & Tempat Aman Terverifikasi
            </h3>
            <span className="text-xs font-semibold text-emerald-700">
              {wilayahAmanTerverifikasi.length} lokasi
            </span>
          </div>
          <p className="mt-1 text-xs text-slate-500">
            Lokasi yang dinyatakan aman oleh koordinator untuk ditempati atau diakses kembali.
          </p>

          <div className="mt-3 space-y-2.5">
            {wilayahAmanTerverifikasi.length === 0 ? (
              <p className="text-xs text-slate-500">
                Belum ada titik/wilayah aman terverifikasi yang dipublikasikan koordinator.
              </p>
            ) : (
              wilayahAmanTerverifikasi.map((item) => (
                <div
                  key={item.id}
                  className="rounded-xl border border-emerald-200 bg-emerald-50/70 p-3.5"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-xs font-bold text-emerald-950 sm:text-sm">
                      {item.nama}
                    </span>
                    <span className="rounded-full bg-emerald-100 px-2.5 py-0.5 text-[11px] font-bold text-emerald-800">
                      {item.status}
                    </span>
                  </div>
                  <p className="mt-1 text-xs leading-relaxed text-emerald-900">
                    {item.keterangan}
                  </p>
                </div>
              ))
            )}
          </div>
        </div>
      )}

      {/* Status Posko */}
      <div className="geotemu-map-card">
        <div className="flex items-center justify-between">
          <h3 className="text-base font-extrabold text-slate-900">Status Posko</h3>
          {poskosLoaded && (
            <span className="text-xs font-semibold text-slate-500">
              {poskoList.length} posko
            </span>
          )}
        </div>

        <div className="mt-3.5 space-y-3">
          {!poskosLoaded && (
            <p role="status" className="text-sm text-slate-600">
              {poskosError
                ? "Daftar posko sementara tidak tersedia."
                : "Memuat daftar posko…"}
            </p>
          )}
          {poskosLoaded && poskoList.length === 0 && (
            <p className="text-sm text-slate-500">
              Belum ada posko terdaftar di kawasan ini.
            </p>
          )}
          {poskoList.map((posko) => (
            <div
              key={posko.id}
              className="rounded-xl border border-slate-200/70 bg-slate-50/80 p-3.5"
            >
              <div className="flex items-center justify-between gap-2">
                <span className="text-sm font-bold text-slate-900">
                  {posko.nama}
                </span>
                <span
                  className={`rounded-full px-3 py-0.5 text-xs font-bold ${
                    posko.status === "Buka"
                      ? "bg-emerald-100 text-emerald-800"
                      : "bg-slate-200 text-slate-700"
                  }`}
                >
                  {posko.status}
                </span>
              </div>
              <p className="mt-1.5 text-xs leading-relaxed text-slate-600 sm:text-sm">
                {posko.lokasi}
              </p>
              <p className="mt-1 text-xs text-slate-500">
                Kontak: {posko.kontak}
              </p>
              {posko.stok && (
                <p className="mt-1 text-xs text-slate-600">
                  Stok bantuan: {posko.stok}
                </p>
              )}
            </div>
          ))}
        </div>
      </div>

      {/* Jalur Aman dan Jalan Rusak Terverifikasi */}
      {(jalurAmanSemua.length > 0 || fase !== "sebelum") && (
        <div className="geotemu-map-card">
          <h3 className="text-base font-extrabold text-slate-900">
            {fase === "sebelum"
              ? "Jalur Menuju Posko"
              : "Akses dan Jalan Rusak Terverifikasi"}
          </h3>

          <div className="mt-3.5 space-y-2.5">
            {jalurAmanSemua.map((item) => (
              <div
                key={item.id}
                className="rounded-xl border border-emerald-200/80 bg-emerald-50/60 p-3.5"
              >
                <p className="text-xs font-bold text-emerald-950 sm:text-sm">
                  {item.jalur}
                </p>
                <p className="mt-1 text-xs text-emerald-800">
                  Menuju {item.poskoNama} ·{" "}
                  {fase === "sebelum"
                    ? "Kondisi normal"
                    : "Belum ada laporan kerusakan"}
                </p>
              </div>
            ))}
          </div>

          {fase !== "sebelum" && (
            <div className="mt-4 border-t border-slate-200/80 pt-4">
              <p className="text-xs font-bold text-red-800 sm:text-sm">
                Titik Jalan Rusak / Terdampak Terverifikasi
              </p>
              {roadReportsError ? (
                <p role="status" className="mt-1.5 text-xs text-red-700 sm:text-sm">
                  Informasi laporan jalan sementara tidak tersedia.
                </p>
              ) : jalanRusakList.length === 0 ? (
                <p className="mt-1.5 text-xs text-slate-500 sm:text-sm">
                  Belum ada titik jalan rusak/terdampak terverifikasi di kawasan ini.
                </p>
              ) : (
                <div className="mt-2.5 space-y-2.5">
                  {jalanRusakList.map((jr) => (
                    <div
                      key={jr.id}
                      className="rounded-xl border border-red-200 bg-red-50/70 p-3.5"
                    >
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <span className="text-xs font-bold text-red-950 sm:text-sm">
                          {jr.lokasi}
                        </span>
                        <span className="rounded-md bg-red-200/80 px-2.5 py-0.5 text-xs font-bold text-red-900">
                          {jr.statusPerbaikan} · {jr.tingkat}
                        </span>
                      </div>
                      <p className="mt-1.5 text-xs leading-relaxed text-red-900 sm:text-sm">
                        {jr.catatan}
                      </p>
                      <p className="mt-1.5 text-xs text-red-700">
                        Update: {jr.updatedAt}
                      </p>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
}