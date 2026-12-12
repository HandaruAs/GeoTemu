import { useCallback, useEffect, useRef, useState } from "react";
import { WILAYAH_LIST } from "../../data/mockGeoTemu";
import GeoMapCanvas from "../../components/shared/GeoMapCanvas";
import HeaderBar from "../../components/shared/HeaderBar";
import MagmaBanner from "../../components/shared/MagmaBanner";
import MasyarakatView from "./MasyarakatView";

export default function PublicMapView({
  area, setSelectedArea, setRole, loggedInRelawan, loggedInKoordinator, onLogoutRole, onLoginSuccess,
  magma, notice, liveBulletin, zones, researchRisk, poskos, poskoList, jalanRusakList,
  accessRoutes, targetLocations, accessRoutesError, roadReportsError, fase, setFase,
}) {
  const [panelKind, setPanelKind] = useState(null);
  const panelTrigger = useRef(null);

  const closePanel = useCallback(() => {
    setPanelKind(null);
    const trigger = panelTrigger.current;
    requestAnimationFrame(() => {
      if (trigger?.isConnected) trigger.focus({ preventScroll: true });
    });
  }, []);

  const selectVolcano = useCallback((id, trigger) => {
    panelTrigger.current = trigger;
    setSelectedArea(id);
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

  const panel = panelKind && {
    kind: panelKind,
    title: panelKind === "volcano" ? area.gunung : "Posko & akses",
    subtitle: panelKind === "volcano" ? area.lokasi : area.gunung,
    onClose: closePanel,
    content: panelKind === "volcano" ? (
      <MagmaBanner magma={magma} notice={notice} fase={fase} compact />
    ) : (
      <MasyarakatView fase={fase} setFase={setFase} poskoList={poskoList}
        poskosLoaded={Boolean(poskos?.data)} poskosError={poskos?.error}
        jalanRusakList={jalanRusakList} accessRoutes={accessRoutes}
        accessRoutesError={accessRoutesError} roadReportsError={roadReportsError} />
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
        loggedInRelawan={loggedInRelawan} loggedInKoordinator={loggedInKoordinator}
        onLogoutRole={onLogoutRole} onLoginSuccess={onLoginSuccess} />
      <GeoMapCanvas wilayah={area} overviewAreas={WILAYAH_LIST} onSelectVolcano={selectVolcano} panel={panel}
        magmaZone={liveBulletin?.kind === "zone" ? liveBulletin : null}
        impactZones={zones?.data} magmaRadius={liveBulletin?.kind === "report" && !liveBulletin.stale ? liveBulletin.radius : null}
        magmaRecommendation={liveBulletin?.rekomendasi} researchRisk={researchRisk?.data}
        poskoList={poskoList}
        jalanRusakList={fase === "sebelum" ? [] : jalanRusakList}
        accessRoutes={accessRoutes}
        targetLocations={targetLocations} />
    </main>
  );
}
