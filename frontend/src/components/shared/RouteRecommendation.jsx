import { useEffect, useState } from "react";

const demoOrigin = { lat: -8.125, lng: 113.98 };
const demoClosure = { lat: -8.127, lng: 113.984 };

export default function RouteRecommendation({ area, selectedCoords, roads, onRoute }) {
  const [search, setSearch] = useState(null);
  const [result, setResult] = useState(null);
  const [demoClosed, setDemoClosed] = useState(false);
  const active = search?.area === area ? search : null;
  const blockers = roads.filter((road) => road.statusPerbaikan !== "Dapat Dilalui")
    .filter((road) => Number.isFinite(road.lat) && Number.isFinite(road.lng))
    .map(({ lat, lng }) => ({ lat, lng }));
  const payload = active && JSON.stringify({
    ...active,
    blocked: active.demo ? (demoClosed ? [demoClosure] : []) : blockers,
  });

  useEffect(() => {
    onRoute(null);
    if (!payload) return;
    const controller = new AbortController();

    async function requestRecommendation() {
      try {
        const response = await fetch("/api/routing/recommendations", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: payload,
          signal: AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]),
        });
        if (!response.ok) {
          const errorBody = await response.json().catch(() => null);
          throw new Error(errorBody?.error?.message || "Rekomendasi gagal dimuat.");
        }
        const body = await response.json();
        if (controller.signal.aborted) return;
        const best = body.data.routes[0];
        setResult({ payload, best });
        if (best) onRoute({ ...best, demo: body.data.demo, area });
      } catch (error) {
        if (!controller.signal.aborted) {
          setResult({
            payload,
            error: error.name === "TimeoutError" ? "Permintaan rekomendasi melewati batas waktu." : error.message,
          });
        }
      }
    }

    requestRecommendation();
    return () => controller.abort();
  }, [area, payload, onRoute]);

  const current = payload && result?.payload === payload ? result : null;
  const buttonStyle = "rounded-lg border border-violet-300 bg-violet-50 px-3 py-1.5 text-xs font-bold text-violet-900 disabled:opacity-50";

  return (
    <div className="my-3 space-y-2 rounded-xl border border-violet-200 bg-white p-3 text-sm">
      <h4 className="font-bold">Rekomendasi posko dan rute</h4>
      <p className="text-xs text-slate-600">
        Pilih titik berangkat di peta. Tinjau kandidat dan cocokkan dengan arahan petugas sebelum pengantaran.
      </p>
      <div className="flex flex-wrap gap-2">
        <button type="button" className={buttonStyle} disabled={!selectedCoords}
          onClick={() => setSearch({ area, origin: selectedCoords, demo: false })}>
          Cari rekomendasi dari titik ini
        </button>
        {import.meta.env.DEV && area === "raung" && (
          <button type="button" className={buttonStyle}
            onClick={() => { setDemoClosed(false); setSearch({ area, origin: demoOrigin, demo: true }); }}>
            Jalankan simulasi ML
          </button>
        )}
        {active?.demo && (
          <button type="button" className={buttonStyle} disabled={demoClosed}
            onClick={() => setDemoClosed(true)}>
            Konfirmasi rusak · Jalur Timur
          </button>
        )}
      </div>
      {active?.demo && (
        <p className="text-xs font-semibold text-violet-900">Simulasi memakai posko, rute, dan data pelatihan sintetis.</p>
      )}
      <div role="status">
        {active && !current && <p>Menghitung rekomendasi…</p>}
        {current?.error && <p>{current.error}</p>}
        {current && !current.error && !current.best && <p>Belum ada rute dalam data untuk titik awal dan kondisi jalan ini.</p>}
        {current?.best && (
          <p>
            <strong>{current.best.shelter}</strong> · {current.best.name} · {current.best.distance_km.toFixed(1)} km
            <span className="block text-xs text-slate-600">
              Peringkat ML memakai panjang rute dan jumlah titik penutupan di sekitarnya.
            </span>
            {!active.demo && (
              <span className="block text-xs text-slate-600">
                Kandidat rute belum diperiksa terhadap batas kawasan dan pembatasan resmi MAGMA.
              </span>
            )}
          </p>
        )}
      </div>
    </div>
  );
}
