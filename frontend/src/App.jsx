import { useState } from "react";
import {
  WILAYAH_LIST,
  MAGMA_DATA_BY_AREA,
  POSKO_LIST,
  JALAN_RUSAK_TERVERIFIKASI,
  TUGAS_RELAWAN_MOCK,
} from "./data/mockGeoTemu";
import QuickLanding from "./components/shared/QuickLanding";
import IndonesiaMapBackdrop from "./components/shared/IndonesiaMapBackdrop";
import HeaderBar from "./components/shared/HeaderBar";
import MagmaBanner from "./components/shared/MagmaBanner";
import GeoMapCanvas from "./components/shared/GeoMapCanvas";
import MasyarakatView from "./pages/public/MasyarakatView";
import RelawanView from "./pages/relawan/RelawanView";
import KoordinatorGate from "./components/shared/KoordinatorGate";

export default function App() {
  const [showLanding, setShowLanding] = useState(true);
  const [selectedArea, setSelectedArea] = useState(WILAYAH_LIST[0].id);
  const [role, setRole] = useState("masyarakat"); // default: info publik
  const [fase, setFase] = useState("sebelum");
  const [selectedCoords, setSelectedCoords] = useState(null);

  const [relawanAccount, setRelawanAccount] = useState(null);
  const [koordinatorAccount, setKoordinatorAccount] = useState(null);

  const [tugasList, setTugasList] = useState(TUGAS_RELAWAN_MOCK);
  const [koordinatorNotifs, setKoordinatorNotifs] = useState([]);
  const [laporanMasuk, setLaporanMasuk] = useState([]);

  const activeWilayah = WILAYAH_LIST.find((w) => w.id === selectedArea);
  const magma = MAGMA_DATA_BY_AREA[selectedArea];
  const poskoByArea = POSKO_LIST.filter((p) => p.areaId === selectedArea);
  const jalanRusakByArea = JALAN_RUSAK_TERVERIFIKASI.filter(
    (j) => j.areaId === selectedArea
  );

  function handleEnterFromLanding(targetRole) {
    setRole(targetRole || "masyarakat");
    setShowLanding(false);
  }

  function handleUpdateTugasStatus(tugasId, newStatus, note, relawanNama) {
    let targetJudul = "";
    setTugasList((prev) =>
      prev.map((item) => {
        if (item.id === tugasId) {
          targetJudul = item.judul;
          return { ...item, status: newStatus, catatanRelawan: note };
        }
        return item;
      })
    );

    const waktuNow = new Date().toLocaleTimeString("id-ID", {
      hour: "2-digit",
      minute: "2-digit",
    });

    setKoordinatorNotifs((prev) => [
      {
        id: Date.now(),
        tugasId,
        tugasJudul: targetJudul || "Tugas Lapangan",
        statusBaru: newStatus,
        relawanNama,
        catatan: note,
        waktu: `${waktuNow} WIB`,
      },
      ...prev,
    ]);
  }

  function handleSubmitLaporan(newReport) {
    setLaporanMasuk((prev) => [{ id: Date.now(), ...newReport }, ...prev]);
  }

  function handleLogoutRole() {
    setRelawanAccount(null);
    setKoordinatorAccount(null);
    setRole("masyarakat");
  }

  if (showLanding) {
    return <QuickLanding magma={magma} onEnterApp={handleEnterFromLanding} />;
  }

  return (
    <div className="relative min-h-screen w-full overflow-x-clip px-4 py-5 text-slate-900 sm:px-6 lg:px-8">
      <IndonesiaMapBackdrop />

      <div className="relative z-10 w-full max-w-none space-y-4">
        <HeaderBar
          wilayahList={WILAYAH_LIST}
          selectedArea={selectedArea}
          setSelectedArea={setSelectedArea}
          role={role}
          setRole={setRole}
          loggedInRelawan={relawanAccount}
          loggedInKoordinator={koordinatorAccount}
          onLogoutRole={handleLogoutRole}
          onBackLanding={() => setShowLanding(true)}
        />

        <MagmaBanner magma={magma} fase={fase} />

        {role === "masyarakat" && (
          <MasyarakatView
            fase={fase}
            setFase={setFase}
            poskoList={poskoByArea}
            jalanRusakList={jalanRusakByArea}
            magma={magma}
            mapSlot={
              <GeoMapCanvas
                wilayah={activeWilayah}
                poskoList={poskoByArea}
                jalanRusakList={fase === "setelah" ? jalanRusakByArea : []}
                selectedCoords={selectedCoords}
                onSelectCoords={setSelectedCoords}
                heightClass="h-[540px] lg:h-[640px]"
              />
            }
          />
        )}

        {role === "relawan" && (
          <RelawanView
            account={relawanAccount}
            onLoginSuccess={(acc) => setRelawanAccount(acc)}
            onLogout={() => {
              setRelawanAccount(null);
              setRole("masyarakat");
            }}
            tugasList={tugasList}
            onUpdateTugasStatus={handleUpdateTugasStatus}
            selectedCoords={selectedCoords}
            onSubmitLaporan={handleSubmitLaporan}
            mapSlot={
              <GeoMapCanvas
                wilayah={activeWilayah}
                poskoList={poskoByArea}
                jalanRusakList={jalanRusakByArea}
                selectedCoords={selectedCoords}
                onSelectCoords={setSelectedCoords}
                allowPick={true}
                heightClass="h-[380px] lg:h-[430px]"
              />
            }
          />
        )}

        {role === "koordinator" && (
          <KoordinatorGate
            account={koordinatorAccount}
            onLoginSuccess={(acc) => setKoordinatorAccount(acc)}
            onLogout={() => {
              setKoordinatorAccount(null);
              setRole("masyarakat");
            }}
            notifications={koordinatorNotifs}
            laporanMasuk={laporanMasuk}
          />
        )}
      </div>
    </div>
  );
}