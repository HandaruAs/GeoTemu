import AnimatedAccordion from "../ui/AnimatedAccordion";

export default function MagmaBanner({ magma, notice, fase, compact = false }) {
  if (!magma) return null;

  const zone = magma.kind === "zone";
  const isUnavailable = !magma.status || /sementara tidak tersedia/i.test(magma.status);
  const badgeText = isUnavailable ? "Belum tersedia" : magma.status;
  const note =
    fase === "saat"
      ? notice?.catatanSaatKejadian
      : fase === "setelah"
      ? notice?.catatanPascaKejadian
      : notice?.rekomendasi;

  const recommendation = magma.rekomendasi && (
    <p className="mt-3 whitespace-pre-line text-xs leading-relaxed text-slate-700 sm:text-sm">
      {magma.rekomendasi}
    </p>
  );

  if (compact) {
    return (
      <section aria-label="Informasi MAGMA" className="geotemu-map-card geotemu-map-bulletin volcano-bulletin">
        <div className="volcano-section-heading">
          <div>
            <h2>{zone ? "Informasi kawasan" : "Laporan aktivitas"}</h2>
            <p>{magma.sumber || "MAGMA Indonesia, PVMBG"}</p>
          </div>
          <span
            className="volcano-status"
            style={{ backgroundColor: "#fee2e2", color: "#991b1b" }}
            data-level={/IV|Awas/i.test(magma.status) ? "4" : /III|Siaga/i.test(magma.status) ? "3" : /II|Waspada/i.test(magma.status) ? "2" : "1"}
          >
            {badgeText}
          </span>
        </div>
        {isUnavailable && (
          <p className="volcano-data-note" style={{ color: "#991b1b" }}>
            MAGMA sementara tidak tersedia.
          </p>
        )}
        {magma.updatedAt && (
          <p className="volcano-report-date">
            {zone ? "Diambil " : "Tanggal laporan "}
            <strong>{magma.updatedAt}</strong>
          </p>
        )}
        {recommendation && (
          <AnimatedAccordion title={zone ? "Keterangan zonasi MAGMA" : "Rekomendasi PVMBG"}>
            {recommendation}
          </AnimatedAccordion>
        )}
        {zone && <p className="volcano-data-note">Laporan aktivitas dan rekomendasi MAGMA belum tersedia.</p>}
        {magma.stale && <p className="volcano-data-note">Menampilkan data tersimpan. Pembaruan MAGMA tertunda.</p>}
        {notice && (
          <p className="volcano-data-note">
            <strong>Catatan koordinator (sesi ini)</strong> · {notice.status} {note || notice.rekomendasi}
          </p>
        )}
        <p className="volcano-attribution">
          Bersumber dari <strong>MAGMA Indonesia, PVMBG</strong>. GeoTemu <strong>bukan kanal peringatan resmi PVMBG</strong>.
        </p>
      </section>
    );
  }

  return (
    <section aria-label="Informasi MAGMA" className="rounded-2xl border border-red-200/90 bg-white/95 p-4 shadow-2xs">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
        <div className="flex flex-wrap items-center gap-2">
          <span className="rounded-lg bg-red-600 px-3 py-1 text-xs font-bold text-white">
            {badgeText}
          </span>
          <span className="text-xs font-bold text-slate-800">
            {zone ? "Kawasan Rawan Bencana di titik pusat peta" : "Laporan aktivitas gunung api"}
          </span>
        </div>

        {magma.kind && (
          <div className="text-xs text-slate-500">
            {magma.sumber} · {zone ? "Diambil " : "Tanggal laporan "}
            <strong className="whitespace-nowrap text-slate-700">{magma.updatedAt}</strong>
          </div>
        )}
      </div>

      {isUnavailable && (
        <p className="mt-2 text-xs font-medium text-red-700">
          MAGMA sementara tidak tersedia.
        </p>
      )}

      {recommendation}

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