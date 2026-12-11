import MagmaPixelCorner from "./MagmaPixelCorner";

export default function QuickLanding({ magma, onEnterApp }) {
  return (
    <div className="relative flex min-h-screen flex-col justify-between overflow-hidden px-4 py-6">
      <MagmaPixelCorner position="top-right" />
      <MagmaPixelCorner position="bottom-left" />

      {/* Top mini bar */}
      <div className="relative z-10 mx-auto flex w-full max-w-6xl items-center justify-between">
        <div className="inline-flex items-center gap-2 rounded-lg border border-slate-200 bg-white/90 px-3 py-1.5 text-xs font-semibold text-slate-700 shadow-2xs backdrop-blur-xs">
          <span className="h-2 w-2 rounded-xs bg-red-600" />
          MAGMA INDONESIA · PVMBG API
        </div>
        <button
          type="button"
          onClick={() => onEnterApp("masyarakat")}
          className="rounded-lg border border-slate-200 bg-white/90 px-3.5 py-1.5 text-xs font-semibold text-slate-700 transition hover:border-slate-300 hover:bg-slate-50"
        >
          Lewati ke Peta →
        </button>
      </div>

      {/* Hero Center */}
      <main className="relative z-10 mx-auto my-auto max-w-2xl text-center">
        <div className="mx-auto mb-5 flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-red-600 to-orange-500 text-xl font-extrabold text-white shadow-md">
          GT
        </div>

        <div className="mb-3 inline-flex items-center gap-2 rounded-full border border-amber-300 bg-amber-50 px-3.5 py-1 text-xs font-semibold text-amber-950">
          <span className="h-2 w-2 rounded-full bg-amber-500" />
          Status Terpantau: {magma?.status || "Aktif"}
        </div>

        <h1 className="text-3xl font-extrabold tracking-tight text-slate-900 sm:text-5xl">
          Tanggap Bencana Geologi{" "}
          <span className="text-red-600">dengan GeoTemu</span>
        </h1>

        <p className="mx-auto mt-3 max-w-xl text-sm leading-relaxed text-slate-600 sm:text-base">
          Pantau rekomendasi resmi MAGMA, status posko, jalur akses aman, dan laporan kerusakan jalan terverifikasi secara real-time.
        </p>

        {/* Tombol Cepat Darurat */}
        <div className="mt-7 flex flex-col items-center justify-center gap-3 sm:flex-row">
          <button
            type="button"
            onClick={() => onEnterApp("masyarakat")}
            className="w-full rounded-xl bg-red-600 px-6 py-3.5 text-sm font-bold text-white shadow-sm transition hover:bg-red-700 sm:w-auto"
          >
            Buka Peta & Info Darurat (Tanpa Login)
          </button>

          <button
            type="button"
            onClick={() => onEnterApp("relawan")}
            className="w-full rounded-xl border border-slate-300 bg-white px-5 py-3.5 text-sm font-semibold text-slate-800 transition hover:bg-slate-50 sm:w-auto"
          >
            Portal Relawan / Lapor Jalan
          </button>
        </div>

        <p className="mt-5 text-[11px] text-slate-500">
          Sumber data kebencanaan: <strong>MAGMA Indonesia, PVMBG</strong> · Bukan kanal peringatan resmi PVMBG.
        </p>
      </main>

      {/* Footer ringkas */}
      <footer className="relative z-10 mx-auto flex w-full max-w-6xl items-center justify-between text-[11px] font-medium text-slate-400">
        <span>GeoTemu GIS · Hackathon MAGMA 2026</span>
        <span>Akses Cepat Sebelum · Saat · Pasca Kejadian</span>
      </footer>
    </div>
  );
}