import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { WILAYAH_LIST } from "../../data/mockGeoTemu";
import GeoMapCanvas from "../../components/shared/GeoMapCanvas";
import HeaderBar from "../../components/shared/HeaderBar";
import MagmaBanner from "../../components/shared/MagmaBanner";
import MasyarakatView from "./MasyarakatView";

export default function PublicMapView({
  area, setSelectedArea, setRole, loggedInRelawan, loggedInKoordinator, onLogoutRole, onLoginSuccess,
  magma, notice, liveBulletin, zones, poskos, poskoList, jalanRusakList,
  accessRoutes, targetLocations, safeZones = [], accessRoutesError, accessRoutesLoaded, roadReportsError, fase, setFase,
}) {
  const [panelKind, setPanelKind] = useState(null);
  const [catalog, setCatalog] = useState(null);
  const [catalogError, setCatalogError] = useState(false);
  const [catalogRetry, setCatalogRetry] = useState(0);
  const [selectedVolcano, setSelectedVolcano] = useState(null);
  const panelTrigger = useRef(null);

  useEffect(() => {
    const controller = new AbortController();
    let timer;
    async function loadCatalog() {
      let nextRefresh = 120000;
      try {
        const response = await fetch("/api/magma/volcanoes", {
          signal: AbortSignal.any([controller.signal, AbortSignal.timeout(10000)]),
        });
        if (!response.ok) throw new Error(`HTTP ${response.status}`);
        const { data } = await response.json();
        if (!Array.isArray(data?.item) || !data.item.some((item) =>
          Number.isFinite(item?.ga_lat_gapi) && Number.isFinite(item?.ga_lon_gapi))) {
          throw new Error("Katalog gunung tidak memuat koordinat.");
        }
        if (controller.signal.aborted) return;
        setCatalog(data);
        setCatalogError(false);
      } catch {
        if (controller.signal.aborted) return;
        setCatalogError(true);
        nextRefresh = 10000;
      }
      timer = setTimeout(loadCatalog, nextRefresh);
    }
    loadCatalog();
    return () => {
      controller.abort();
      clearTimeout(timer);
    };
  }, [catalogRetry]);

  const volcanoes = useMemo(() => catalog ? catalog.item.map((item) => ({
    id: item.ga_code === "SMR" ? "semeru" : item.ga_code === "RAU" ? "raung" : item.ga_code,
    gunung: item.ga_nama_gapi,
    lokasi: [item.ga_kab_gapi, item.ga_prov_gapi].filter(Boolean).join(", "),
    center: [item.ga_lat_gapi, item.ga_lon_gapi],
    zoom: 12,
    level: item.ga_status,
    elevation: item.ga_elev_gapi,
    since: item.since?.date,
  })).filter(({ center }) => center.every(Number.isFinite)) : WILAYAH_LIST, [catalog]);

  const closePanel = useCallback(() => {
    setPanelKind(null);
    const trigger = panelTrigger.current;
    requestAnimationFrame(() => {
      if (trigger?.isConnected) trigger.focus({ preventScroll: true });
    });
  }, []);

  const selectVolcano = useCallback((id, trigger) => {
    panelTrigger.current = trigger;
    setSelectedVolcano(id);
    if (WILAYAH_LIST.some((entry) => entry.id === id)) setSelectedArea(id);
    setPanelKind("volcano");
  }, [setSelectedArea]);

  useEffect(() => {
    if (!panelKind) return;
    function handleEscape(event) {
      if (event.key === "Escape" && !event.defaultPrevented) closePanel();
    }
    document.addEventListener("keydown", handleEscape);
    return () => document.removeEventListener("keydown", handleEscape);
  }, [closePanel, panelKind]);

  const volcano = volcanoes.find(({ id }) => id === selectedVolcano) ?? area;
  const hasLocalData = WILAYAH_LIST.some(({ id }) => id === volcano.id);
  const panel = panelKind && {
    kind: panelKind === "volcano" && !hasLocalData ? "catalog" : panelKind,
    title: panelKind === "volcano" ? volcano.gunung : "Posko & akses",
    subtitle: panelKind === "volcano" ? volcano.lokasi : area.gunung,
    onClose: closePanel,
    content: panelKind === "volcano" ? (
      <>
        {catalog && <section className="volcano-overview" aria-label="Ringkasan gunung">
          <div className="volcano-facts">
            {volcano.level > 0 && <div><span>Tingkat aktivitas</span><strong>Level {volcano.level}</strong>{volcano.since && <small>Sejak {new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(volcano.since))}</small>}</div>}
            {volcano.elevation != null && <div><span>Ketinggian puncak</span><strong>{volcano.elevation.toLocaleString("id-ID")} <em>mdpl</em></strong><small>Meter di atas permukaan laut</small></div>}
          </div>
          <p className="volcano-catalog-source">MAGMA Indonesia, PVMBG <span>· {catalog.stale ? "Data tersimpan · " : ""}Diambil {new Date(catalog.fetched_at).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" })} WIB</span></p>
        </section>}
        {hasLocalData && <MagmaBanner magma={magma} notice={notice} fase={fase} compact />}
      </>
    ) : (
      <MasyarakatView
        fase={fase}
        setFase={setFase}
        poskoList={poskoList}
        poskosLoaded={Boolean(poskos?.data)}
        poskosError={poskos?.error}
        jalanRusakList={jalanRusakList}
        accessRoutes={accessRoutes}
        safeZones={safeZones}
        magma={magma}
        notice={notice}
        accessRoutesError={accessRoutesError}
        roadReportsError={roadReportsError}
      />
    ),
  };

  return (
    <main className="geotemu-map-shell">
      <HeaderBar role="masyarakat" setRole={setRole} accessOpen={panelKind === "access"}
        onShowMap={() => setPanelKind(null)}
        onShowAccess={(event) => {
          if (panelKind === "access") {
            closePanel();
          } else {
            panelTrigger.current = event.currentTarget;
            setPanelKind("access");
          }
        }}
        loggedInRelawan={loggedInRelawan} loggedInKoordinator={loggedInKoordinator} onLogoutRole={onLogoutRole} onLoginSuccess={onLoginSuccess} />
      {catalogError && <div className="absolute top-24 left-4 z-2 max-w-[calc(100%-2rem)] rounded-xl bg-white px-3 py-2 text-sm shadow-sm">
        <p role="status">{catalog
          ? "Pembaruan katalog MAGMA tertunda. Menampilkan data terakhir; mencoba lagi otomatis."
          : `Katalog MAGMA belum tersedia. Sementara menampilkan ${WILAYAH_LIST.length} gunung cadangan; mencoba lagi otomatis.`}</p>
        <button type="button" className="mt-1 min-h-11 cursor-pointer font-bold text-[#872738] underline underline-offset-2"
          onClick={() => setCatalogRetry((value) => value + 1)}>Coba lagi</button>
      </div>}
      {!catalog && !catalogError && <p role="status" className="absolute top-24 left-4 z-2 rounded-xl bg-white px-3 py-2 text-sm">Memuat peta dan katalog gunung MAGMA…</p>}
      {(catalog || catalogError) && <GeoMapCanvas wilayah={panelKind === "volcano" ? volcano : area} overviewAreas={volcanoes} onSelectVolcano={selectVolcano} panel={panel}
        magmaZone={liveBulletin?.kind === "zone" ? liveBulletin : null}
        impactZones={zones?.data} magmaRadius={liveBulletin?.kind === "report" && !liveBulletin.stale ? liveBulletin.radius : null}
        magmaRecommendation={liveBulletin?.rekomendasi}
        poskoList={poskoList}
        jalanRusakList={fase === "sebelum" ? [] : jalanRusakList}
        accessRoutes={accessRoutes}
        exposureStatus={{ poskos: poskos?.error ? "error" : poskos?.data ? "ready" : "loading", routes: accessRoutesError ? "error" : accessRoutesLoaded ? "ready" : "loading" }}
        targetLocations={targetLocations} />}
    </main>
  );
}
