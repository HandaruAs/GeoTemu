import { useEffect, useMemo, useRef, useState } from "react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import { magmaRunout, magmaRunoutCenters } from "../../data/magmaRunout";

const DEFAULT_CENTER = [-8.125, 113.98];
const DEFAULT_ZOOM = 12;
const EMPTY = [];
const ERUPTION_HAZARDS = [
  { name: "Awan panas", pattern: /awan panas/i, color: "#b91c1c" },
  { name: "Aliran lava", pattern: /aliran lava/i, color: "#c2410c" },
  { name: "Guguran lava pijar", pattern: /guguran lava pijar/i, color: "#854d0e" },
  { name: "Lahar", pattern: /lahar/i, color: "#1d4ed8" },
  { name: "Hujan abu", pattern: /hujan abu/i, color: "#475569" },
  { name: "Lontaran atau guguran batu pijar", pattern: /batu pijar/i, color: "#7e22ce" },
  { name: "Gas beracun", pattern: /gas beracun/i, color: "#0f766e" },
];
const ROCK_HAZARD = ERUPTION_HAZARDS[5];
const kmFormatter = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 });

function historicalDistance(hazard, reports) {
  return reports.reduce((distance, report) =>
    report.hazard === hazard.name ? Math.max(distance, report.toKm) : distance, 0);
}

function hasCoordinates(point) {
  return Number.isFinite(point?.lat) && Number.isFinite(point?.lng);
}

function hazardRadius(hazard, reports, points, center, restriction) {
  if (hazard === ROCK_HAZARD && restriction) {
    return { meters: restriction.meters, center: [restriction.lat, restriction.lng], source: "Pembatasan PVMBG" };
  }
  if (!center) return null;
  const km = historicalDistance(hazard, reports);
  if (km) {
    const advisory = reports.some((report) => report.hazard === hazard.name && report.toKm === km && report.advisory);
    return { meters: km * 1000, center, source: advisory ? "Acuan koridor historis" : "Jarak pengamatan" };
  }
  const distances = points
    .filter((point) => hasCoordinates(point) && hazard.pattern.test(point.description))
    .map((point) => L.latLng(center).distanceTo([point.lat, point.lng]));
  const meters = Math.max(0, ...distances);
  return meters > 0 ? { meters, center, source: "Jarak ke titik KRB terjauh yang diperiksa", sampled: true } : null;
}

