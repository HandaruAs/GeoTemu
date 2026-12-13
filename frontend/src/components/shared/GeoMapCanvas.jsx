import { useEffect, useId, useMemo, useRef, useState } from "react";
import { AnimatePresence, motion, useIsPresent, useReducedMotion } from "motion/react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import "./GeoMapCanvas.css";
import "./VolcanoPanel.css";
import {
  hotRockRadiusReferences, incandescentAvalancheEvidence, incandescentAvalancheHazard, magmaRunout, magmaRunoutCenters,
} from "../../data/magmaRunout";
import historicLavaPolygons from "../../data/historicLavaPolygons.json";
import laharPolygons from "../../data/laharPolygons.json";
import ashfallReports from "../../data/ashfallReports.json";
import volcanicGasEvidence from "../../data/volcanicGasEvidence.json";
import semeruApgMlV2 from "../../data/semeruApgMlV2.json";
import raungApgTransfer from "../../data/raungApgTransfer.json";
import volcanoIconUrl from "../../assets/volcano-marker.svg";
import greenVolcano from "../../assets/volcano-marker-green.svg";
import yellowVolcano from "../../assets/volcano-marker-yellow.svg";
import HazardSelect from "./HazardSelect";
import AnimatedContent from "../ui/AnimatedContent";
import AnimatedAccordion from "../ui/AnimatedAccordion";
import PanelIcon from "../ui/PanelIcon";
import MapModeSwitch from "./MapModeSwitch";
import AnimatedMapScale from "./AnimatedMapScale";
import HazardDock from "./HazardDock";
import HazardHUD from "./HazardHUD";
import { circle } from "@turf/circle";
import { analyzeExposure } from "../../data/hazardExposure";

const volcanoIcon = L.icon({
  iconUrl: volcanoIconUrl,
  iconSize: [48, 52],
  iconAnchor: [24, 50],
  popupAnchor: [0, -46],
});
const volcanoIcons = { 1: L.icon({ ...volcanoIcon.options, iconUrl: greenVolcano }), 2: L.icon({ ...volcanoIcon.options, iconUrl: yellowVolcano }) };

