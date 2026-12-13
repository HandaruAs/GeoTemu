import { useEffect, useState } from "react";
import { WILAYAH_LIST } from "./data/mockGeoTemu";
import { apiRequest, clearAuthToken, getAuthToken } from "./data/apiClient";
import { useCoordinatorData } from "./data/useCoordinatorData";
import { useLiveGeoTemu } from "./data/liveGeoTemu";
import IndonesiaMapBackdrop from "./components/shared/IndonesiaMapBackdrop";
import HeaderBar from "./components/shared/HeaderBar";
import MagmaBanner from "./components/shared/MagmaBanner";
import GeoMapCanvas from "./components/shared/GeoMapCanvas";
import PublicMapView from "./pages/public/PublicMapView";
import RelawanView from "./pages/relawan/RelawanView";
import KoordinatorGate from "./components/shared/KoordinatorGate";

function accountFromProfile(profile) {
  const user = profile.user;
  return {
    ...user,
    nama: user.name,
    peran: user.assigned_role || user.skill || (user.role === "volunteer" ? "Relawan" : "Koordinator"),
    areaId: profile.posko?.area,
    posko: profile.posko,
  };
}

function mapRoadReport(report, areaId) {
  const severityLabels = { light: "Ringan", moderate: "Sedang", severed: "Terputus / berat" };
  const repairLabels = { damaged: "Rusak", under_repair: "Sedang Diperbaiki", passable: "Dapat Dilalui" };
  return {
    id: report.id,
    areaId,
    lokasi: report.location_name,
    lat: report.lat,
    lng: report.lng,
    tingkat: severityLabels[report.severity] || report.severity,
    statusPerbaikan: repairLabels[report.repair_status] || "Rusak",
    catatan: report.description,
    updatedAt: report.status_updated_at,
    pelapor: report.reporter_name,
    reporterLat: report.reporter_lat,
    reporterLng: report.reporter_lng,
    reporterAccuracyM: report.reporter_accuracy_m,
    namaFile: report.photo_available ? "Foto terlampir" : "",
    photoAvailable: report.photo_available,
    statusVerifikasi: report.status,
  };
}

function mapPosko(posko) {
  if (!posko) return [];
  return [{
    id: posko.id,
    areaId: posko.area,
    nama: posko.name,
    lokasi: posko.address,
    kontak: posko.phone,
    status: posko.operational_status === "open" ? "Buka" : "Tutup",
    lat: posko.lat,
    lng: posko.lng,
    stok: posko.stock_note,
    joinToken: posko.join_token,
  }];
}

function mapVolunteer(volunteer, areaId) {
  return {
    ...volunteer,
    nama: volunteer.name,
    kontak: volunteer.phone,
    keahlian: volunteer.skill,
    areaId,
    status: volunteer.status === "verified" ? "Disetujui"
      : volunteer.status === "rejected" ? "Ditolak" : "Menunggu",
  };
}

function mapIncident(incident) {
  return {
    ...incident,
    judul: incident.title,
    jenis: incident.kind,
    catatan: incident.notes,
    status: incident.status === "open" ? "Aktif" : "Selesai",
    createdAt: incident.created_at,
  };
}

function mapTask(task) {
  const assignmentStatus = task.assignment_status || task.status;
  const labels = {
    invited: "Ditugaskan",
    accepted: "Diterima",
    in_progress: "Sedang Berjalan",
    done: "Selesai",
    declined: "Ditolak",
    open: "Terbuka",
    cancelled: "Dibatalkan",
  };
  return {
    ...task,
    judul: task.title,
    rutePilihan: [task.description, task.route_note].filter(Boolean).join(" · "),
    status: labels[assignmentStatus] || assignmentStatus,
    statusApi: assignmentStatus,
  };
}