function escapeHTML(value = "") {
  return String(value).replace(/[&<>"']/g, (char) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  })[char]);
}

function createFallbackGridLayer() {
  const GridFallback = L.GridLayer.extend({
    createTile(coords) {
      const tile = document.createElement("div");
      tile.className = "border border-slate-200 bg-slate-50 p-2 text-xs text-slate-500";
      tile.setAttribute("aria-hidden", "true");
      tile.textContent = `Grid z:${coords.z} (${coords.x}, ${coords.y})`;
      return tile;
    },
  });

  return new GridFallback({ zIndex: 0 });
}

export default function GeoMapCanvas({
  wilayah,
  onSelectHazardArea,
  magmaZone,
  impactZones,
  magmaRadius,
  magmaRecommendation,
  researchRisk,
  poskoList = [],
  jalanRusakList = [],
  routeCoords = [],
  recommendedRoute,
  targetCoords = null,
  selectedCoords,
  onSelectCoords,
  allowPick = false,
  heightClass = "h-[540px] lg:h-[640px]",
}) {
  const mapContainerRef = useRef(null);
  const mapInstanceRef = useRef(null);
  const layersGroupRef = useRef(null);
  const radiusBoundsRef = useRef(null);
  const [tileError, setTileError] = useState(false);
  const [hazardFilter, setHazardFilter] = useState("");
  const [latitude, longitude] = wilayah?.center ?? DEFAULT_CENTER;
  const zoom = wilayah?.zoom ?? DEFAULT_ZOOM;
  const runoutReports = magmaRunout[wilayah?.id] ?? EMPTY;
  const runoutCenter = magmaRunoutCenters[wilayah?.id];
  const points = impactZones?.points ?? EMPTY;
  const selectedHazard = ERUPTION_HAZARDS.find(({ name }) => name === hazardFilter);
  const visibleReports = selectedHazard
    ? runoutReports.filter(({ hazard }) => hazard === selectedHazard.name)
    : runoutReports;
  const rockRestriction = /radius[^.\n]+karena[^.\n]*batu\s*\(?pijar/i.test(magmaRecommendation ?? "");
  const showOfficialRadius = !selectedHazard && !rockRestriction;
  const visibleHazards = useMemo(() => {
    const hazards = selectedHazard ? [selectedHazard] : ERUPTION_HAZARDS;
    return hazards.map((hazard) => ({
      ...hazard,
      radius: hazardRadius(hazard, runoutReports, points, runoutCenter, rockRestriction ? magmaRadius : null),
    }));
  }, [magmaRadius, points, rockRestriction, runoutCenter, runoutReports, selectedHazard]);

  useEffect(() => {
    const container = mapContainerRef.current;
    const map = L.map(container);
    L.control.scale({ imperial: false }).addTo(map);
    const fallback = createFallbackGridLayer();
    const basemap = L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a>',
      maxZoom: 19,
      referrerPolicy: "strict-origin-when-cross-origin",
    });
    let batchHasError = false;

    basemap.on({
      loading() {
        batchHasError = false;
      },
      tileerror() {
        batchHasError = true;
        setTileError(true);
        if (!map.hasLayer(fallback)) fallback.addTo(map);
      },
      load() {
        if (batchHasError) return;
        fallback.remove();
        setTileError(false);
      },
    });
    basemap.addTo(map);
    layersGroupRef.current = L.layerGroup().addTo(map);
    mapInstanceRef.current = map;

    const observer = new ResizeObserver(() => {
      map.invalidateSize({ pan: false, debounceMoveend: true });
    });
    observer.observe(container);

    return () => {
      observer.disconnect();
      basemap.off();
      map.remove();
      layersGroupRef.current = null;
      mapInstanceRef.current = null;
    };
  }, []);

  useEffect(() => {
    const map = mapInstanceRef.current;
    if (!map) return;

    const handleClick = (e) => {
      if (allowPick && typeof onSelectCoords === "function") {
        onSelectCoords({ lat: e.latlng.lat, lng: e.latlng.lng });
      }
    };

    map.on("click", handleClick);
    return () => {
      map.off("click", handleClick);
    };
  }, [allowPick, onSelectCoords]);

  useEffect(() => {
    mapInstanceRef.current.setView([latitude, longitude], zoom);
  }, [latitude, longitude, zoom]);

  useEffect(() => {
    if (!magmaZone || !wilayah || points.length) return;
    const label = document.createElement("span");
    label.className = "block w-max -translate-x-1/2 whitespace-nowrap rounded-full border-2 border-white bg-violet-800 px-3 py-1.5 text-xs font-bold text-white shadow-md";
    label.textContent = magmaZone.status;

    const marker = L.marker([latitude, longitude], {
      title: "Lihat zonasi MAGMA di titik ini",
      icon: L.divIcon({
        className: "geotemu-magma-point",
        html: label,
        iconSize: [1, 1],
        popupAnchor: [0, -7],
      }),
    })
      .bindPopup(
        `<strong>${escapeHTML(magmaZone.status)}</strong><br/>${escapeHTML(magmaZone.rekomendasi)}<br/>` +
        "Klasifikasi untuk titik ini · MAGMA Indonesia, PVMBG" +
        (magmaZone.stale ? "<br/>Pembaruan MAGMA tertunda." : "")
      )
      .addTo(mapInstanceRef.current);

    return () => marker.remove();
  }, [latitude, longitude, wilayah, magmaZone, points.length]);

  useEffect(() => {
    if (!onSelectHazardArea) return;
    const map = mapInstanceRef.current;
    const layer = L.featureGroup().addTo(map);
    if (showOfficialRadius && hasCoordinates(magmaRadius) && magmaRadius.meters > 0) {
      L.circle([magmaRadius.lat, magmaRadius.lng], {
        radius: magmaRadius.meters,
        color: "#111827",
        weight: 3,
        dashArray: "6 5",
        fill: false,
        interactive: false,
      }).addTo(layer);
    }
    const overlapping = new Map();
    for (const hazard of visibleHazards) {
      if (!hazard.radius) continue;
      const key = [...hazard.radius.center, hazard.radius.meters].join(",");
      if (!overlapping.has(key)) overlapping.set(key, []);
      overlapping.get(key).push(hazard);
    }
    for (const group of overlapping.values()) {
      group.forEach(({ radius, color, name }, index) => {
        L.circle(radius.center, {
          radius: radius.meters,
          color,
          weight: 4,
          dashArray: group.length > 1 ? `8 ${8 * (group.length - 1)}` : radius.sampled ? "2 7" : "6 5",
          dashOffset: String(-8 * index),
          fill: false,
        })
          .bindPopup(`<strong>${name} · ${kmFormatter.format(radius.meters / 1000)} km</strong><br/>${radius.source}`)
          .addTo(layer);
      });
    }
    const bounds = layer.getBounds();
    if (bounds.isValid()) {
      radiusBoundsRef.current = bounds;
      map.fitBounds(bounds, { padding: [24, 24], maxZoom: zoom, animate: false });
    }
    return () => {
      layer.remove();
      radiusBoundsRef.current = null;
    };
  }, [magmaRadius, onSelectHazardArea, showOfficialRadius, visibleHazards, zoom]);

  useEffect(() => {
    const group = layersGroupRef.current;
    group.clearLayers();

    poskoList.forEach((posko) => {
      if (!hasCoordinates(posko)) return;
      const isOpen = posko.status === "Buka";

      L.circleMarker([posko.lat, posko.lng], {
        pane: "markerPane",
        radius: 9,
        color: "#ffffff",
        weight: 2,
        fillColor: isOpen ? "#059669" : "#64748b",
        fillOpacity: 0.95,
      })
        .bindPopup(
          `<strong>${escapeHTML(posko.nama)}</strong><br/>Status Posko: <b>${escapeHTML(posko.status)}</b><br/>${escapeHTML(posko.lokasi)}`
        )
        .addTo(group);

      if (Array.isArray(posko.jalurAmanCoords) && posko.jalurAmanCoords.length > 1) {
        L.polyline(posko.jalurAmanCoords, {
          color: "#059669",
          weight: 4,
          opacity: 0.85,
        })
          .bindPopup(`Jalur akses menuju ${escapeHTML(posko.nama)}`)
          .addTo(group);
      }
    });

    jalanRusakList.forEach((jr) => {
      if (!hasCoordinates(jr)) return;

      L.circleMarker([jr.lat, jr.lng], {
        pane: "markerPane",
        radius: 9,
        color: "#ffffff",
        weight: 2,
        fillColor: "#dc2626",
        fillOpacity: 0.95,
      })
        .bindPopup(
          `<strong>${escapeHTML(jr.lokasi)}</strong><br/>Kondisi: <b>${escapeHTML(jr.statusPerbaikan)}</b> (${escapeHTML(jr.tingkat)})<br/>${escapeHTML(jr.catatan)}`
        )
        .addTo(group);
    });

    if (hasCoordinates(selectedCoords)) {
      L.circleMarker([selectedCoords.lat, selectedCoords.lng], {
        pane: "markerPane",
        radius: 8,
        color: "#0f172a",
        weight: 2,
        fillColor: "#facc15",
        fillOpacity: 0.95,
      })
        .bindPopup(
          `Lokasi dipilih:<br/>${selectedCoords.lat.toFixed(5)}, ${selectedCoords.lng.toFixed(5)}`
        )
        .addTo(group);
    }

    if (routeCoords.length > 1) {
      L.polyline(routeCoords, {
        color: "#2563eb",
        weight: 5,
        opacity: 0.9,
        dashArray: "10 8",
      })
        .bindPopup("Jalur akses yang ditandai Koordinator")
        .addTo(group);
    }

    if (recommendedRoute?.line.length > 1) {
      const { line, shelter, name, demo } = recommendedRoute;
      const title = demo ? "Kandidat rute simulasi ML" : "Kandidat rute untuk ditinjau";
      L.polyline(line, { color: "#7e22ce", weight: 6, bubblingMouseEvents: false })
        .bindPopup(`<strong>${title}</strong><br/>${escapeHTML(name)} · ${escapeHTML(shelter)}`)
        .addTo(group);
      L.circleMarker(line.at(-1), {
        pane: "markerPane",
        radius: 9,
        color: "#ffffff",
        weight: 2,
        fillColor: "#7e22ce",
        fillOpacity: 1,
        bubblingMouseEvents: false,
      })
        .bindPopup(escapeHTML(shelter))
        .addTo(group);
    }

    if (hasCoordinates(targetCoords)) {
      L.circleMarker([targetCoords.lat, targetCoords.lng], {
        pane: "markerPane",
        radius: 10,
        color: "#ffffff",
        weight: 3,
        fillColor: "#2563eb",
        fillOpacity: 0.95,
      })
        .bindPopup("Titik sasaran bantuan")
        .addTo(group);
    }
  }, [poskoList, jalanRusakList, selectedCoords, routeCoords, targetCoords, recommendedRoute]);

  function handleResetCenter() {
    const map = mapInstanceRef.current;
    if (!map) return;
    if (radiusBoundsRef.current) {
      map.flyToBounds(radiusBoundsRef.current, { padding: [24, 24], maxZoom: zoom });
      return;
    }
    map.flyTo([latitude, longitude], zoom, { duration: 0.6 });
  }

  return (
    <section aria-label="Peta Kawasan" className="overflow-hidden rounded-2xl border border-slate-200/90 bg-white shadow-2xs">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-200/80 px-4 py-3">
        <div className="flex flex-wrap items-center gap-3 text-xs text-slate-600">
          <span className="text-sm font-bold text-slate-900">Peta Kawasan</span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2.5 w-2.5 rounded-full bg-emerald-600" /> Posko dan Jalur Akses
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2.5 w-2.5 rounded-full bg-red-600" /> Jalan Rusak Terverifikasi
          </span>
          {magmaZone && !impactZones?.points.length && (
            <span className="inline-flex items-center gap-1.5">
              <span className="h-2.5 w-2.5 rounded-full bg-violet-800" /> Titik Zonasi MAGMA
            </span>
          )}
        </div>

        <button
          type="button"
          onClick={handleResetCenter}
          className="cursor-pointer rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-bold text-slate-800 shadow-2xs transition hover:bg-slate-100 active:scale-[0.98]"
        >
          Pusatkan Kawasan
        </button>
      </div>

      <div role="status" className={tileError ? "bg-amber-50 px-4 py-2 text-xs text-amber-900" : "sr-only"}>
        {tileError && "Peta dasar OpenStreetMap gagal dimuat. Grid koordinat, penanda, dan jalur tetap tersedia."}
      </div>

      {magmaRadius && showOfficialRadius && (
        <div className="border-b border-rose-200 bg-rose-50 px-4 py-2 text-xs text-rose-950">
          <strong>Radius pembatasan PVMBG · {new Intl.NumberFormat("id-ID").format(magmaRadius.meters / 1000)} km</strong>
          <p className="mt-1">Garis putus-putus mengelilingi pusat gunung dari laporan MAGMA. Lihat rekomendasi di atas untuk pembatasan menurut arah dan alur sungai.</p>
        </div>
      )}

      {onSelectHazardArea && (
        <div className="flex flex-wrap items-center gap-2 border-b border-slate-200 bg-slate-50 px-4 py-2 text-xs text-slate-800">
          <label className="inline-flex flex-wrap items-center gap-2 font-bold">
            Jenis bahaya erupsi
            <select value={selectedHazard?.name ?? ""}
              className="rounded border border-slate-300 bg-white px-2 py-1.5"
              onChange={(event) => setHazardFilter(event.target.value)}>
              <option value="">Semua bahaya</option>
              {ERUPTION_HAZARDS.map(({ name }) => <option key={name}>{name}</option>)}
            </select>
          </label>
          {wilayah?.id !== "semeru" && (
            <button type="button" className="rounded border border-slate-300 bg-white px-2 py-1.5 font-semibold"
              onClick={() => {
                setHazardFilter("");
                onSelectHazardArea("semeru");
              }}>
              Lihat lingkar jarak Semeru
            </button>
          )}
        </div>
      )}

      <div ref={mapContainerRef} className={`${heightClass} w-full`} />

      {onSelectHazardArea && (
        <div aria-label="Legenda jenis bahaya" className="border-t border-slate-200 bg-white px-4 py-3 text-xs text-slate-700">
          <p className="font-bold text-slate-900">Legenda bahaya erupsi</p>
          <ul className="mt-2 grid gap-2 sm:grid-cols-2">
            {visibleHazards.map(({ name, color, radius }) => (
              <li key={name} className="flex items-start gap-2">
                <span aria-hidden="true" className="mt-1 h-2.5 w-2.5 shrink-0 rounded-full" style={{ backgroundColor: color }} />
                <span>{name} · {radius ? `${kmFormatter.format(radius.meters / 1000)} km · ${radius.source}` : "Data lokasi belum tersedia"}</span>
              </li>
            ))}
          </ul>
          <p className="mt-2">Lingkar menunjukkan skala jarak dari pusat gunung. Jarak dari titik KRB menggambarkan cakupan sampel. Untuk batas dampak dan arah, ikuti keterangan pada laporan.</p>
        </div>
      )}

      {(runoutReports.length > 0 || selectedHazard) && (
        <aside aria-label="Jangkauan teramati" className="border-b border-indigo-200 bg-indigo-50 px-4 py-3 text-xs text-indigo-950">
          <h3 className="font-bold">{selectedHazard ? `Jangkauan ${selectedHazard.name} dari laporan MAGMA` : "Jangkauan bahaya dari laporan MAGMA"}</h3>
          {visibleReports.length > 0 && (
            <p className="mt-1">
              Jangkauan mengikuti arah atau koridor yang tercantum di setiap laporan.
            </p>
          )}
          {visibleReports.length > 0 ? (
            <ul className="mt-1 space-y-1">
              {visibleReports.map(({ hazard, date, fromKm, toKm, direction, source, advisory }) => (
                <li key={source}>
                  {hazard} · {new Intl.NumberFormat("id-ID").format(fromKm)}
                  {fromKm !== toKm && `–${new Intl.NumberFormat("id-ID").format(toKm)}`} km · {direction} ·{" "}
                  {advisory ? "Acuan pembatasan historis · " : "Pengamatan · "}
                  <a className="underline" href={source}>{date}</a>
                </li>
              ))}
            </ul>
          ) : (
            <p className="mt-1">Belum ada laporan pengamatan jarak untuk pilihan ini.</p>
          )}
        </aside>
      )}

      {researchRisk && (
        <aside aria-label="Riset notifikasi letusan" className="border-b border-slate-200 bg-slate-50 px-4 py-3 text-xs text-slate-700">
          <p className="font-bold text-slate-900">Estimasi riset · Notifikasi letusan dalam {researchRisk.horizon_days} hari</p>
          <p className="mt-1">
            Skor pola arsip {new Intl.NumberFormat("id-ID", {
              maximumFractionDigits: 3,
            }).format(researchRisk.score)} pada skala 0–1 · {new Intl.NumberFormat("id-ID").format(researchRisk.archive_records)} notifikasi dalam arsip {researchRisk.start} sampai {researchRisk.as_of}
          </p>
          {researchRisk.metrics.brier >= researchRisk.metrics.persistence_brier && (
            <p className="mt-1">Hasil uji belum mengungguli pola sederhana dari notifikasi tujuh hari terakhir.</p>
          )}
          <p className="mt-1">Periode estimasi berakhir {researchRisk.through}. Untuk keputusan lapangan, ikuti informasi resmi PVMBG.</p>
        </aside>
      )}

      {allowPick && (
        <div className="border-t border-slate-100 bg-slate-50 px-4 py-2 text-xs text-slate-600">
          Klik langsung pada peta untuk menentukan titik koordinat laporan kondisi jalan.
        </div>
      )}
    </section>
  );
}
