import IndonesiaMapBackdrop from "./IndonesiaMapBackdrop";

export default function QuickLanding({ magma, onEnterApp }) {
  return (
    <div className="relative flex min-h-screen w-full flex-col justify-between overflow-hidden px-4 py-6 sm:px-8">
      <IndonesiaMapBackdrop />

      {/* Bar Atas: Akses Relawan di Pojok Kanan Atas */}
      <div className="relative z-10 flex w-full items-center justify-between">
        <div className="flex items-center gap-2.5">
          <span className="text-lg font-extrabold tracking-tight text-slate-900">
            GeoTemu
          </span>
          <span className="hidden rounded-md border border-red-200 bg-red-50/90 px-2.5 py-0.5 text-xs font-semibold text-red-700 sm:inline-block">
            MAGMA · PVMBG
          </span>
        </div>

        <button
          type="button"
          onClick={() => onEnterApp("relawan")}
          className="cursor-pointer rounded-xl border border-slate-300 bg-white/95 px-4 py-2 text-xs font-bold text-slate-800 shadow-2xs transition hover:border-slate-400 hover:bg-white"
        >
          Akses Relawan dan Lapor Jalan
        </button>
      </div>

      {/* Konten Utama: Fokus ke Masyarakat */}
      <main className="relative z-10 mx-auto my-auto max-w-2xl text-center">
        <div className="inline-flex items-center gap-2 rounded-full border border-amber-300 bg-amber-50/95 px-3.5 py-1 text-xs font-semibold text-amber-950 shadow-2xs">
          <span className="h-2 w-2 rounded-full bg-red-600" />
          Status Terpantau: {magma?.status || "Aktif"}
        </div>

        <h1 className="mt-4 text-3xl font-extrabold tracking-tight text-slate-900 sm:text-5xl">
          Pantau Posko dan Jalur Aman Bencana Geologi
        </h1>

        <p className="mx-auto mt-3.5 max-w-xl text-sm leading-relaxed text-slate-600 sm:text-base">
          Lihat status rekomendasi resmi, posko yang buka, jalur aman dilalui, serta titik jalan rusak terverifikasi secara cepat dan jelas.
        </p>

        <div className="mt-7 flex justify-center">
          <button
            type="button"
            onClick={() => onEnterApp("masyarakat")}
            className="cursor-pointer rounded-xl bg-red-600 px-7 py-3.5 text-sm font-bold text-white shadow-sm transition hover:bg-red-700"
          >
            Ketahui Informasi Status Terbaru
          </button>
        </div>

        <p className="mt-5 text-xs text-slate-500">
          Sumber data kebencanaan: <strong>MAGMA Indonesia, PVMBG</strong> · GeoTemu bukan kanal peringatan resmi PVMBG.
        </p>
      </main>

      <footer className="relative z-10 flex w-full flex-wrap items-center justify-between gap-2 text-xs text-slate-500">
        <span>GeoTemu · Informasi Posko dan Akses Kawasan</span>
        <span>Sebelum · Saat · Setelah Kejadian</span>
      </footer>
    </div>
  );
}