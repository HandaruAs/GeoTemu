import { useEffect, useId, useMemo, useRef, useState } from "react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import "./GeoMapCanvas.css";
import { magmaRunout, magmaRunoutCenters } from "../../data/magmaRunout";
import semeruApgMlV2 from "../../data/semeruApgMlV2.json";
import volcanoIconUrl from "../../assets/volcano-marker.svg";
import HazardSelect from "./HazardSelect";

const volcanoIcon = L.icon({
  iconUrl: volcanoIconUrl,
  iconSize: [48, 52],
  iconAnchor: [24, 50],
  popupAnchor: [0, -46],
});

const DEFAULT_CENTER = [-8.125, 113.98];
const DEFAULT_ZOOM = 12;
const EOX_TILES = "https://tiles.maps.eox.at/wmts/1.0.0";
const OPENTOPO_TILES = "https://{s}.tile.opentopomap.org/{z}/{x}/{y}.png";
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

function boundsOptions(map, panelOpen, maxZoom) {
  const { x, y } = map.getSize();
  if (!panelOpen) return { padding: [24, 24], maxZoom, animate: false };
  return {
    paddingTopLeft: [24, 96],
    paddingBottomRight: x >= 760 ? [424, 30] : [24, Math.round(y * 0.56)],
    maxZoom,
    animate: false,
  };
}

function MapDetailPanel({ panel, children }) {
  const heading = useRef(null);
  const titleId = useId();

  useEffect(() => {
    heading.current.focus({ preventScroll: true });
  }, [panel.title]);

  return (
    <aside id="geotemu-map-details" className="geotemu-map-panel geotemu-glass" aria-labelledby={titleId}>
      <div className="geotemu-map-panel-heading">
        <div>
          <h1 id={titleId} ref={heading} tabIndex={-1}>{panel.title}</h1>
          {panel.subtitle && <p>{panel.subtitle}</p>}
        </div>
        <button type="button" className="geotemu-icon-button" aria-label="Tutup panel peta" onClick={panel.onClose}>
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor"
            strokeWidth="2.5" strokeLinecap="round" aria-hidden="true">
            <path d="M6 6l12 12M18 6L6 18" />
          </svg>
        </button>
      </div>
      <div className="geotemu-map-panel-body">
        {panel.content}
        {children}
      </div>
    </aside>
  );
}

