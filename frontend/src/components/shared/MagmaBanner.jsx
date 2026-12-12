export default function MagmaBanner({ magma, notice, fase }) {
  const zone = magma.kind === "zone";
  const note = fase === "saat" ? notice?.catatanSaatKejadian
    : fase === "setelah" ? notice?.catatanPascaKejadian : notice?.rekomendasi;

  return (
    <section className="rounded-2xl border border-amber-200/90 bg-white/95 p-4 shadow-2xs">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
        <div className="flex flex-wrap items-center gap-2">
          <span className="rounded-lg bg-red-600 px-3 py-1 text-xs font-bold text-white">
            {magma.status}
          </span>
          <span className="text-xs font-bold text-slate-800">
            {zone ? "Kawasan Rawan Bencana di titik pusat peta" : "Laporan Aktivitas Gunung Api"}
          </span>
        </div>

        {magma.kind && (
          <div className="text-xs text-slate-500">
            {magma.sumber} · {zone ? "Diambil " : "Tanggal laporan "}
            <strong className="text-slate-700">{magma.updatedAt}</strong>
          </div>
        )}
      </div>

      <p className="mt-3 whitespace-pre-line text-xs leading-relaxed text-slate-700 sm:text-sm">
        {magma.rekomendasi}
      </p>

      {zone && (
        <p className="mt-2 text-xs text-slate-500">Laporan aktivitas dan rekomendasi MAGMA belum tersedia.</p>
      )}
      {magma.stale && (
        <p className="mt-2 text-xs text-amber-800">Menampilkan data tersimpan. Pembaruan MAGMA tertunda.</p>
      )}
      {notice && (
        <div className="mt-2.5 rounded-xl border border-orange-200 bg-orange-50/80 px-3.5 py-2 text-xs text-orange-950">
          <strong>Catatan koordinator (sesi ini)</strong> · {notice.status} {note || notice.rekomendasi}
        </div>
      )}

      <p className="mt-3 text-[11px] text-slate-500">
        GeoTemu menampilkan informasi kebencanaan dari <strong>MAGMA Indonesia, PVMBG</strong> dan{" "}
        <strong className="text-slate-700">bukan merupakan kanal peringatan resmi PVMBG</strong>.
      </p>
    </section>
  );
}
