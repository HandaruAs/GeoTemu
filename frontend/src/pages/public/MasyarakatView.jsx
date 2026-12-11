export default function MasyarakatView({
  fase,
  setFase,
  poskoList,
  jalanRusakList,
  magma,
  mapSlot,
}) {
  const jalurAmanSemua = poskoList.flatMap((p) =>
    (p.jalurAman || []).map((jalur, idx) => ({
      id: `${p.id}-${idx}`,
      jalur,
      poskoNama: p.nama,
    }))
  );

  return (
    <div className="grid items-start gap-5 lg:grid-cols-12">
      {/* Kolom Kiri: Peta Tetap Menempel Saat Halaman Di-scroll */}
      <div className="lg:sticky lg:top-5 lg:col-span-8 lg:self-start">
        {mapSlot}
      </div>

      {/* Kolom Kanan: Informasi Bergulir ke Bawah */}
      <div className="space-y-4 lg:col-span-4">
        {/* Situasi Kejadian */}
        <div className="rounded-2xl border border-slate-200/90 bg-white/95 p-5 shadow-2xs">
          <h2 className="text-base font-extrabold text-slate-900">
            Situasi Kejadian
          </h2>
          <p className="mt-1 text-xs leading-relaxed text-slate-500 sm:text-sm">
            Pilih kondisi yang sedang berlangsung di kawasan.
          </p>

          <div className="mt-3.5 grid grid-cols-3 gap-1.5 rounded-xl bg-slate-100 p-1 text-xs font-bold sm:text-sm">
            {[
              { id: "sebelum", label: "Sebelum" },
              { id: "saat", label: "Saat" },
              { id: "setelah", label: "Setelah" },
            ].map((item) => (
              <button
                key={item.id}
                type="button"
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

          {magma && (
            <div className="mt-4 rounded-xl border border-slate-200/80 bg-slate-50/90 p-3.5">
              <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-bold text-slate-900 sm:text-sm">
                  Kabar Terbaru
                </span>
                <span className="text-xs text-slate-500">{magma.updatedAt}</span>
              </div>
              <p className="mt-1.5 text-xs leading-relaxed text-slate-700 sm:text-sm">
                {fase === "saat"
                  ? magma.catatanSaatKejadian || magma.rekomendasi
                  : fase === "setelah"
                  ? magma.catatanPascaKejadian || magma.rekomendasi
                  : magma.rekomendasi}
              </p>
            </div>
          )}
        </div>

        {/* Status Posko */}
        <div className="rounded-2xl border border-slate-200/90 bg-white/95 p-5 shadow-2xs">
          <div className="flex items-center justify-between">
            <h3 className="text-base font-extrabold text-slate-900">Status Posko</h3>
            <span className="text-xs font-semibold text-slate-500">
              {poskoList.length} posko
            </span>
          </div>

          <div className="mt-3.5 space-y-3">
            {poskoList.map((posko) => (
              <div
                key={posko.id}
                className="rounded-xl border border-slate-200/70 bg-slate-50/80 p-3.5"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="text-sm font-bold text-slate-900">{posko.nama}</span>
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
                <p className="mt-1 text-xs text-slate-500">Kontak: {posko.kontak}</p>
                {posko.stok && <p className="mt-1 text-xs text-slate-600">Stok bantuan: {posko.stok}</p>}
              </div>
            ))}
          </div>
        </div>

        {/* Jalur Aman dan Jalan Rusak Terverifikasi */}
        <div className="rounded-2xl border border-slate-200/90 bg-white/95 p-5 shadow-2xs">
          <h3 className="text-base font-extrabold text-slate-900">
            {fase === "sebelum"
              ? "Jalur Menuju Posko"
              : "Jalur Aman dan Jalan Rusak Terverifikasi"}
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
                    : "Aman tanpa laporan kerusakan"}
                </p>
              </div>
            ))}
          </div>

          {fase !== "sebelum" && (
            <div className="mt-4 border-t border-slate-200/80 pt-4">
              <p className="text-xs font-bold text-red-800 sm:text-sm">
                Titik Jalan Rusak Terverifikasi
              </p>
              {jalanRusakList.length === 0 ? (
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
      </div>
    </div>
  );
}