export default function GeoMapCanvas({
  wilayah,
  overviewAreas,
  onSelectVolcano,
  panel,
  magmaZone,
  impactZones,
  magmaRadius,
  magmaRecommendation,
  researchRisk,
  poskoList = [],
  jalanRusakList = [],
  accessRoutes = [],
  targetLocations = [],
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
  const basemapLayersRef = useRef([]);
  const fallbackLayerRef = useRef(null);
  const [basemapMode, setBasemapMode] = useState("satellite");
  const [tileError, setTileError] = useState(false);
  const [hazardFilter, setHazardFilter] = useState("");
  const [scenarios, setScenarios] = useState(null);
  const [scenarioError, setScenarioError] = useState(false);
  const [scenarioChoice, setScenarioChoice] = useState(SEMERU_ML_OPTION);
  const scenarioControlId = useId();
  const [latitude, longitude] = wilayah?.center ?? DEFAULT_CENTER;
  const zoom = wilayah?.zoom ?? DEFAULT_ZOOM;
  const isWorkspace = Boolean(overviewAreas);
  const panelOpen = Boolean(panel);
  const volcanoPanel = panel?.kind === "volcano";
  const overviewBounds = useMemo(() => overviewAreas
    ? L.latLngBounds(overviewAreas.map(({ id, center }) => magmaRunoutCenters[id] ?? center)) : null,
  [overviewAreas]);
  const runoutReports = magmaRunout[wilayah?.id] ?? EMPTY;
  const runoutCenter = magmaRunoutCenters[wilayah?.id];
  const volcanoName = wilayah?.gunung;
  const points = impactZones?.points ?? EMPTY;
  const selectedHazard = ERUPTION_HAZARDS.find(({ name }) => name === hazardFilter);
  const showScenario = volcanoPanel && wilayah?.id === "semeru" && selectedHazard?.name === "Awan panas";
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
    const map = L.map(container, { zoomControl: !isWorkspace, fadeAnimation: !isWorkspace });
    if (isWorkspace) L.control.zoom({ position: "bottomright" }).addTo(map);
    L.control.scale({ imperial: false, position: isWorkspace ? "bottomright" : "bottomleft" }).addTo(map);
    fallbackLayerRef.current = createFallbackGridLayer();
    layersGroupRef.current = L.layerGroup().addTo(map);
    mapInstanceRef.current = map;

    const observer = new ResizeObserver(() => {
      map.invalidateSize({ pan: false, debounceMoveend: true });
    });
    observer.observe(container);

    return () => {
      observer.disconnect();
      map.remove();
      basemapLayersRef.current = [];
      fallbackLayerRef.current = null;
      layersGroupRef.current = null;
      mapInstanceRef.current = null;
    };
  }, [isWorkspace]);

  useEffect(() => {
    const map = mapInstanceRef.current;
    if (!map) return;

    basemapLayersRef.current.forEach((layer) => {
      map.removeLayer(layer);
    });
    basemapLayersRef.current = [];
    const fallback = fallbackLayerRef.current;
    if (fallback && map.hasLayer(fallback)) map.removeLayer(fallback);
    setTileError(false);

    const tileOptions = {
      maxZoom: 19,
      referrerPolicy: "strict-origin-when-cross-origin",
    };
    const layers = basemapMode === "terrain"
      ? [
          L.tileLayer(OPENTOPO_TILES, {
            ...tileOptions,
            subdomains: "abc",
            maxNativeZoom: 17,
            attribution: 'Map data: &copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a>, SRTM · Map style: &copy; <a href="https://opentopomap.org/">OpenTopoMap</a> (CC-BY-SA)',
          }),
        ]
      : [
          L.tileLayer(`${EOX_TILES}/s2cloudless-2025_3857/default/g/{z}/{y}/{x}.jpg`, {
            ...tileOptions,
            maxNativeZoom: 14,
            attribution: '<a href="https://cloudless.eox.at/">EOxCloudless</a> by EOX IT Services GmbH (Contains modified Copernicus Sentinel data 2025)',
          }),
          L.tileLayer(`${EOX_TILES}/overlay_bright_3857/default/g/{z}/{y}/{x}.png`, {
            ...tileOptions,
            maxNativeZoom: 14,
            zIndex: 2,
            attribution: 'Data &copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a> · Rendering &copy; <a href="https://maps.eox.at/">EOX</a> and MapServer',
          }),
        ];
    const monitoredLayer = layers[0];
    let batchHasError = false;

    monitoredLayer.on({
      loading() {
        batchHasError = false;
      },
      tileerror() {
        batchHasError = true;
        setTileError(true);
        if (fallback && !map.hasLayer(fallback)) fallback.addTo(map);
      },
      load() {
        if (batchHasError) return;
        if (fallback && map.hasLayer(fallback)) map.removeLayer(fallback);
        setTileError(false);
      },
    });

    layers.forEach((layer) => layer.addTo(map));
    basemapLayersRef.current = layers;

    return () => {
      layers.forEach((layer) => {
        if (map.hasLayer(layer)) map.removeLayer(layer);
      });
      if (fallback && map.hasLayer(fallback)) map.removeLayer(fallback);
    };
  }, [basemapMode, isWorkspace]);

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
    const map = mapInstanceRef.current;
    if (overviewBounds?.isValid() && !panelOpen) {
      map.fitBounds(overviewBounds, { paddingTopLeft: [40, 96], paddingBottomRight: [40, 96], maxZoom: 10, animate: false });
    } else if (panelOpen) {
      const center = volcanoPanel && runoutCenter ? runoutCenter : [latitude, longitude];
      map.fitBounds(L.latLng(center).toBounds(2400), boundsOptions(map, true, zoom));
    } else {
      map.setView([latitude, longitude], zoom);
    }
  }, [latitude, longitude, overviewBounds, panelOpen, runoutCenter, volcanoPanel, zoom]);

  useEffect(() => {
    if (!overviewAreas) return;
    const markers = L.layerGroup().addTo(mapInstanceRef.current);
    for (const area of overviewAreas) {
      const name = area.gunung;
      const marker = L.marker(magmaRunoutCenters[area.id] ?? area.center, {
        icon: volcanoIcon, alt: name, title: name,
      }).addTo(markers);
      marker.bindTooltip(escapeHTML(name), {
        permanent: true, interactive: false, direction: "bottom",
        offset: L.point(0, 5), className: "geotemu-volcano-label",
      });
      const selectMarker = () => {
        setHazardFilter("");
        onSelectVolcano(area.id, marker.getElement());
      };
      marker.on("click", selectMarker);
      marker.on("keydown", ({ originalEvent }) => {
        if (originalEvent.key === "Enter" || originalEvent.key === " ") {
          originalEvent.preventDefault();
          selectMarker();
        }
      });
    }
    return () => markers.remove();
  }, [onSelectVolcano, overviewAreas]);

  useEffect(() => {
    if (isWorkspace || !runoutCenter || !volcanoName) return;
    const marker = L.marker(runoutCenter, {
      icon: volcanoIcon,
      alt: volcanoName,
      title: volcanoName,
    }).bindPopup(volcanoName).addTo(mapInstanceRef.current);
    return () => marker.remove();
  }, [isWorkspace, runoutCenter, volcanoName]);

  useEffect(() => {
    if ((isWorkspace && !volcanoPanel) || !magmaZone || !wilayah || points.length) return;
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
  }, [isWorkspace, latitude, longitude, wilayah, magmaZone, points.length, volcanoPanel]);

  useEffect(() => {
    if (!volcanoPanel) return;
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
      map.fitBounds(bounds, boundsOptions(map, true, zoom));
    }
    return () => {
      layer.remove();
      radiusBoundsRef.current = null;
    };
  }, [magmaRadius, mlEventDate, runoutCenter, scenario, scenarioKm, selectedHazard, showMlScenario, showOfficialRadius, visibleHazards, volcanoPanel, zoom]);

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

    accessRoutes.forEach((route) => {
      const coordinates = route.geometry?.coordinates;
      if (route.geometry?.type !== "LineString" || !Array.isArray(coordinates)) return;
      const line = coordinates
        .filter((point) => Array.isArray(point) && point.length === 2)
        .map(([lng, lat]) => [lat, lng]);
      if (line.length < 2) return;
      L.polyline(line, {
        color: route.kind === "main" ? "#059669" : "#0ea5e9",
        weight: 4,
        opacity: 0.85,
      })
        .bindPopup(`<strong>${escapeHTML(route.name)}</strong><br/>${escapeHTML(route.status_label || "Jalur akses")}`)
        .addTo(group);
    });

    targetLocations.forEach((target) => {
      if (!hasCoordinates(target)) return;
      L.circleMarker([target.lat, target.lng], {
        pane: "markerPane",
        radius: 7,
        color: "#ffffff",
        weight: 2,
        fillColor: "#7c3aed",
        fillOpacity: 0.95,
      })
        .bindPopup(`<strong>${escapeHTML(target.name)}</strong><br/>${escapeHTML(target.notes)}`)
        .addTo(group);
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
  }, [poskoList, jalanRusakList, accessRoutes, targetLocations, selectedCoords, routeCoords, targetCoords, recommendedRoute]);

  function handleResetCenter() {
    const map = mapInstanceRef.current;
    if (!map) return;
    if (radiusBoundsRef.current) {
      map.fitBounds(radiusBoundsRef.current, boundsOptions(map, panelOpen, zoom));
    } else if (overviewBounds?.isValid() && !panelOpen) {
      map.fitBounds(overviewBounds, { padding: [40, 96], maxZoom: 10, animate: false });
    } else if (panelOpen) {
      const center = volcanoPanel && runoutCenter ? runoutCenter : [latitude, longitude];
      map.fitBounds(L.latLng(center).toBounds(2400), boundsOptions(map, true, zoom));
    } else {
      map.setView([latitude, longitude], zoom);
    }
  }

  const canvas = <div ref={mapContainerRef} className={isWorkspace ? "geotemu-map-canvas" : `${heightClass} w-full`} />;
  const satelliteNotice = (
    <div role="status" className={tileError ? "geotemu-tile-notice bg-amber-50 px-4 py-2 text-xs text-amber-900" : "sr-only"}>
      {tileError && `${basemapMode === "terrain" ? "Peta elevasi" : "Citra satelit"} belum tersedia. Grid koordinat aktif; penanda dan jalur tetap tampil.`}
    </div>
  );

  if (isWorkspace) {
    return (
      <section aria-label="Peta Kawasan" className="geotemu-map-stage" data-panel={panelOpen ? "open" : "closed"}>
        {canvas}
        {satelliteNotice}
        <div className="geotemu-map-tools geotemu-glass" aria-label="Pilih gunung">
          <span className="geotemu-map-tools-label">Gunung api</span>
          {overviewAreas.map((area) => (
            <button key={area.id} type="button" aria-pressed={volcanoPanel && wilayah?.id === area.id}
              onClick={(event) => {
                setHazardFilter("");
                onSelectVolcano(area.id, event.currentTarget);
              }}>
              {area.gunung.replace(/^Gunung /, "")}
            </button>
          ))}
          <div className="flex items-center gap-1 border-l border-slate-200 pl-1" role="group" aria-label="Lapisan dasar peta">
            <button type="button" aria-pressed={basemapMode === "satellite"} onClick={() => setBasemapMode("satellite")}>
              Satelit
            </button>
            <button type="button" aria-pressed={basemapMode === "terrain"} title="Topografi, relief, dan garis kontur elevasi" onClick={() => setBasemapMode("terrain")}>
              Elevasi
            </button>
          </div>
          <button type="button" className="geotemu-map-reset" aria-label="Pusatkan kawasan" title="Pusatkan kawasan" onClick={handleResetCenter}>
            <span aria-hidden="true">⌖</span>
          </button>
        </div>
        {panel && (
          <MapDetailPanel panel={panel}>
            {volcanoPanel && (
              <>
                {magmaRadius && showOfficialRadius && (
                  <p className="geotemu-map-radius">
                    Radius pembatasan PVMBG <strong>{kmFormatter.format(magmaRadius.meters / 1000)} km</strong>
                  </p>
                )}
                <div className="geotemu-map-card geotemu-map-layers">
                  <HazardSelect
                    label="Lapisan bahaya erupsi"
                    value={selectedHazard?.name ?? ""}
                    onChange={setHazardFilter}
                    options={[
                      { value: "", label: "Semua bahaya" },
                      ...ERUPTION_HAZARDS.map(({ name }) => ({ value: name, label: name })),
                    ]}
                  />
                  {showScenario && (
                    <div className="geotemu-map-scenario">
                      <label htmlFor={scenarioControlId}>Skenario awan panas</label>
                      <select id={scenarioControlId} value={scenarioChoice} aria-describedby={`${scenarioControlId}-detail`}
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
                      <p id={`${scenarioControlId}-detail`}>
                        {showMlScenario ? (
                          <>
                            Skenario riset {mlEventDate} · Perkiraan endapan {kmFormatter.format(scenario.properties.area_km2)} km².{" "}
                            <a href={scenario.properties.runout_source}>Laporan jarak luncur MAGMA</a>
                          </>
                        ) : scenario && `Potongan jejak satelit EOS-RS 2021 · Jarak rujukan ${scenario.properties.referenceDate}.`}
                      </p>
                      {!scenarios && <p role="status">{scenarioError ? "Jejak historis sementara tidak tersedia." : "Memuat jejak historis…"}</p>}
                    </div>
                  )}
                  <ul className="geotemu-hazard-legend" aria-label="Legenda jenis bahaya">
                    {visibleHazards.map(({ name, color, radius }) => {
                      const simulated = scenario && name === "Awan panas";
                      const distance = simulated ? scenarioKm : radius?.meters / 1000;
                      return (
                        <li key={name}>
                          <span className="geotemu-hazard-line" aria-hidden="true" style={{ borderColor: color }} />
                          <span><strong>{name}</strong><small>{simulated ? scenarioLabel : radius?.source ?? "Data lokasi belum tersedia"}</small></span>
                          {Number.isFinite(distance) && <b>{kmFormatter.format(distance)} km</b>}
                        </li>
                      );
                    })}
                  </ul>
                </div>
                {(runoutReports.length > 0 || selectedHazard) && (
                  <details className="geotemu-map-card geotemu-map-disclosure">
                    <summary>Jangkauan dari laporan MAGMA</summary>
                    {visibleReports.length > 0 ? (
                      <ul>{visibleReports.map(({ hazard, date, fromKm, toKm, direction, source, advisory }) => (
                        <li key={source}>
                          {hazard} · {kmFormatter.format(fromKm)}{fromKm !== toKm && `–${kmFormatter.format(toKm)}`} km · {direction} ·{" "}
                          {advisory ? "Acuan pembatasan historis" : "Pengamatan"} · <a href={source}>{date}</a>
                        </li>
                      ))}</ul>
                    ) : <p>Belum ada laporan jarak untuk bahaya ini.</p>}
                  </details>
                )}
                {researchRisk && (
                  <details className="geotemu-map-card geotemu-map-disclosure">
                    <summary>Riset notifikasi letusan</summary>
                    <p>Skor pola arsip {kmFormatter.format(researchRisk.score)} pada skala 0–1 untuk {researchRisk.horizon_days} hari. Periode estimasi berakhir {researchRisk.through}.</p>
                    {researchRisk.metrics.brier >= researchRisk.metrics.persistence_brier && (
                      <p>Hasil uji belum mengungguli pola sederhana dari notifikasi tujuh hari terakhir.</p>
                    )}
                  </details>
                )}
              </>
            )}
          </MapDetailPanel>
        )}
      </section>
    );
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
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <div className="flex rounded-lg bg-slate-100 p-0.5 text-xs font-semibold" role="group" aria-label="Lapisan dasar peta">
            <button type="button" aria-pressed={basemapMode === "satellite"} onClick={() => setBasemapMode("satellite")}
              className={`cursor-pointer rounded-md px-2.5 py-1 transition ${basemapMode === "satellite" ? "bg-slate-900 text-white" : "text-slate-600 hover:text-slate-900"}`}>
              Satelit
            </button>
            <button type="button" aria-pressed={basemapMode === "terrain"} title="Topografi, relief, dan garis kontur elevasi" onClick={() => setBasemapMode("terrain")}
              className={`cursor-pointer rounded-md px-2.5 py-1 transition ${basemapMode === "terrain" ? "bg-slate-900 text-white" : "text-slate-600 hover:text-slate-900"}`}>
              Elevasi
            </button>
          </div>
          <button type="button" onClick={handleResetCenter}
            className="cursor-pointer rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-bold text-slate-800 shadow-2xs transition hover:bg-slate-100">
            Pusatkan Kawasan
          </button>
        </div>
      </div>
      {satelliteNotice}
      {canvas}
      {allowPick && (
        <div className="border-t border-slate-100 bg-slate-50 px-4 py-2 text-xs text-slate-600">
          Klik peta untuk menentukan titik koordinat laporan kondisi jalan.
        </div>
      )}
    </section>
  );
}
