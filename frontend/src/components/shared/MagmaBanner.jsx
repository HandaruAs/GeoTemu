export default function MagmaBanner({ magma, fase }) {
  if (!magma) return null;

  return (
    <section className="rounded-2xl border border-amber-200/90 bg-white/95 p-4 shadow-2xs">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
        <div className="flex flex-wrap items-center gap-2">
          <span className="rounded-lg bg-red-600 px-3 py-1 text-xs font-bold text-white">
            {magma.status}
          </span>
          <span className="text-xs font-bold text-slate-800">
            Kabar & Rekomendasi Terkini
          </span>
        </div>

        <div className="text-xs text-slate-500">
          Sumber: <strong className="text-slate-700">{magma.sumber}</strong> · Diperbarui:{" "}
          <strong className="text-slate-700">{magma.updatedAt}</strong>
        </div>
      </div>

      <p className="mt-3 text-xs leading-relaxed text-slate-700 sm:text-sm">
        {magma.rekomendasi}
      </p>

      {fase === "saat" && magma.catatanSaatKejadian && (
        <div className="mt-2.5 rounded-xl border border-red-200 bg-red-50/80 px-3.5 py-2 text-xs text-red-900">
          <strong>Saat Kejadian:</strong> {magma.catatanSaatKejadian}
        </div>
      )}

      {fase === "setelah" && magma.catatanPascaKejadian && (
        <div className="mt-2.5 rounded-xl border border-orange-200 bg-orange-50/80 px-3.5 py-2 text-xs text-orange-950">
          <strong>Setelah Kejadian:</strong> {magma.catatanPascaKejadian}
        </div>
      )}

      <p className="mt-3 text-[11px] text-slate-500">
        GeoTemu menampilkan informasi kebencanaan dari <strong>MAGMA Indonesia, PVMBG</strong> dan{" "}
        <strong className="text-slate-700">bukan merupakan kanal peringatan resmi PVMBG</strong>.
      </p>
    </section>
  );
}