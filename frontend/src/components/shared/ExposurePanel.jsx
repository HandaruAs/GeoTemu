const format = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 });
const km = (value) => value > 0 && value < .01 ? "<0,01" : format.format(value);

export default function ExposurePanel({ analysis, basis, status = {}, onInspect }) {
  const readyPoskos = status.poskos === "ready";
  const readyRoutes = status.routes === "ready";
  return <div className="exposure-panel">
    <span className="hud-eyebrow">ANALISIS GEOTEMU</span>
    <h3>Paparan akses & posko</h3>
    {!analysis.available ? <p className="hud-note">Analisis area belum tersedia: lapisan ini hanya memiliki titik atau garis acuan, belum memiliki batas area. Paparan tidak dihitung dari titik tersebut.</p> : <>
      <p className="exposure-basis">Terhadap <strong>{basis?.label || "geometri yang ditampilkan"}</strong>.</p>
      <div className="exposure-stats" aria-label="Hasil analisis paparan">
        <div><b>{readyPoskos ? analysis.poskos.length : "—"}</b><span>Posko beririsan</span><small>{readyPoskos ? `Dari ${analysis.checkedPoskos} titik valid` : status.poskos === "error" ? "Data gagal dimuat" : "Memuat data posko…"}</small></div>
        <div><b>{readyRoutes ? analysis.routes.length : "—"}</b><span>Rute beririsan</span><small>{readyRoutes ? `Dari ${analysis.checkedRoutes} rute valid` : status.routes === "error" ? "Data gagal dimuat" : "Memuat data rute…"}</small></div>
        <div><b>{readyRoutes ? km(analysis.insideKm) : "—"}<em> km</em></b><span>Panjang dalam / pada batas</span><small>{readyRoutes ? `Dari ${km(analysis.totalKm)} km rute diperiksa` : "Menunggu data rute"}</small></div>
        <div><b>{km(analysis.areaKm2)}<em> km²</em></b><span>Luas geometri</span><small>{basis?.approximate ? "Batas acuan / perkiraan" : "Luas hasil hitung poligon"}</small></div>
      </div>
      {(analysis.skippedRoutes > 0 || analysis.skippedPoskos > 0) && <p className="hud-note">Tidak dapat diperiksa: {analysis.skippedPoskos} posko dan {analysis.skippedRoutes} rute karena koordinat atau geometri tidak valid.</p>}
      {readyPoskos && analysis.poskos.length > 0 && <div className="exposure-results"><h4>Posko untuk ditinjau</h4><ul>{analysis.poskos.map((posko, i) => <li key={posko.id ?? i}>
        <button type="button" onClick={() => onInspect(posko)}><span><strong>{posko.nama || posko.name || "Posko tanpa nama"}</strong><small>{posko.status || "Status belum tersedia"} · titik berada dalam / pada batas area</small></span><span aria-hidden="true">⌖</span></button>
      </li>)}</ul></div>}
      {readyRoutes && analysis.routes.length > 0 && <div className="exposure-results"><h4>Rute untuk ditinjau</h4><ul>{analysis.routes.map((route) => <li key={route.key}>
        <button type="button" onClick={() => onInspect(route)}><span><strong>{route.name || "Rute tanpa nama"}</strong><small>{route.boundaryOnly ? "Menyentuh batas; tanpa panjang terukur di dalam" : `${km(route.insideKm)} dari ${km(route.totalKm)} km · ${format.format(route.share * 100)}%`}</small>
          {route.status_label && <small>Laporan jalan: {route.status_label}</small>}</span><span aria-hidden="true">⌖</span></button>
        {!route.boundaryOnly && <span className="exposure-progress" aria-hidden="true"><span style={{ width: `${route.share * 100}%` }} /></span>}
      </li>)}</ul></div>}
      {readyPoskos && readyRoutes && !analysis.poskos.length && !analysis.routes.length && <p className="exposure-empty">{analysis.checkedPoskos + analysis.checkedRoutes === 0
        ? "Belum ada posko atau rute berkoordinat yang dapat diperiksa di kawasan ini."
        : "Tidak ditemukan perpotongan pada data yang berhasil diperiksa. Ini bukan penetapan kondisi aman."}</p>}
      <p className="hud-note">Perpotongan spasial menunjukkan objek yang perlu ditinjau. Hasil ini tidak menyatakan jalan terputus atau posko tidak aman. Garis kuning menandai bagian rute yang beririsan.</p>
    </>}
    <p className="hud-footnote">Cakupan hanya data yang dimuat dalam sesi ini; tidak mewakili seluruh jalan, posko, atau desa. Batas desa belum terhubung. Lapisan historis dan simulasi bukan kondisi kejadian saat ini.</p>
  </div>;
}