const DEFAULT_CENTER = [-8.125, 113.98];
const DEFAULT_ZOOM = 12;
const EOX_TILES = "https://tiles.maps.eox.at/wmts/1.0.0";
const OPENTOPO_TILES = "https://{s}.tile.opentopomap.org/{z}/{x}/{y}.png";
const EMPTY = [];
const MAP_MODES = [
  { value: "satellite", label: "Satelit" },
  { value: "terrain", label: "Elevasi" },
  { value: "street", label: "Peta Jalan" },
];
const ERUPTION_HAZARDS = [
  { name: "Awan panas", pattern: /awan panas/i, color: "#b91c1c" },
  { name: "Aliran lava", pattern: /aliran lava/i, color: "#c2410c" },
  { name: incandescentAvalancheHazard, pattern: /guguran lava pijar/i, color: "#854d0e" },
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

function hazardRadius(hazard, reports, points, center, restriction, rockReference) {
  if (hazard === ROCK_HAZARD) {
    if (hasCoordinates(restriction) && restriction.meters > 0) {
      return { meters: restriction.meters, center: [restriction.lat, restriction.lng], source: "Pembatasan PVMBG · MAGMA" };
    }
    if (rockReference) return rockReference;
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

function boundsOptions(map, panelOpen, maxZoom, hud = false) {
  const { x, y } = map.getSize();
  if (hud) return { paddingTopLeft: x >= 760 ? [80, 180] : [28, Math.min(240, y * .28)], paddingBottomRight: x >= 760 ? [80, 170] : [28, Math.min(320, y * .36)], maxZoom, animate: false };
  if (!panelOpen) return { padding: [24, 24], maxZoom, animate: false };
  return {
    paddingTopLeft: [24, 96],
    paddingBottomRight: x >= 760 ? [424, 30] : [24, Math.round(y * 0.56)],
    maxZoom,
    animate: false,
  };
}

function moveToBounds(map, bounds, options) {
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
    map.fitBounds(bounds, options);
    return;
  }
  map.flyToBounds(bounds, { ...options, animate: true, duration: 0.75 });
}

function MapDetailPanel({ panel, children }) {
  const present = useIsPresent();
  const reduce = useReducedMotion();
  const heading = useRef(null);
  const panelRef = useRef(null);
  const [contentHeight, setContentHeight] = useState(null);
  const titleId = useId();

  useEffect(() => {
    if (panel.kind === "access") return;
    const root = panelRef.current;
    const header = root.querySelector(".geotemu-map-panel-heading");
    const body = root.querySelector(".geotemu-map-panel-body");
    const content = body.firstElementChild;
    const observer = new ResizeObserver(() => {
      const styles = getComputedStyle(body);
      setContentHeight(Math.ceil(header.getBoundingClientRect().height + content.getBoundingClientRect().height
        + parseFloat(styles.paddingTop) + parseFloat(styles.paddingBottom) + 2));
    });
    observer.observe(header);
    observer.observe(content);
    return () => observer.disconnect();
  }, [panel.kind, panel.title]);

  useEffect(() => {
    heading.current.focus({ preventScroll: true });
  }, [panel.title]);

  return (
    <motion.aside ref={panelRef} id="geotemu-map-details" className="geotemu-map-panel geotemu-glass" data-kind={panel.kind} aria-labelledby={titleId}
      inert={!present} initial={{ x: reduce ? 0 : 32, opacity: 0 }} animate={{ x: 0, opacity: 1, height: panel.kind === "access" ? "auto" : contentHeight ?? "auto" }}
      exit={{ x: reduce ? 0 : "calc(100% + 24px)", opacity: 0 }}
      transition={{ duration: reduce ? 0 : .32, ease: [.22, .8, .25, 1] }}
      style={{ animation: "none", pointerEvents: present ? "auto" : "none" }}>
      <div className="geotemu-map-panel-heading">
        <div>
          {panel.kind !== "access" && <span className="volcano-eyebrow"><PanelIcon name="mountain" size={15} /> INFORMASI GUNUNG API</span>}
          <h1 id={titleId} ref={heading} tabIndex={-1}>{panel.title}</h1>
          {panel.subtitle && <p className="volcano-location">{panel.kind !== "access" && <PanelIcon name="pin" size={14} />}{panel.subtitle}</p>}
        </div>
        <button type="button" className="geotemu-icon-button" aria-label="Tutup panel peta" onClick={panel.onClose}>
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor"
            strokeWidth="2.5" strokeLinecap="round" aria-hidden="true">
            <path d="M6 6l12 12M18 6L6 18" />
          </svg>
        </button>
      </div>
      <div className="geotemu-map-panel-body">
        {panel.kind === "access" ? <>{panel.content}{children}</> : (
          <AnimatedContent key={panel.title} trigger="mount" distance={12} duration={.45} stagger={.06} className="volcano-panel-sections">
            {panel.content}
            {children}
          </AnimatedContent>
        )}
      </div>
    </motion.aside>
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
  exposureStatus,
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
  const overviewPositionedRef = useRef(false);
  const positionedOverviewBoundsRef = useRef(null);
  const basemapLayersRef = useRef([]);
  const fallbackLayerRef = useRef(null);
  const [basemapMode, setBasemapMode] = useState("satellite");
  const [tilesLoading, setTilesLoading] = useState(true);
  const [tileError, setTileError] = useState(false);
  const [hazardFilter, setHazardFilter] = useState("");
  const [scenarios, setScenarios] = useState(null);
  const [scenarioError, setScenarioError] = useState(false);
  const [scenarioChoice, setScenarioChoice] = useState(SEMERU_ML_OPTION);
  const scenarioControlId = useId();
  const [lavaEpisode, setLavaEpisode] = useState("");
  const lavaControlId = useId();
  const [latitude, longitude] = wilayah?.center ?? DEFAULT_CENTER;
  const zoom = wilayah?.zoom ?? DEFAULT_ZOOM;
  const isWorkspace = Boolean(overviewAreas);
  const panelOpen = Boolean(panel);
  const volcanoPanel = panel?.kind === "volcano";
  const overviewBounds = useMemo(() => overviewAreas
    ? L.latLngBounds(overviewAreas.map(({ center }) => center)) : null,
  [overviewAreas]);
  const runoutReports = magmaRunout[wilayah?.id] ?? EMPTY;
  const runoutCenter = magmaRunoutCenters[wilayah?.id];
  const volcanoName = wilayah?.gunung;
  const points = impactZones?.points ?? EMPTY;
  const selectedHazard = ERUPTION_HAZARDS.find(({ name }) => name === hazardFilter);
  const lavaPolygons = volcanoPanel
    ? historicLavaPolygons.features.filter(({ properties }) => properties.volcano === wilayah?.id) : EMPTY;
  const hasLavaPolygons = lavaPolygons.length > 0;
  const lavaPolygon = lavaPolygons.find(({ id }) => id === lavaEpisode) ?? lavaPolygons.at(-1);
  const showLavaPolygon = Boolean(lavaPolygon && selectedHazard?.name === "Aliran lava");
  const avalancheEvidence = volcanoPanel ? incandescentAvalancheEvidence[wilayah?.id] : null;
  const showAvalanche = Boolean(avalancheEvidence && selectedHazard?.name === incandescentAvalancheHazard);
  const hasAvalancheEvidence = Boolean(avalancheEvidence);
  const laharPolygon = volcanoPanel ? laharPolygons.features.find(({ id }) => id === wilayah?.id) : null;
  const hasLaharPolygon = Boolean(laharPolygon);
  const showLaharPolygon = hasLaharPolygon && selectedHazard?.name === "Lahar";
  const ashfallReport = volcanoPanel ? ashfallReports[wilayah?.id] : null;
  const hasAshfallReport = Boolean(ashfallReport);
  const showAshfallReport = hasAshfallReport && selectedHazard?.name === "Hujan abu";
  const gasEvidence = volcanoPanel ? volcanicGasEvidence[wilayah?.id] : null;
  const hasGasEvidence = Boolean(gasEvidence);
  const showGasEvidence = hasGasEvidence && selectedHazard?.name === "Gas beracun";
  const showScenario = volcanoPanel && wilayah?.id === "semeru" && selectedHazard?.name === "Awan panas";
  const showRaungScenario = volcanoPanel && wilayah?.id === "raung" && selectedHazard?.name === "Awan panas";
  const showMlScenario = showScenario && scenarioChoice === SEMERU_ML_OPTION;
  const scenario = showRaungScenario ? raungApgTransfer : showMlScenario ? SEMERU_ML_FEATURE
    : showScenario ? scenarios?.find(({ properties }) => String(properties.km) === scenarioChoice) : null;
  const scenarioKm = scenario?.properties.given_runout_km ?? scenario?.properties.km;
  const scenarioLabel = showRaungScenario ? "Simulasi ML transfer · Jarak asumsi" : showMlScenario ? "Simulasi ML v2 · Tinjauan riset" : "Skenario dari jejak historis EOS-RS";
  const mlEventDate = eventDateFormatter.format(new Date(SEMERU_ML_FEATURE.properties.event_date_wib));
  const visibleReports = selectedHazard
    ? runoutReports.filter(({ hazard }) => hazard === selectedHazard.name)
    : runoutReports;
  const rockRestriction = /radius[^.\n]+karena[^.\n]*batu\s*\(?pijar/i.test(magmaRecommendation ?? "");
  const rockReference = volcanoPanel ? hotRockRadiusReferences[wilayah?.id] : null;
  const showRockReference = Boolean(rockReference && selectedHazard === ROCK_HAZARD);
  const useLiveRockRadius = rockRestriction && hasCoordinates(magmaRadius) && magmaRadius.meters > 0;
  const visibleHazards = useMemo(() => {
    const hazards = selectedHazard ? [selectedHazard] : EMPTY;
    return hazards.map((hazard) => ({
      ...hazard,
      radius: (hasLavaPolygons && hazard.name === "Aliran lava")
        || (hasAvalancheEvidence && hazard.name === incandescentAvalancheHazard)
        || (hasLaharPolygon && hazard.name === "Lahar")
        || (hasAshfallReport && hazard.name === "Hujan abu")
        || (hasGasEvidence && hazard.name === "Gas beracun") ? null
        : hazardRadius(hazard, runoutReports, points, runoutCenter, useLiveRockRadius ? magmaRadius : null, rockReference),
    }));
  }, [hasAshfallReport, hasAvalancheEvidence, hasGasEvidence, hasLaharPolygon, hasLavaPolygons, magmaRadius, points, rockReference, runoutCenter, runoutReports, selectedHazard, useLiveRockRadius]);

  function selectExposureSurface() {
    if (!volcanoPanel || !selectedHazard) return null;
    if (scenario) return { surface: scenario, label: scenarioLabel, approximate: false };
    if (showLavaPolygon) return { surface: lavaPolygon, label: "Jejak lava historis · perkiraan digitasi", approximate: true };
    if (showLaharPolygon) return { surface: laharPolygon, label: laharPolygon.properties.legend, approximate: true };
    if (showGasEvidence) {
      const polygons = gasEvidence.features.filter((f) => ["Polygon", "MultiPolygon"].includes(f.geometry.type));
      // A point of emission alone is not a gas exposure footprint.
      if (polygons.length === 1) return { surface: polygons[0], label: gasEvidence.legend, approximate: true };
      return null;
    }
    const radius = showAshfallReport ? { center: ashfallReport.center, meters: ashfallReport.radiusMeters } : visibleHazards[0]?.radius;
    if (!radius?.meters || !radius.center) return null;
    return {
      surface: circle([radius.center[1], radius.center[0]], radius.meters / 1000, { steps: 128 }),
      label: showAshfallReport ? "Lingkaran acuan abu · bukan sebaran abu aktual" : radius.source,
      approximate: true,
    };
  }
  const exposureSurface = selectExposureSurface();
  const exposureGeometry = exposureSurface?.surface;

  const exposure = analyzeExposure({
    surface: exposureGeometry,
    poskos: poskoList.filter((p) => !p.areaId || p.areaId === wilayah?.id),
    routes: accessRoutes.filter((r) => !r.area || r.area === wilayah?.id),
  });

  useEffect(() => {
    if (!volcanoPanel || !selectedHazard || !exposure.available) return;
    const map = mapInstanceRef.current;
    const group = L.featureGroup().addTo(map);
    L.geoJSON(exposure.segments, {
      pane: "exposurePane",
      style: { color: "#facc15", weight: 6, opacity: .95, className: "geotemu-exposed-route" },
      onEachFeature: (feature, layer) => {
        const popup = document.createElement("span");
        popup.textContent = `${feature.properties.name} · Segmentasi hasil analisis GeoTemu. Periksa kondisi lapangan.`;
        layer.bindPopup(popup);
      },
    }).addTo(group);
    exposure.poskos.forEach((posko) => L.circleMarker([posko.lat, posko.lng], {
      radius: 14, color: "#facc15", weight: 3, fill: false, interactive: false,
    }).addTo(group));
    return () => group.remove();
  }, [exposure, selectedHazard, volcanoPanel]);

  function inspectExposure(item) {
    const map = mapInstanceRef.current;
    const bounds = item.geometry ? L.geoJSON(item.geometry).getBounds()
      : L.latLng(item.lat, item.lng).toBounds(700);
    moveToBounds(map, bounds, boundsOptions(map, true, 15, true));
  }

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
    map.createPane("exposurePane").style.zIndex = "450";
    if (isWorkspace) L.control.zoom({ position: "bottomright" }).addTo(map);
    new AnimatedMapScale({ imperial: false, position: isWorkspace ? "bottomright" : "bottomleft" }).addTo(map);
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
      overviewPositionedRef.current = false;
      positionedOverviewBoundsRef.current = null;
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
    const layers = basemapMode === "street"
      ? [L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
          ...tileOptions,
          attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a>',
        })]
      : basemapMode === "terrain"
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
        setTilesLoading(true);
      },
      tileerror() {
        batchHasError = true;
        setTileError(true);
        if (fallback && !map.hasLayer(fallback)) fallback.addTo(map);
      },
      load() {
        setTilesLoading(false);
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
    if (isWorkspace && !panelOpen) {
      if (overviewBounds?.isValid() && (!overviewPositionedRef.current || !positionedOverviewBoundsRef.current?.equals(overviewBounds))) {
        map.fitBounds(overviewBounds, { paddingTopLeft: [40, 96], paddingBottomRight: [40, 96], maxZoom: 10, animate: false });
        overviewPositionedRef.current = true;
        positionedOverviewBoundsRef.current = overviewBounds;
      }
    } else if (panelOpen && overviewPositionedRef.current) {
      const center = volcanoPanel && runoutCenter ? runoutCenter : [latitude, longitude];
      const options = boundsOptions(map, true, zoom);
      const offset = L.point(options.paddingBottomRight).subtract(L.point(options.paddingTopLeft)).divideBy(2);
      const destination = map.unproject(map.project(center).add(offset));
      map.stop().panTo(destination, {
        animate: !window.matchMedia("(prefers-reduced-motion: reduce)").matches,
        duration: 0.4,
      });
    } else {
      map.setView([latitude, longitude], zoom);
    }
  }, [isWorkspace, latitude, longitude, overviewBounds, panelOpen, runoutCenter, volcanoPanel, zoom]);

  useEffect(() => {
    if (!overviewAreas) return;
    const markers = L.layerGroup().addTo(mapInstanceRef.current);
    for (const area of overviewAreas) {
      const name = area.gunung;
      const marker = L.marker(area.center, {
        icon: volcanoIcons[area.level] ?? volcanoIcon, alt: name, title: name, autoPanOnFocus: false,
      }).addTo(markers);
      marker.bindTooltip(escapeHTML(name), {
          interactive: false, direction: "bottom",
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
      const popupTitle = showRaungScenario ? "Raung · Simulasi awan panas ML transfer" : showMlScenario ? `Simulasi awan panas ML v2 · ${mlEventDate}` : "Simulasi historis awan panas";
      L.geoJSON(scenario, {
        style: {
          className: showRaungScenario ? "geotemu-apg-raung" : showMlScenario ? "geotemu-apg-ml-v2" : "geotemu-apg-scenario",
          color: showMlScenario ? "#991b1b" : "#9a3412",
          fillColor: showMlScenario ? "#dc2626" : "#ef4444",
          fillOpacity: 0.42,
          weight: showMlScenario ? 3 : 2,
          dashArray: showMlScenario ? "6 4" : null,
        },
      }).bindPopup(`${popupTitle}<br/>${showRaungScenario ? "Asumsi jarak" : "Jarak luncur acuan"} · ${kmFormatter.format(scenarioKm)} km`).addTo(layer);
    }
    if (showLavaPolygon) {
      const popup = document.createElement("span");
      popup.textContent = `Poligon lava historis · ${lavaPolygon.properties.period}`;
      L.geoJSON(lavaPolygon, {
        style: {
          className: "geotemu-lava-polygon",
          color: "#fed7aa",
          fillColor: "#f97316",
          fillOpacity: 0.5,
          weight: 3,
          dashArray: "7 4",
        },
      }).bindPopup(popup).addTo(layer);
    }
    if (showAvalanche && avalancheEvidence.axis) {
      const [start, lower, upper] = avalancheEvidence.axis;
      L.polyline([start, lower], {
        className: "geotemu-lava-avalanche-axis",
        color: "#fcd34d",
        weight: 3,
        dashArray: "5 7",
        interactive: false,
      }).addTo(layer);
      const popup = document.createElement("span");
      popup.textContent = `Acuan arah · ${avalancheEvidence.title}`;
      L.polyline([lower, upper], {
        className: "geotemu-lava-avalanche-range",
        color: "#fbbf24",
        weight: 7,
      }).bindPopup(popup).addTo(layer);
    }
    if (showLaharPolygon) {
      const potential = laharPolygon.properties.kind === "susceptibility";
      const popup = document.createElement("span");
      popup.textContent = laharPolygon.properties.title;
      L.geoJSON(laharPolygon, {
        style: {
          className: "geotemu-lahar-polygon",
          color: "#bfdbfe",
          fillColor: "#2563eb",
          fillOpacity: potential ? 0.32 : 0.5,
          weight: potential ? 1.4 : 2.5,
          dashArray: potential ? "4 3" : null,
        },
      }).bindPopup(popup).addTo(layer);
    }
    if (showAshfallReport) {
      const popup = document.createElement("span");
      popup.textContent = `Hujan abu · Radius acuan ${kmFormatter.format(ashfallReport.radiusMeters / 1000)} km`;
      L.circle(ashfallReport.center, {
        className: "geotemu-ashfall-radius",
        radius: ashfallReport.radiusMeters,
        color: "#e2e8f0",
        fillColor: "#64748b",
        fillOpacity: 0.2,
        weight: 2.5,
        dashArray: "5 4",
      }).bindPopup(popup).addTo(layer);
    }
    if (showGasEvidence) {
      L.geoJSON(gasEvidence.features, {
        style: (feature) => feature.geometry.type === "Point" ? {
          className: "geotemu-volcanic-gas-point",
          color: "#f0fdfa",
          fillColor: "#0f766e",
          fillOpacity: 1,
          weight: 2,
        } : {
          className: "geotemu-volcanic-gas-area",
          color: "#99f6e4",
          fillColor: "#0d9488",
          fillOpacity: 0.34,
          weight: 2.5,
          dashArray: "6 4",
        },
        pointToLayer: (_, location) => L.circleMarker(location, { radius: 8 }),
        onEachFeature: ({ properties }, featureLayer) => {
          const popup = document.createElement("span");
          popup.textContent = properties.title;
          featureLayer.bindPopup(popup);
        },
      }).addTo(layer);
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
      if (selectedHazard) {
        moveToBounds(map, bounds, boundsOptions(map, true, showLavaPolygon || showAvalanche ? 15 : showLaharPolygon || showAshfallReport || showGasEvidence ? 13 : zoom, Boolean(selectedHazard)));
      }
    }
    return () => {
      layer.remove();
      radiusBoundsRef.current = null;
    };
  }, [ashfallReport, avalancheEvidence, gasEvidence, laharPolygon, lavaPolygon, mlEventDate, runoutCenter, scenario, scenarioKm, selectedHazard, showAshfallReport, showAvalanche, showGasEvidence, showLaharPolygon, showLavaPolygon, showMlScenario, showRaungScenario, visibleHazards, volcanoPanel, zoom]);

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
  const hudReport = visibleReports[0];
  const hudSpatial = showLavaPolygon ? lavaPolygon.properties : showLaharPolygon ? laharPolygon.properties
    : showAshfallReport ? ashfallReport : showAvalanche ? avalancheEvidence : showGasEvidence ? gasEvidence : null;
  const hudEvidence = scenario ? {
    kind: "Simulasi", title: scenarioLabel,
    description: `Jarak acuan ${kmFormatter.format(scenarioKm)} km. Perkiraan endapan ${kmFormatter.format(scenario.properties.area_km2)} km².`,
    metricLabel: showRaungScenario ? "Jarak asumsi skenario" : "Jarak acuan model",
    note: showRaungScenario ? "Model transfer belum divalidasi di Raung. Jarak skenario bukan pengamatan atau pembatasan resmi."
      : "Poligon riset, bukan batas resmi kawasan rawan bencana atau prediksi kejadian berikutnya.",
    source: scenario.properties.runout_source || scenario.properties.terrain_source,
    sourceLabel: scenario.properties.runout_source ? "Laporan jarak acuan MAGMA" : "Sumber medan model · BIG",
  } : hudSpatial ? {
    ...hudSpatial, kind: showGasEvidence ? "Bukti sumber emisi" : "Arsip / historis",
    title: hudSpatial.title || `${selectedHazard?.name} · ${hudSpatial.period || wilayah.gunung}`,
    source: hudSpatial.source || hudSpatial.sources?.[0]?.url,
    sourceLabel: hudSpatial.sourceLabel || hudSpatial.sources?.[0]?.label,
    note: showAshfallReport ? "Lingkaran acuan bukan gambaran sebaran abu di seluruh area."
      : showLavaPolygon ? "Batas merupakan perkiraan digitasi jejak historis." : undefined,
  } : showRockReference ? {
    kind: "Acuan pembatasan", title: useLiveRockRadius ? "Pembatasan PVMBG" : rockReference.source,
    description: useLiveRockRadius ? magmaRecommendation : rockReference.description,
    source: useLiveRockRadius ? "https://magma.esdm.go.id/" : rockReference.url,
    sourceLabel: useLiveRockRadius ? "MAGMA Indonesia · PVMBG" : rockReference.label,
    note: "Radius acuan tidak menunjukkan titik jatuh batu.",
  } : {
    kind: hudReport ? "Arsip laporan" : "Data terbatas",
    title: hudReport ? `${selectedHazard?.name} · ${hudReport.date}` : selectedHazard?.name,
    description: hudReport ? `${hudReport.advisory ? "Acuan pembatasan historis" : "Jarak pengamatan"} ${kmFormatter.format(hudReport.toKm)} km ke ${hudReport.direction}.`
      : "Belum tersedia laporan atau geometri yang cukup untuk bahaya ini pada gunung yang dipilih.",
    source: hudReport?.source,
  };
  const hudDistance = scenario ? scenarioKm : showAshfallReport ? ashfallReport.radiusMeters / 1000 : visibleHazards[0]?.radius?.meters / 1000;
  const satelliteNotice = (
    <div role="status" className={tileError || tilesLoading ? "geotemu-tile-notice bg-white px-4 py-2 text-xs text-slate-800" : "sr-only"}>
      {tileError ? `${MAP_MODES.find(({ value }) => value === basemapMode).label} belum tersedia. Grid koordinat aktif; penanda dan jalur tetap tampil.` : tilesLoading ? "Memuat peta dasar…" : ""}
    </div>
  );

  if (isWorkspace) {
    return (
      <section aria-label="Peta Kawasan" className="geotemu-map-stage" data-panel={panelOpen ? "open" : "closed"}>
        {canvas}
        {satelliteNotice}
        <MapModeSwitch modes={MAP_MODES} value={basemapMode} onChange={setBasemapMode} />
        <AnimatePresence>
          {volcanoPanel && <HazardDock key="hazard-dock" hazards={ERUPTION_HAZARDS} value={hazardFilter} onChange={setHazardFilter} />}
        </AnimatePresence>
        <AnimatePresence mode="wait">
          {volcanoPanel && selectedHazard && <HazardHUD key={`${wilayah.id}-${hazardFilter}`} name={hazardFilter}
            volcano={wilayah.gunung} index={ERUPTION_HAZARDS.indexOf(selectedHazard)} evidence={hudEvidence}
            reports={visibleReports} distance={hudDistance} onClose={() => setHazardFilter("")}
            exposure={exposure} exposureSurface={exposureSurface} exposureStatus={exposureStatus} onInspect={inspectExposure} />}
        </AnimatePresence>
        <AnimatePresence>
        {panel && !(volcanoPanel && selectedHazard) && (
          <MapDetailPanel key="map-detail" panel={panel}>
            {volcanoPanel && (
              <>
                <div className="geotemu-map-card geotemu-map-layers" hidden>
                  <div className="volcano-section-heading"><span className="volcano-section-icon"><PanelIcon name="layers" /></span><div><h2>Eksplorasi bahaya</h2><p>Pilih lapisan untuk ditampilkan di peta.</p></div></div>
                  <HazardSelect
                    label="Lapisan bahaya erupsi"
                    value={selectedHazard?.name ?? ""}
                    onChange={setHazardFilter}
                    options={[
                      { value: "", label: "Pilih bahaya" },
                      ...ERUPTION_HAZARDS.map(({ name }) => ({ value: name, label: name })),
                    ]}
                  />
                  {showRaungScenario && (
                    <div className="geotemu-map-scenario">
                      <strong>Raung · Simulasi ML transfer</strong>
                      <p>Jarak skenario {kmFormatter.format(scenarioKm)} km adalah asumsi. Tumpang tindih pada uji Semeru {kmFormatter.format(scenario.properties.mean_iou_semeru * 100)}%. Model belum divalidasi di Raung. Ikuti arahan PVMBG untuk keputusan lapangan.</p>
                      <p><a href={scenario.properties.terrain_source}>Sumber medan · DEMNAS BIG</a></p>
                    </div>
                  )}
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
                  {showLavaPolygon && (
                    <div className="geotemu-map-scenario">
                      <strong>Poligon aliran lava historis</strong>
                      {lavaPolygons.length > 1 && (
                        <>
                          <label htmlFor={lavaControlId}>Periode aliran lava</label>
                          <select id={lavaControlId} value={lavaPolygon.id}
                            onChange={(event) => setLavaEpisode(event.target.value)}>
                            {lavaPolygons.map(({ id, properties }) => (
                              <option value={id} key={id}>{properties.period}</option>
                            ))}
                          </select>
                        </>
                      )}
                      <p>
                        {lavaPolygon.properties.description}
                      </p>
                      <p>Posisi batas merupakan perkiraan digitasi. <a href={lavaPolygon.properties.source}>{lavaPolygon.properties.sourceLabel}</a></p>
                      {lavaPolygon.properties.crossCheck && (
                        <p>{lavaPolygon.properties.crossCheck}{" "}
                          <a href={lavaPolygon.properties.crossCheckSource}>{lavaPolygon.properties.crossCheckLabel}</a>
                        </p>
                      )}
                    </div>
                  )}
                  {showAvalanche && (
                    <div className="geotemu-map-scenario">
                      <strong>{avalancheEvidence.title}</strong>
                      <p>{avalancheEvidence.description}</p>
                      <p><a href={avalancheEvidence.source}>{avalancheEvidence.sourceLabel}</a></p>
                    </div>
                  )}
                  {showLaharPolygon && (
                    <div className="geotemu-map-scenario">
                      <strong>{laharPolygon.properties.title}</strong>
                      <p>{laharPolygon.properties.description}</p>
                      <p><a href={laharPolygon.properties.source}>{laharPolygon.properties.sourceLabel}</a></p>
                      {laharPolygon.properties.check && (
                        <p><a href={laharPolygon.properties.check}>{laharPolygon.properties.checkLabel}</a></p>
                      )}
                    </div>
                  )}
                  {showAshfallReport && (
                    <div className="geotemu-map-scenario">
                      <strong>{ashfallReport.title}</strong>
                      <p>{ashfallReport.description}</p>
                      <p>Radius acuan {kmFormatter.format(ashfallReport.radiusMeters / 1000)} km dari puncak ke titik representatif di {ashfallReport.farthestPlace}, Kecamatan {ashfallReport.farthestDistrict}. Sebaran abu di dalam lingkaran belum diketahui.</p>
                      <p><a href={ashfallReport.source}>{ashfallReport.sourceLabel}</a></p>
                      <p><a href={ashfallReport.check}>{ashfallReport.checkLabel}</a></p>
                      <p><a href="https://gis.bnpb.go.id/server/rest/services/inarisk/batas_administrasi/MapServer/4">Batas desa dan kelurahan · InaRISK BNPB</a></p>
                    </div>
                  )}
                  {showRockReference && (
                    <div className="geotemu-map-scenario">
                      <strong>{useLiveRockRadius ? "Radius pembatasan PVMBG" : rockReference.source}</strong>
                      <p>{useLiveRockRadius
                        ? "Lingkaran mengikuti radius pembatasan terkait lontaran batu pijar pada laporan MAGMA yang tersedia."
                        : rockReference.description}</p>
                      <p>Radius menunjukkan acuan bahaya. Titik jatuh batu belum dipetakan.</p>
                      <p><a href={useLiveRockRadius ? "https://magma.esdm.go.id/" : rockReference.url}>
                        {useLiveRockRadius ? "MAGMA Indonesia · PVMBG" : rockReference.label}
                      </a></p>
                    </div>
                  )}
                  {showGasEvidence && (
                    <div className="geotemu-map-scenario">
                      <strong>{gasEvidence.title}</strong>
                      <p>{gasEvidence.description}</p>
                      {gasEvidence.sources.map(({ url, label }) => (
                        <p key={url}><a href={url}>{label}</a></p>
                      ))}
                    </div>
                  )}
                  {selectedHazard && <ul className="geotemu-hazard-legend" aria-label="Legenda jenis bahaya">
                    {visibleHazards.map(({ name, color, radius }) => {
                      const simulated = scenario && name === "Awan panas";
                      const distance = simulated ? scenarioKm
                        : name === "Hujan abu" && ashfallReport ? ashfallReport.radiusMeters / 1000
                          : radius?.meters / 1000;
                      const evidence = name === "Aliran lava" && lavaPolygon
                        ? "Poligon historis · perkiraan digitasi"
                        : name === incandescentAvalancheHazard ? avalancheEvidence?.legend
                          : name === "Lahar" ? laharPolygon?.properties.legend
                            : name === "Hujan abu" ? ashfallReport?.legend
                              : name === "Gas beracun" ? gasEvidence?.legend : null;
                      return (
                        <li key={name}>
                          <span className="geotemu-hazard-line" aria-hidden="true" style={{ borderColor: color }} />
                          <span><strong>{name}</strong><small>{simulated ? scenarioLabel : evidence ?? radius?.source ?? "Data lokasi belum tersedia"}</small></span>
                          {Number.isFinite(distance) && <b>{kmFormatter.format(distance)} km</b>}
                        </li>
                      );
                    })}
                  </ul>}
                </div>
                {(runoutReports.length > 0 || selectedHazard) && (
                  <AnimatedAccordion className="geotemu-map-card volcano-runout" title="Jangkauan dari laporan MAGMA">
                    {visibleReports.length > 0 ? (
                      <ul>{visibleReports.map(({ hazard, date, fromKm, toKm, direction, source, advisory }) => (
                        <li key={source}>
                          {hazard} · {kmFormatter.format(fromKm)}{fromKm !== toKm && `–${kmFormatter.format(toKm)}`} km · {direction} ·{" "}
                          {advisory ? "Acuan pembatasan historis" : "Pengamatan"} · <a href={source}>{date}</a>
                        </li>
                      ))}</ul>
                    ) : <p>Belum ada laporan jarak untuk bahaya ini.</p>}
                  </AnimatedAccordion>
                )}
              </>
            )}
          </MapDetailPanel>
        )}
        </AnimatePresence>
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