export default function App() {
  const params = new URLSearchParams(window.location.search);
  const inviteMode = params.get("daftar") === "relawan";
  const mapArea = params.get(inviteMode ? "wilayah" : "peta");
  const directMapArea = WILAYAH_LIST.find(({ id }) => id === mapArea);
  const [selectedArea, setSelectedArea] = useState(directMapArea?.id ?? (inviteMode ? WILAYAH_LIST[0].id : "semeru"));
  const [role, setRole] = useState(inviteMode ? "relawan" : "masyarakat");
  const [fase, setFase] = useState("sebelum");
  const [selectedCoords, setSelectedCoords] = useState(null);
  const [relawanAccount, setRelawanAccount] = useState(null);
  const [koordinatorAccount, setKoordinatorAccount] = useState(null);
  const [volunteerTasks, setVolunteerTasks] = useState([]);
  const [volunteerRoutes, setVolunteerRoutes] = useState([]);
  const [taskReloadKey, setTaskReloadKey] = useState(0);
  const [operationError, setOperationError] = useState("");

  const activeWilayah = WILAYAH_LIST.find((area) => area.id === selectedArea);
  const liveData = useLiveGeoTemu(selectedArea);
  const { bulletin, poskos, zones, accessRoutes, targetLocations, roadReports } = liveData;
  const liveBulletin = bulletin?.data;
  const magma = liveBulletin ? {
    ...liveBulletin,
    updatedAt: liveBulletin.reportDate || new Date(liveBulletin.fetchedAt).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" }) + " WIB",
    sumber: "MAGMA Indonesia, PVMBG",
  } : {
    status: bulletin?.error ? "MAGMA sementara tidak tersedia" : "Memuat data MAGMA",
  };
  const livePoskos = poskos?.data ?? [];
  const publicRoads = (roadReports?.data ?? []).map((report) => mapRoadReport(report, selectedArea));
  const jalanRusakByArea = publicRoads;
  const coordinator = useCoordinatorData(
    role === "koordinator" && Boolean(koordinatorAccount),
    getAuthToken(),
  );
  const coordinatorPoskos = mapPosko(coordinator.posko);
  const pendingReports = coordinator.reports
    .filter((report) => report.status === "pending")
    .map((report) => mapRoadReport(report, selectedArea));
  const verifiedRoads = coordinator.reports
    .filter((report) => report.status === "verified")
    .map((report) => mapRoadReport(report, selectedArea));
  const volunteers = coordinator.volunteers.map((volunteer) => mapVolunteer(volunteer, coordinator.posko?.area));
  const incidents = coordinator.incidents.map(mapIncident);
  const accountArea = role === "koordinator"
    ? koordinatorAccount?.areaId
    : role === "relawan"
      ? relawanAccount?.areaId
      : null;
  const availableAreas = accountArea
    ? WILAYAH_LIST.filter((area) => area.id === accountArea)
    : WILAYAH_LIST;

  useEffect(() => {
    if (!getAuthToken()) return undefined;
    const controller = new AbortController();
    apiRequest("/api/me", { signal: controller.signal })
      .then((profile) => {
        if (controller.signal.aborted) return;
        const account = accountFromProfile(profile);
        if (profile.user.role === "coordinator") {
          setKoordinatorAccount(account);
          if (account.areaId) setSelectedArea(account.areaId);
          setRole("koordinator");
        } else if (profile.user.role === "volunteer") {
          setRelawanAccount(account);
          if (account.areaId) setSelectedArea(account.areaId);
          setRole("relawan");
        } else {
          clearAuthToken();
        }
      })
      .catch(() => {
        if (!controller.signal.aborted) clearAuthToken();
      });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    if (role !== "relawan" || !relawanAccount) return undefined;
    const controller = new AbortController();
    apiRequest("/api/volunteer/access-routes", { signal: controller.signal })
      .then((routes) => {
        if (!controller.signal.aborted) setVolunteerRoutes(routes);
      })
      .catch((error) => {
        if (!controller.signal.aborted) setOperationError(error.message);
      });
    return () => controller.abort();
  }, [role, relawanAccount]);

  useEffect(() => {
    if (role !== "relawan" || !relawanAccount) return undefined;
    const controller = new AbortController();
    apiRequest("/api/volunteer/tasks", { signal: controller.signal })
      .then((tasks) => {
        if (!controller.signal.aborted) setVolunteerTasks(tasks.map(mapTask));
      })
      .catch((error) => {
        if (!controller.signal.aborted) setOperationError(error.message);
      });
    return () => controller.abort();
  }, [role, relawanAccount, taskReloadKey]);

  function handleLogoutRole() {
    clearAuthToken();
    setSelectedCoords(null);
    setRelawanAccount(null);
    setKoordinatorAccount(null);
    setVolunteerTasks([]);
    setVolunteerRoutes([]);
    setRole("masyarakat");
    setOperationError("");
  }

  function handleLoginSuccess(profile, accountRole) {
    const roleByApiRole = { coordinator: "koordinator", volunteer: "relawan" };
    const resolvedRole = accountRole ?? roleByApiRole[profile.user.role];
    if (!resolvedRole) {
      clearAuthToken();
      setOperationError("Role akun tidak dikenali. Hubungi administrator.");
      return;
    }
    const account = accountFromProfile(profile);
    if (account.areaId) setSelectedArea(account.areaId);
    if (resolvedRole === "relawan") setRelawanAccount(account);
    if (resolvedRole === "koordinator") setKoordinatorAccount(account);
    setRole(resolvedRole);
    setOperationError("");
  }

  async function handleUpdateTaskStatus(taskId, newStatus, note) {
    const statusMap = {
      "Ditugaskan": "accepted",
      "Diterima": "accepted",
      "Sedang Berjalan": "in_progress",
      "Selesai": "done",
      "Ditolak": "declined",
    };
    try {
      await apiRequest(`/api/volunteer/tasks/${taskId}`, {
        method: "PATCH",
        body: { status: statusMap[newStatus] || newStatus, notes: note },
      });
      setTaskReloadKey((key) => key + 1);
      setOperationError("");
      return true;
    } catch (error) {
      setOperationError(error.message);
      return false;
    }
  }

  async function handleReviewReport(reportId, approved) {
    try {
      await apiRequest(`/api/coordinator/road-reports/${reportId}/${approved ? "verify" : "reject"}`, { method: "POST" });
      coordinator.refresh();
      if (approved) liveData.refresh();
      setOperationError("");
      return true;
    } catch (error) {
      setOperationError(error.message);
      return false;
    }
  }

  async function handleUpdateRoadStatus(reportId, status) {
    const statusMap = { "Rusak": "damaged", "Sedang Diperbaiki": "under_repair", "Dapat Dilalui": "passable" };
    try {
      await apiRequest(`/api/coordinator/road-reports/${reportId}/repair-status`, {
        method: "PATCH",
        body: { status: statusMap[status] || status },
      });
      coordinator.refresh();
      liveData.refresh();
      setOperationError("");
      return true;
    } catch (error) {
      setOperationError(error.message);
      return false;
    }
  }

  async function handleUpdatePosko(posko) {
    try {
      const updated = await apiRequest("/api/coordinator/posko", {
        method: "PATCH",
        body: {
          name: posko.nama,
          address: posko.lokasi,
          phone: posko.kontak,
          stock_note: posko.stok || "",
          operational_status: posko.status === "Buka" ? "open" : "closed",
          lat: Number(posko.lat),
          lng: Number(posko.lng),
        },
      });
      coordinator.refresh();
      setOperationError("");
      return updated;
    } catch (error) {
      setOperationError(error.message);
      return false;
    }
  }

  async function handleReviewVolunteer(id, approved, assignedRole) {
    try {
      await apiRequest(`/api/coordinator/volunteers/${id}/${approved ? "approve" : "reject"}`, {
        method: "POST",
        body: approved ? { assigned_role: assignedRole } : undefined,
      });
      coordinator.refresh();
      setOperationError("");
    } catch (error) {
      setOperationError(error.message);
    }
  }

  async function handleCreateIncident(incident) {
    try {
      await apiRequest("/api/coordinator/incidents", {
        method: "POST",
        body: {
          title: incident.judul,
          kind: incident.jenis,
          notes: incident.catatan,
          magma_event_ref: liveBulletin?.eventId || liveBulletin?.reportDate || "",
          magma_event_snapshot: liveBulletin ? {
            area: selectedArea,
            status: liveBulletin.status,
            rekomendasi: liveBulletin.rekomendasi,
            reportDate: liveBulletin.reportDate,
            fetchedAt: liveBulletin.fetchedAt,
          } : null,
          magma_fetched_at: liveBulletin?.fetchedAt || null,
        },
      });
      coordinator.refresh();
      setOperationError("");
      return true;
    } catch (error) {
      setOperationError(error.message);
      return false;
    }
  }

  async function handleCloseIncident(incidentId) {
    try {
      await apiRequest(`/api/coordinator/incidents/${incidentId}/close`, { method: "POST" });
      coordinator.refresh();
      setOperationError("");
      return true;
    } catch (error) {
      setOperationError(error.message);
      return false;
    }
  }

  async function handleCreateTask(task) {
    try {
      await apiRequest("/api/coordinator/tasks", {
        method: "POST",
        body: {
          title: task.judul,
          description: task.description || "",
          needed_count: Number(task.neededCount) || Math.max(1, task.volunteerIds?.length || 1),
          incident_id: task.incidentId ? Number(task.incidentId) : null,
          dest_lat: task.lat === "" ? null : Number(task.lat),
          dest_lng: task.lng === "" ? null : Number(task.lng),
          route_note: task.rutePilihan || "",
          route_geometry: task.routeGeometry || null,
          volunteer_ids: task.volunteerIds || [],
        },
      });
      coordinator.refresh();
      setOperationError("");
      return true;
    } catch (error) {
      setOperationError(error.message);
      return false;
    }
  }

  async function handleSaveRoute(route) {
    try {
      await apiRequest("/api/coordinator/access-routes", {
        method: "POST",
        body: {
          name: route.name,
          description: route.description,
          kind: route.kind,
          geometry: route.geometry,
        },
      });
      coordinator.refresh();
      setOperationError("");
      return true;
    } catch (error) {
      setOperationError(error.message);
      return false;
    }
  }

  async function handleSaveTarget(target) {
    try {
      await apiRequest("/api/coordinator/target-locations", {
        method: "POST",
        body: target,
      });
      coordinator.refresh();
      setOperationError("");
      return true;
    } catch (error) {
      setOperationError(error.message);
      return false;
    }
  }

  async function handleCreateRegistrationLink() {
    try {
      const { join_token: joinToken } = await apiRequest("/api/coordinator/posko/join-token", { method: "POST" });
      const url = new URL(window.location.href);
      url.search = "";
      url.searchParams.set("daftar", "relawan");
      url.searchParams.set("wilayah", coordinator.posko?.area || selectedArea);
      url.searchParams.set("token", joinToken);
      let clipboardWarning = "";
      if (navigator.clipboard?.writeText) {
        try {
          await navigator.clipboard.writeText(url.toString());
        } catch (error) {
          clipboardWarning = `Tautan berhasil dibuat, tetapi gagal disalin: ${error.message}`;
        }
      } else {
        clipboardWarning = "Tautan berhasil dibuat. Salin tautan yang ditampilkan.";
      }
      setOperationError(clipboardWarning);
      return url.toString();
    } catch (error) {
      setOperationError(error.message);
      throw error;
    }
  }

  async function handleSubmitReport(formData) {
    await apiRequest("/api/volunteer/road-reports", { method: "POST", body: formData });
  }

  if (role === "masyarakat") {
    return (
      <PublicMapView
        area={activeWilayah}
        setSelectedArea={setSelectedArea}
        setRole={setRole}
        loggedInRelawan={relawanAccount}
        loggedInKoordinator={koordinatorAccount}
        onLogoutRole={handleLogoutRole}
        onLoginSuccess={handleLoginSuccess}
        magma={magma}
        notice={null}
        liveBulletin={liveBulletin}
        zones={zones}
        poskos={poskos}
        poskoList={livePoskos}
        jalanRusakList={jalanRusakByArea}
        accessRoutes={accessRoutes?.data ?? []}
        targetLocations={targetLocations?.data ?? []}
        accessRoutesError={accessRoutes?.error}
        accessRoutesLoaded={Boolean(accessRoutes?.data)}
        roadReportsError={roadReports?.error}
        fase={fase}
        setFase={setFase}
      />
    );
  }

  return (
    <div className="relative min-h-screen w-full overflow-x-clip px-4 py-5 text-slate-900 sm:px-6 lg:px-8">
      <IndonesiaMapBackdrop />

      <div className="relative z-10 w-full max-w-none space-y-4">
        <HeaderBar
          wilayahList={availableAreas}
          selectedArea={selectedArea}
          setSelectedArea={setSelectedArea}
          role={role}
          setRole={setRole}
          loggedInRelawan={relawanAccount}
          loggedInKoordinator={koordinatorAccount}
          onLogoutRole={handleLogoutRole}
          onLoginSuccess={handleLoginSuccess}
        />

        <MagmaBanner magma={magma} notice={null} fase={fase} />
        {operationError && (
          <p role="alert" className="rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-800">
            {operationError}
          </p>
        )}
        {coordinator.error && role === "koordinator" && koordinatorAccount && (
          <p role="alert" className="rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-800">
            Gagal memuat data koordinator: {coordinator.error}
          </p>
        )}
        {(!poskos || poskos.error) && (
          <p role="status" className="rounded-xl bg-slate-50 p-3 text-sm text-slate-700">
            {poskos?.error ? "Daftar posko sementara tidak tersedia." : "Memuat daftar posko…"}
          </p>
        )}

        {role === "relawan" && (
          <RelawanView
            account={relawanAccount}
            onLoginSuccess={(profile) => handleLoginSuccess(profile, "relawan")}
            onLogout={handleLogoutRole}
            tugasList={volunteerTasks}
            accessRoutes={volunteerRoutes}
            onUpdateTugasStatus={handleUpdateTaskStatus}
            selectedCoords={selectedCoords}
            onSelectCoords={setSelectedCoords}
            onSubmitLaporan={handleSubmitReport}
            areaId={selectedArea}
            mapSlot={
              <GeoMapCanvas
                wilayah={activeWilayah}
                poskoList={livePoskos}
                jalanRusakList={jalanRusakByArea}
                accessRoutes={accessRoutes?.data ?? []}
                targetLocations={targetLocations?.data ?? []}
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
            onLoginSuccess={(profile) => handleLoginSuccess(profile, "koordinator")}
            onLogout={handleLogoutRole}
            notifications={[]}
            laporanMasuk={pendingReports}
            relawanDaftar={volunteers}
            poskoList={coordinatorPoskos}
            wilayahList={availableAreas}
            selectedArea={selectedArea}
            magma={liveBulletin}
            jalanData={verifiedRoads}
            incidents={incidents.filter((incident) => incident.status === "Aktif")}
            tasks={coordinator.tasks.map(mapTask)}
            accessRoutes={coordinator.accessRoutes}
            targetLocations={coordinator.targetLocations}
            selectedCoords={selectedCoords}
            onCreateIncident={handleCreateIncident}
            onCloseIncident={handleCloseIncident}
            onReviewReport={handleReviewReport}
            onUpdateJalanStatus={handleUpdateRoadStatus}
            onReviewVolunteer={handleReviewVolunteer}
            onUpdatePosko={handleUpdatePosko}
            onAddTugas={handleCreateTask}
            onSaveRoute={handleSaveRoute}
            onSaveTarget={handleSaveTarget}
            onCreateRegistrationLink={handleCreateRegistrationLink}
            mapSlot={
              <GeoMapCanvas
                wilayah={activeWilayah}
                poskoList={livePoskos}
                jalanRusakList={verifiedRoads}
                accessRoutes={coordinator.accessRoutes}
                targetLocations={coordinator.targetLocations}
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
