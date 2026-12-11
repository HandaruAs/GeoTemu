import { useEffect, useRef, useState } from "react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";

function escapeHTML(value = "") {
  return String(value).replace(/[&<>"']/g, (char) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  })[char]);
}

function createFallbackGridLayer() {
  const GridFallback = L.GridLayer.extend({
    createTile: function (coords) {
      const tile = document.createElement("canvas");
      const size = this.getTileSize();
      tile.width = size.x;
      tile.height = size.y;

      const ctx = tile.getContext("2d");
      ctx.fillStyle = "#f8fafc";
      ctx.fillRect(0, 0, size.x, size.y);

      ctx.strokeStyle = "#e2e8f0";
      ctx.lineWidth = 1;
      ctx.strokeRect(0, 0, size.x, size.y);

      ctx.fillStyle = "#64748b";
      ctx.font = "11px sans-serif";
      ctx.fillText(`Grid z:${coords.z} (${coords.x},${coords.y})`, 8, 18);

      return tile;
    },
  });

  return new GridFallback();
}

export default function GeoMapCanvas({
  wilayah,
  poskoList = [],
  jalanRusakList = [],
  routeCoords = [],
  targetCoords = null,
  selectedCoords,
  onSelectCoords,
  allowPick = false,
  heightClass = "h-[540px] lg:h-[640px]",
}) {
  const mapContainerRef = useRef(null);
  const mapInstanceRef = useRef(null);
  const layersGroupRef = useRef(null);
  const baseLayerRef = useRef(null);
  const fallbackLayerRef = useRef(null);

  const [basemapMode, setBasemapMode] = useState("street");
  const [tileError, setTileError] = useState(false);

  useEffect(() => {
    if (!mapContainerRef.current || mapInstanceRef.current) return;

    const initialCenter = wilayah?.center || [-8.125, 113.98];
    const initialZoom = wilayah?.zoom || 12;

    const map = L.map(mapContainerRef.current).setView(initialCenter, initialZoom);
    layersGroupRef.current = L.layerGroup().addTo(map);
    fallbackLayerRef.current = createFallbackGridLayer();
    mapInstanceRef.current = map;

    const timer = setTimeout(() => {
      map.invalidateSize();
    }, 120);

    return () => {
      clearTimeout(timer);
      map.remove();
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
    const map = mapInstanceRef.current;
    if (!map) return;

    setTileError(false);
    if (baseLayerRef.current) {
      map.removeLayer(baseLayerRef.current);
    }
    if (fallbackLayerRef.current && map.hasLayer(fallbackLayerRef.current)) {
      map.removeLayer(fallbackLayerRef.current);
    }

    const tileUrl =
      basemapMode === "satellite"
        ? "https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}"
        : "https://tile.openstreetmap.org/{z}/{x}/{y}.png";

    const attribution =
      basemapMode === "satellite"
        ? "&copy; Esri, Maxar, Earthstar Geographics"
        : "&copy; OpenStreetMap contributors";

    let errorCount = 0;
    const layer = L.tileLayer(tileUrl, {
      attribution,
      maxZoom: 18,
    });

    layer.on("tileerror", () => {
      errorCount += 1;
      if (errorCount >= 3) {
        setTileError(true);
        if (fallbackLayerRef.current && !map.hasLayer(fallbackLayerRef.current)) {
          fallbackLayerRef.current.addTo(map);
          fallbackLayerRef.current.bringToBack();
        }
      }
    });

    layer.addTo(map);
    baseLayerRef.current = layer;
  }, [basemapMode]);

  useEffect(() => {
    const map = mapInstanceRef.current;
    if (!map || !wilayah?.center) return;
    map.invalidateSize();
    map.setView(wilayah.center, wilayah.zoom || 12, { animate: true });
  }, [wilayah]);

  useEffect(() => {
    const map = mapInstanceRef.current;
    const group = layersGroupRef.current;
    if (!map || !group) return;

    group.clearLayers();

    poskoList.forEach((posko) => {
      if (typeof posko.lat !== "number" || typeof posko.lng !== "number") return;
      const isOpen = posko.status === "Buka";

      L.circleMarker([posko.lat, posko.lng], {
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
          .bindPopup(`Jalur aman menuju ${escapeHTML(posko.nama)}`)
          .addTo(group);
      }
    });

    jalanRusakList.forEach((jr) => {
      if (typeof jr.lat !== "number" || typeof jr.lng !== "number") return;

      L.circleMarker([jr.lat, jr.lng], {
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

    if (selectedCoords?.lat && selectedCoords?.lng) {
      L.circleMarker([selectedCoords.lat, selectedCoords.lng], {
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

    if (targetCoords?.lat && targetCoords?.lng) {
      L.circleMarker([targetCoords.lat, targetCoords.lng], {
        radius: 10,
        color: "#ffffff",
        weight: 3,
        fillColor: "#2563eb",
        fillOpacity: 0.95,
      })
        .bindPopup("Titik sasaran bantuan")
        .addTo(group);
    }
  }, [poskoList, jalanRusakList, selectedCoords, routeCoords, targetCoords]);

  function handleResetCenter() {
    const map = mapInstanceRef.current;
    if (!map) return;
    const targetCenter = wilayah?.center || [-8.125, 113.98];
    const targetZoom = wilayah?.zoom || 12;

    requestAnimationFrame(() => {
      map.invalidateSize();
      map.flyTo(targetCenter, targetZoom, { duration: 0.6 });
    });
  }

  return (
    <div className="overflow-hidden rounded-2xl border border-slate-200/90 bg-white shadow-2xs">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-200/80 px-4 py-3">
        <div className="flex flex-wrap items-center gap-3 text-xs text-slate-600">
          <span className="text-sm font-bold text-slate-900">Peta Kawasan</span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2.5 w-2.5 rounded-full bg-emerald-600" /> Posko dan Jalur Aman
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2.5 w-2.5 rounded-full bg-red-600" /> Jalan Rusak Terverifikasi
          </span>
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={handleResetCenter}
            className="cursor-pointer rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-bold text-slate-800 shadow-2xs transition hover:bg-slate-100 active:scale-[0.98]"
          >
            Pusatkan Kawasan
          </button>

          <div className="flex rounded-lg bg-slate-100 p-0.5 text-xs font-semibold">
            <button
              type="button"
              onClick={() => setBasemapMode("street")}
              className={`cursor-pointer rounded-md px-2.5 py-1 transition ${
                basemapMode === "street"
                  ? "bg-slate-900 text-white"
                  : "text-slate-600 hover:text-slate-900"
              }`}
            >
              Peta Jalan
            </button>
            <button
              type="button"
              onClick={() => setBasemapMode("satellite")}
              className={`cursor-pointer rounded-md px-2.5 py-1 transition ${
                basemapMode === "satellite"
                  ? "bg-slate-900 text-white"
                  : "text-slate-600 hover:text-slate-900"
              }`}
            >
              Satelit
            </button>
          </div>
        </div>
      </div>

      {tileError && (
        <div className="bg-amber-50 px-4 py-2 text-xs text-amber-900">
          Lapisan peta dasar sedang terkendala—grid koordinat aktif otomatis agar penanda posko, jalur, dan jalan rusak tetap jelas.
        </div>
      )}

      <div ref={mapContainerRef} className={`${heightClass} w-full`} />

      {allowPick && (
        <div className="border-t border-slate-100 bg-slate-50 px-4 py-2 text-xs text-slate-600">
          Klik langsung pada peta untuk menentukan titik koordinat laporan kondisi jalan.
        </div>
      )}
    </div>
  );
}
