import { useState } from "react";
import {
  WILAYAH_LIST,
  TUGAS_RELAWAN_MOCK,
} from "./data/mockGeoTemu";
import { useLiveGeoTemu } from "./data/liveGeoTemu";
import QuickLanding from "./components/shared/QuickLanding";
import IndonesiaMapBackdrop from "./components/shared/IndonesiaMapBackdrop";
import HeaderBar from "./components/shared/HeaderBar";
import MagmaBanner from "./components/shared/MagmaBanner";
import GeoMapCanvas from "./components/shared/GeoMapCanvas";
import MasyarakatView from "./pages/public/MasyarakatView";
import RelawanView from "./pages/relawan/RelawanView";
import KoordinatorGate from "./components/shared/KoordinatorGate";

export default function App() {
  const inviteMode = new URLSearchParams(window.location.search).get("daftar") === "relawan";
  const mapArea = new URLSearchParams(window.location.search).get("peta");
  const directMapArea = WILAYAH_LIST.find(({ id }) => id === mapArea);
  const [showLanding, setShowLanding] = useState(!inviteMode && !directMapArea);
  const [selectedArea, setSelectedArea] = useState(directMapArea?.id ?? WILAYAH_LIST[0].id);
  const [role, setRole] = useState(inviteMode ? "relawan" : "masyarakat"); // default: info publik
  const [fase, setFase] = useState("sebelum");
  const [selectedCoords, setSelectedCoords] = useState(null);

  const [relawanAccount, setRelawanAccount] = useState(null);
  const [koordinatorAccount, setKoordinatorAccount] = useState(null);

  const [tugasList, setTugasList] = useState(TUGAS_RELAWAN_MOCK);
  const [koordinatorNotifs, setKoordinatorNotifs] = useState([]);
  const [laporanMasuk, setLaporanMasuk] = useState([]);
  const [relawanDaftar, setRelawanDaftar] = useState([]);
  const [poskoData, setPoskoData] = useState([]);
  const [jalanData, setJalanData] = useState([]);
  const [bahayaData, setBahayaData] = useState({});
  const [tautanPendaftaran, setTautanPendaftaran] = useState("");
  const [incidentList, setIncidentList] = useState([]);

  const activeWilayah = WILAYAH_LIST.find((w) => w.id === selectedArea);
  const { bulletin, poskos, risk, zones } = useLiveGeoTemu(selectedArea);
  const liveBulletin = bulletin?.data;
  const magma = liveBulletin ? {
    ...liveBulletin,
    updatedAt: liveBulletin.reportDate || new Date(liveBulletin.fetchedAt).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" }) + " WIB",
    sumber: "MAGMA Indonesia, PVMBG",
  } : {
    status: bulletin?.error ? "MAGMA sementara tidak tersedia" : "Memuat data MAGMA",
  };
  const livePoskos = poskos?.data ?? [];
  const staffPoskos = [
    ...livePoskos.map((posko) => poskoData.find((item) => item.id === posko.id) ?? posko),
    ...poskoData.filter((item) => item.areaId === selectedArea && typeof item.id === "string"),
  ];
  const jalanRusakByArea = jalanData.filter(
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

  function handleReviewReport(reportId, approved) {
    const report = laporanMasuk.find((item) => item.id === reportId);
    if (report && approved) {
      setJalanData((prev) => [{ id: `jr-${reportId}`, areaId: report.areaId, lokasi: report.lokasi, lat: report.lat, lng: report.lng, tingkat: report.tingkat, statusPerbaikan: "Rusak", catatan: report.catatan, updatedAt: new Date().toLocaleString("id-ID") }, ...prev]);
    }
    setLaporanMasuk((prev) => prev.filter((item) => item.id !== reportId));
  }

  function handleUpdateJalanStatus(jalanId, statusPerbaikan) {
    setJalanData((prev) =>
      prev.map((jalan) =>
        jalan.id === jalanId
          ? {
              ...jalan,
              statusPerbaikan,
              updatedAt: new Date().toLocaleString("id-ID"),
            }
          : jalan
      )
    );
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

        <MagmaBanner magma={magma} notice={bahayaData[selectedArea]} fase={fase} />
        {(!poskos || poskos.error) && (
          <p role="status" className="rounded-xl bg-slate-50 p-3 text-sm text-slate-700">
            {poskos?.error ? "Daftar posko sementara tidak tersedia." : "Memuat daftar posko…"}
          </p>
        )}

        {role === "masyarakat" && (
          <MasyarakatView
            fase={fase}
            setFase={setFase}
            poskoList={livePoskos}
            poskosLoaded={Boolean(poskos?.data)}
            jalanRusakList={jalanRusakByArea}
            mapSlot={
              <GeoMapCanvas
                wilayah={activeWilayah}
                onSelectHazardArea={setSelectedArea}
                magmaZone={liveBulletin?.kind === "zone" ? liveBulletin : null}
                impactZones={zones?.data}
                magmaRadius={liveBulletin?.kind === "report" && !liveBulletin.stale ? liveBulletin.radius : null}
                magmaRecommendation={liveBulletin?.rekomendasi}
                researchRisk={risk?.data}
                poskoList={livePoskos}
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
            onSubmitRegistration={(data) => setRelawanDaftar((prev) => [{ id: Date.now(), ...data, status: "Menunggu" }, ...prev])}
            registrationLink={tautanPendaftaran}
            areaId={selectedArea}
            mapSlot={
              <GeoMapCanvas
                wilayah={activeWilayah}
                poskoList={livePoskos}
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
            relawanDaftar={relawanDaftar}
            poskoList={staffPoskos}
            wilayahList={WILAYAH_LIST}
            selectedArea={selectedArea}
            magma={bahayaData[selectedArea]}
            jalanData={jalanRusakByArea}
            incidents={incidentList.filter((item) => item.areaId === selectedArea)}
            selectedCoords={selectedCoords}
            onCreateIncident={(incident) =>
              setIncidentList((prev) => [
                {
                  id: `incident-${Date.now()}`,
                  areaId: selectedArea,
                  status: "Aktif",
                  createdAt: new Date().toLocaleString("id-ID"),
                  ...incident,
                },
                ...prev,
              ])
            }
            onCloseIncident={(incidentId) =>
              setIncidentList((prev) =>
                prev.map((item) =>
                  item.id === incidentId
                    ? {
                        ...item,
                        status: "Selesai",
                        closedAt: new Date().toLocaleString("id-ID"),
                      }
                    : item
                )
              )
            }
            onReviewReport={handleReviewReport}
            onUpdateJalanStatus={handleUpdateJalanStatus}
            onPanggilRelawan={(peran, pesan) => {
              const dipanggil = relawanDaftar.filter(
                (item) =>
                  item.areaId === selectedArea &&
                  item.status === "Disetujui" &&
                  (peran === "Semua Peran" ||
                    item.assignedRole === peran ||
                    item.keahlian === peran)
              );
              setKoordinatorNotifs((prev) => [
                {
                  id: Date.now(),
                  tugasJudul: `Panggilan ${peran}`,
                  statusBaru: "Dipanggil",
                  relawanNama: dipanggil.length
                    ? dipanggil.map((item) => item.nama).join(", ")
                    : "Belum ada relawan cocok",
                  catatan: pesan,
                  waktu: new Date().toLocaleTimeString("id-ID", {
                    hour: "2-digit",
                    minute: "2-digit",
                  }),
                },
                ...prev,
              ]);
            }}
            onReviewVolunteer={(id, approved, assignedRole) => setRelawanDaftar((prev) => prev.map((v) => v.id === id ? { ...v, status: approved ? "Disetujui" : "Ditolak", assignedRole: approved ? assignedRole : v.assignedRole } : v))}
            onUpdatePosko={(updated) => setPoskoData((prev) => [...prev.filter((p) => p.id !== updated.id), updated])}
            onAddPosko={(posko) => setPoskoData((prev) => [...prev, { ...posko, id: `posko-${Date.now()}`, areaId: selectedArea }])}
            onAddTugas={(tugas) => setTugasList((prev) => [{ ...tugas, id: `tgs-${Date.now()}`, status: "Ditugaskan" }, ...prev])}
            onUpdateBahaya={(update) => setBahayaData((prev) => ({ ...prev, [selectedArea]: { ...prev[selectedArea], ...update } }))}
            onCreateRegistrationLink={() => {
              const url = `${window.location.origin}${window.location.pathname}?daftar=relawan&wilayah=${selectedArea}`;
              setTautanPendaftaran(url);
              navigator.clipboard?.writeText(url).catch(() => {});
            }}
            registrationLink={tautanPendaftaran}
            mapSlot={
              <GeoMapCanvas
                wilayah={activeWilayah}
                poskoList={staffPoskos}
                jalanRusakList={jalanRusakByArea}
                selectedCoords={selectedCoords}
                onSelectCoords={setSelectedCoords}
                allowPick={true}
                heightClass="h-[430px] lg:h-[500px]"
              />
            }
          />
        )}
      </div>
    </div>
  );
}
