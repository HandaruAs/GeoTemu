import { useEffect, useState } from "react";

async function getData(path, signal) {
  const response = await fetch(path, { signal });
  if (!response.ok) throw new Error(`HTTP ${response.status}`);
  const { data } = await response.json();
  return data;
}

export function useLiveGeoTemu(area) {
  const [bulletin, setBulletin] = useState(null);
  const [poskos, setPoskos] = useState(null);
  const [risk, setRisk] = useState(null);
  const [zones, setZones] = useState(null);

  useEffect(() => {
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(18000)]);
    const query = encodeURIComponent(area);

    getData(`/api/magma/${query}`, signal)
      .then((data) => setBulletin({ area, data }))
      .catch(() => {
        if (!controller.signal.aborted) setBulletin({ area, error: true });
      });

    getData(`/api/poskos?area=${query}`, signal)
      .then((rows) => setPoskos({
        area,
        data: rows.map((row) => ({
          id: row.id,
          areaId: row.area,
          nama: row.name,
          lokasi: row.address,
          kontak: row.phone,
          status: row.operational_status === "open" ? "Buka" : "Tutup",
          lat: row.lat,
          lng: row.lng,
          stok: row.stock_note,
          updatedAt: row.updated_at,
        })),
      }))
      .catch(() => {
        if (!controller.signal.aborted) setPoskos({ area, error: true });
      });

    getData(`/api/research/volcano-risk/${query}`, signal)
      .then((data) => {
        if (!controller.signal.aborted) setRisk({ area, data });
      })
      .catch(() => {
        if (!controller.signal.aborted) setRisk({ area, error: true });
      });

    getData(`/api/research/magma-zones/${query}`, signal)
      .then((data) => {
        if (!controller.signal.aborted) setZones({ area, data });
      })
      .catch(() => {
        if (!controller.signal.aborted) setZones({ area, error: true });
      });

    return () => controller.abort();
  }, [area]);

  return {
    bulletin: bulletin?.area === area ? bulletin : null,
    poskos: poskos?.area === area ? poskos : null,
    risk: risk?.area === area ? risk : null,
    zones: zones?.area === area ? zones : null,
  };
}
