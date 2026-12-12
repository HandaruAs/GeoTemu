import { useEffect, useId, useMemo, useRef, useState } from "react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import "./GeoMapCanvas.css";
import { magmaRunout, magmaRunoutCenters } from "../../data/magmaRunout";
import semeruApgMlV2 from "../../data/semeruApgMlV2.json";
import volcanoIconUrl from "../../assets/volcano-marker.svg";

const volcanoIcon = L.icon({
  iconUrl: volcanoIconUrl,
  iconSize: [48, 52],
  iconAnchor: [24, 50],
  popupAnchor: [0, -46],
});

const DEFAULT_CENTER = [-8.125, 113.98];
const DEFAULT_ZOOM = 12;
const EOX_TILES = "https://tiles.maps.eox.at/wmts/1.0.0";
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
const SEMERU_SCENARIOS = `${import.meta.env.BASE_URL}scenarios/semeru-apg.geojson`;
const SEMERU_ML_OPTION = "ml-v2";
const SEMERU_ML_FEATURE = semeruApgMlV2.features[0];
const kmFormatter = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 });
const eventDateFormatter = new Intl.DateTimeFormat("id-ID", { dateStyle: "long", timeZone: "UTC" });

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
  const [scenarios, setScenarios] = useState(null);
  const [scenarioError, setScenarioError] = useState(false);
  const [scenarioChoice, setScenarioChoice] = useState(SEMERU_ML_OPTION);
  const scenarioControlId = useId();
  const [latitude, longitude] = wilayah?.center ?? DEFAULT_CENTER;
  const zoom = wilayah?.zoom ?? DEFAULT_ZOOM;
  const runoutReports = magmaRunout[wilayah?.id] ?? EMPTY;
  const runoutCenter = magmaRunoutCenters[wilayah?.id];
  const volcanoName = wilayah?.id === "semeru" ? "Gunung Semeru" : wilayah?.id === "raung" ? "Gunung Raung" : null;
  const points = impactZones?.points ?? EMPTY;
  const selectedHazard = ERUPTION_HAZARDS.find(({ name }) => name === hazardFilter);
  const showScenario = wilayah?.id === "semeru" && selectedHazard?.name === "Awan panas";
  const showMlScenario = showScenario && scenarioChoice === SEMERU_ML_OPTION;
  const scenario = showMlScenario ? SEMERU_ML_FEATURE
    : showScenario ? scenarios?.find(({ properties }) => String(properties.km) === scenarioChoice) : null;
  const scenarioKm = scenario?.properties.given_runout_km ?? scenario?.properties.km;
  const scenarioLabel = showMlScenario ? "Simulasi ML v2 · Tinjauan riset" : "Skenario dari jejak historis EOS-RS";
  const mlEventDate = eventDateFormatter.format(new Date(SEMERU_ML_FEATURE.properties.event_date_wib));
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
    if (!showScenario || scenarios) return;
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]);
    fetch(SEMERU_SCENARIOS, { signal })
      .then((response) => {
        if (!response.ok) throw new Error("Skenario tidak tersedia.");
        return response.json();
      })
      .then(({ features }) => {
        if (!controller.signal.aborted) {
          setScenarios(features);
          setScenarioError(false);
        }
      })
      .catch(() => {
        if (!controller.signal.aborted) setScenarioError(true);
      });
    return () => controller.abort();
  }, [scenarios, showScenario]);

  useEffect(() => {
    const container = mapContainerRef.current;
    const map = L.map(container);
    L.control.scale({ imperial: false }).addTo(map);
    const fallback = createFallbackGridLayer();
    const tileOptions = {
      maxNativeZoom: 14,
      maxZoom: 19,
      referrerPolicy: "strict-origin-when-cross-origin",
    };
    const basemap = L.tileLayer(`${EOX_TILES}/s2cloudless-2025_3857/default/g/{z}/{y}/{x}.jpg`, {
      ...tileOptions,
      attribution: '<a href="https://cloudless.eox.at/">EOxCloudless</a> by EOX IT Services GmbH (Contains modified Copernicus Sentinel data 2025)',
    });
    const roadLabels = L.tileLayer(`${EOX_TILES}/overlay_bright_3857/default/g/{z}/{y}/{x}.png`, {
      ...tileOptions,
      zIndex: 2,
      attribution: 'Data &copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a> · Rendering &copy; <a href="https://maps.eox.at/">EOX</a> and MapServer',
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
    roadLabels.addTo(map);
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
    if (!runoutCenter || !volcanoName) return;
    const marker = L.marker(runoutCenter, {
      icon: volcanoIcon,
      alt: volcanoName,
      title: volcanoName,
    }).bindPopup(volcanoName).addTo(mapInstanceRef.current);
    return () => marker.remove();
  }, [runoutCenter, volcanoName]);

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
        fillOpacity: 0.07,
        interactive: false,
      }).addTo(layer);
    }
    const overlapping = new Map();
    for (const hazard of visibleHazards) {
      if (scenario && hazard.name === "Awan panas") continue;
      if (!hazard.radius) continue;
      const key = [...hazard.radius.center, hazard.radius.meters].join(",");
      if (!overlapping.has(key)) overlapping.set(key, []);
      overlapping.get(key).push(hazard);
    }
    const ringGroups = [...overlapping.values()].sort((a, b) =>
      b[0].radius.meters - a[0].radius.meters);
    for (const group of ringGroups) {
      for (const { radius, color } of group) {
        L.circle(radius.center, {
          radius: radius.meters,
          className: "geotemu-hazard-fill",
          stroke: false,
          fillColor: color,
          fillOpacity: selectedHazard ? 0.24 : 0.1,
          interactive: false,
        }).addTo(layer);
      }
    }
    if (scenario) {
      const popupTitle = showMlScenario ? `Simulasi awan panas ML v2 · ${mlEventDate}` : "Simulasi historis awan panas";
      L.geoJSON(scenario, {
        style: {
          className: showMlScenario ? "geotemu-apg-ml-v2" : "geotemu-apg-scenario",
          color: showMlScenario ? "#991b1b" : "#9a3412",
          fillColor: showMlScenario ? "#dc2626" : "#ef4444",
          fillOpacity: 0.42,
          weight: showMlScenario ? 3 : 2,
          dashArray: showMlScenario ? "6 4" : null,
        },
      }).bindPopup(`${popupTitle}<br/>Jarak luncur acuan · ${kmFormatter.format(scenarioKm)} km`).addTo(layer);
    }
    for (const group of ringGroups) {
      group.forEach(({ radius, color, name }, index) => {
        L.circle(radius.center, {
          radius: radius.meters,
          color,
          className: "geotemu-hazard-ring",
          weight: selectedHazard ? 4 : 3,
          opacity: 0.95,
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
      if (scenario && runoutCenter) bounds.extend(runoutCenter);
      radiusBoundsRef.current = bounds;
      map.fitBounds(bounds, { padding: [24, 24], maxZoom: zoom, animate: false });
    }
    return () => {
      layer.remove();
      radiusBoundsRef.current = null;
    };
  }, [magmaRadius, mlEventDate, onSelectHazardArea, runoutCenter, scenario, scenarioKm, selectedHazard, showMlScenario, showOfficialRadius, visibleHazards, zoom]);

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
        {tileError && "Citra satelit gagal dimuat. Grid koordinat, penanda, dan jalur tetap tersedia."}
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

      {showScenario && (
        <div className="border-b border-orange-200 bg-orange-50 px-4 py-2 text-xs text-orange-950">
          <label htmlFor={scenarioControlId} className="block font-bold">Lapisan awan panas</label>
          <select id={scenarioControlId} value={scenarioChoice} aria-describedby={`${scenarioControlId}-detail`}
            className="mt-1 min-h-12 max-w-full rounded-md border border-orange-900/55 bg-white px-3 text-base focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-orange-900"
            onChange={(event) => setScenarioChoice(event.target.value)}>
            <option value={SEMERU_ML_OPTION}>Simulasi ML v2 · {kmFormatter.format(SEMERU_ML_FEATURE.properties.given_runout_km)} km</option>
            {scenarios && (
              <optgroup label="Jejak historis EOS-RS">
                {scenarios.map(({ properties }) => (
                  <option key={properties.km} value={String(properties.km)}>{kmFormatter.format(properties.km)} km</option>
                ))}
              </optgroup>
            )}
          </select>
          <p id={`${scenarioControlId}-detail`} className="mt-1">
            {showMlScenario ? (
              <>
                Skenario riset {mlEventDate} · Perkiraan endapan {kmFormatter.format(scenario.properties.area_km2)} km².
                Ikuti arahan resmi PVMBG untuk keputusan lapangan.{" "}
                <a className="font-semibold underline" href={scenario.properties.runout_source}>Laporan jarak luncur MAGMA</a>
              </>
            ) : scenario && (
              <>Potongan jejak satelit EOS-RS 2021 mengikuti jarak rujukan {scenario.properties.referenceDate}. Ikuti arahan resmi PVMBG untuk keputusan lapangan.</>
            )}
          </p>
          {!scenarios && (
            <p className="mt-1" role="status">{scenarioError ? "Jejak historis sementara tidak tersedia." : "Memuat jejak historis…"}</p>
          )}
        </div>
      )}
      <div ref={mapContainerRef} className={`${heightClass} w-full`} />

      {onSelectHazardArea && (
        <div aria-label="Legenda jenis bahaya" className="border-t border-slate-200 bg-slate-50 px-4 py-4 text-xs text-slate-700">
          <p className="text-sm font-bold text-slate-900">Legenda bahaya erupsi</p>
          <ul className="mt-3 grid gap-2 sm:grid-cols-2">
            {visibleHazards.map(({ name, color, radius }) => (
              <li key={name}>
                <button type="button" aria-pressed={selectedHazard?.name === name}
                  onClick={() => setHazardFilter(selectedHazard?.name === name ? "" : name)}
                  className="grid w-full cursor-pointer grid-cols-[1.25rem_minmax(0,1fr)_auto] items-center gap-x-2 rounded-xl border border-slate-200 bg-white px-3 py-2.5 text-left hover:border-slate-400 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-800">
                  <span aria-hidden="true" className="block border-t-[3px]"
                    style={{ borderColor: color, borderTopStyle: radius?.sampled ? "dotted" : "dashed" }} />
                  <span className="font-semibold text-slate-900">{name}</span>
                  {(radius || (scenario && name === "Awan panas")) && (
                    <span className="whitespace-nowrap rounded-full bg-slate-100 px-2 py-1 font-bold tabular-nums text-slate-900">
                      {kmFormatter.format(scenario && name === "Awan panas" ? scenarioKm : radius.meters / 1000)} km
                    </span>
                  )}
                <span className="col-start-2 col-end-4 mt-0.5 text-[11px] text-slate-600">
                    {scenario && name === "Awan panas" ? scenarioLabel : radius?.source ?? "Data lokasi belum tersedia"}
                  </span>
                </button>
              </li>
            ))}
          </ul>
          {!scenario && (
            <p className="mt-2">Warna di dalam lingkar membantu membaca skala jarak dari pusat gunung. Jarak dari titik KRB menggambarkan cakupan sampel. Untuk batas dampak dan arah, ikuti keterangan pada laporan.</p>
          )}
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
