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

  const wilayahAmanList = [
    ...safeZones.map((zone, idx) => ({
      id: zone.id ?? `safe-${idx}`,
      nama: zone.name || zone.nama,
      keterangan: zone.notes || zone.keterangan || "Aman untuk ditempati/diakses",
    })),
    ...poskoList
      .filter((p) => p.status === "Buka")
      .map((p) => ({
        id: `posko-${p.id}`,
        nama: p.nama,
        keterangan: p.lokasi,
      })),
  ];

  const ringkasanFase =
    fase === "sebelum"
      ? `${magma?.status ? `${magma.status} · ` : ""}${
          magma?.rekomendasi || "Pantau tingkat aktivitas dan rekomendasi resmi."
        }`
      : fase === "saat"
      ? notice?.catatanSaatKejadian ||
        notice?.rekomendasi ||
        "Pantau dampak kejadian dan titik jalan rusak/terdampak terverifikasi."
      : notice?.catatanPascaKejadian ||
        notice?.rekomendasi ||
        "Perhatikan dampak lanjutan dan gunakan titik atau wilayah aman yang telah diverifikasi.";

  return (
    <div className="space-y-3">
      {/* Situasi Kejadian */}
      <div className="geotemu-map-card">
        <h2 className="text-base font-extrabold text-slate-900">
          Situasi Kejadian
        </h2>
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

        <p className="mt-2.5 text-xs leading-relaxed text-slate-600">
          {ringkasanFase}
        </p>

        {accessRoutesError && (
          <p
            role="status"
            className="mt-2.5 w-full rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs font-medium text-red-700"
          >
            Data jalur belum dapat dimuat dari server.
          </p>
        )}
      </div>

      {/* Wilayah Aman Terverifikasi (fase Setelah, tampil bila ada data) */}
      {fase === "setelah" && wilayahAmanList.length > 0 && (
        <div className="geotemu-map-card">
          <h3 className="text-base font-extrabold text-slate-900">
            Wilayah & Tempat Aman
          </h3>
          <div className="mt-3 space-y-2.5">
            {wilayahAmanList.map((item) => (
              <div
                key={item.id}
                className="rounded-xl border border-emerald-200/80 bg-emerald-50/60 p-3.5"
              >
                <p className="text-xs font-bold text-emerald-950 sm:text-sm">
                  {item.nama}
                </p>
                <p className="mt-1 text-xs text-emerald-800">
                  {item.keterangan}
                </p>
              </div>
            ))}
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
                Titik Jalan Rusak Terverifikasi
              </p>
              {roadReportsError ? (
                <p role="status" className="mt-1.5 text-xs text-red-700 sm:text-sm">
                  Informasi laporan jalan sementara tidak tersedia.
                </p>
              ) : jalanRusakList.length === 0 ? (
                <p className="mt-1.5 text-xs text-slate-500 sm:text-sm">
                  Belum ada titik jalan rusak terverifikasi di kawasan ini.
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