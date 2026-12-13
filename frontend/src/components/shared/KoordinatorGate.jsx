import { cloneElement, useEffect, useState } from "react";
import RouteRecommendation from "./RouteRecommendation";
import { apiBlob, apiRequest, setAuthToken } from "../../data/apiClient";

function haversineKm(from, to) {
  if (!from?.lat || !from?.lng || !to?.lat || !to?.lng) return null;
  const earthRadiusKm = 6371;
  const toRad = (value) => (value * Math.PI) / 180;
  const latitudeDifference = toRad(to.lat - from.lat);
  const longitudeDifference = toRad(to.lng - from.lng);
  const a =
    Math.sin(latitudeDifference / 2) ** 2 +
    Math.cos(toRad(from.lat)) *
      Math.cos(toRad(to.lat)) *
      Math.sin(longitudeDifference / 2) ** 2;
  return earthRadiusKm * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
}

export default function KoordinatorGate({
  account,
  onLoginSuccess,
  onLogout,
  laporanMasuk = [],
  relawanDaftar = [],
  poskoList = [],
  wilayahList = [],
  selectedArea,
  magma,
  onReviewReport,
  onReviewVolunteer,
  onUpdatePosko,
  onAddTugas,
  onCreateRegistrationLink,
  mapSlot,
  jalanData = [],
  incidents = [],
  selectedCoords,
  onCreateIncident,
  onCloseIncident,
  onUpdateJalanStatus,
  onSaveRoute,
  onSaveTarget,
  onSaveSafeZone,
  tasks = [],
  accessRoutes = [],
  targetLocations = [],
}) {
  const [form, setForm] = useState({
    email: "",
    password: "",
    error: "",
  });
  const [registerForm, setRegisterForm] = useState({
    name: "",
    email: "",
    phone: "",
    password: "",
    inviteCode: "",
    area: selectedArea,
    poskoName: "",
    poskoAddress: "",
    poskoPhone: "",
    lat: "",
    lng: "",
  });
  const [poskoDraft, setPoskoDraft] = useState({});
  const [poskoFeedback, setPoskoFeedback] = useState({});
  const [registrationMenuOpen, setRegistrationMenuOpen] = useState(false);
  const [registrationFeedback, setRegistrationFeedback] = useState(null);
  const [generatedRegistrationLink, setGeneratedRegistrationLink] = useState("");
  const [registrationLinkError, setRegistrationLinkError] = useState("");
  const [photoPreview, setPhotoPreview] = useState(null);
  const [photoError, setPhotoError] = useState("");
  const [peranRelawan, setPeranRelawan] = useState({});
  const [tugasBaru, setTugasBaru] = useState({ judul: "", rutePilihan: "", lat: "", lng: "", neededCount: "1", volunteerIds: [], incidentId: "" });
  const [routeCoords, setRouteCoords] = useState([]);
  const [routeDraft, setRouteDraft] = useState({ name: "", kind: "main" });
  const [safeZoneDraft, setSafeZoneDraft] = useState({
    name: "",
    status: "Aman Ditempati",
    notes: "",
  });
  const [safeZoneSavedMsg, setSafeZoneSavedMsg] = useState("");
  const [recommendedRoute, setRecommendedRoute] = useState(null);
  const [targetCoords, setTargetCoords] = useState(null);
  const [incidentDraft, setIncidentDraft] = useState({ judul: "", jenis: "Erupsi", catatan: "" });
  const tugasTarget = {
    lat: Number(tugasBaru.lat),
    lng: Number(tugasBaru.lng),
  };
  const titikRusakTerdekat = jalanData
    .filter((jalan) => jalan.lat && jalan.lng)
    .map((jalan) => ({
      ...jalan,
      jarakKm: haversineKm(
        tugasTarget,
        { lat: jalan.lat, lng: jalan.lng }
      ),
    }))
    .filter((jalan) => jalan.jarakKm !== null)
    .sort((a, b) => a.jarakKm - b.jarakKm)[0];

  useEffect(() => () => {
    if (photoPreview?.url) URL.revokeObjectURL(photoPreview.url);
  }, [photoPreview]);

  async function handleViewReportPhoto(reportId) {
    setPhotoError("");
    try {
      const blob = await apiBlob(`/api/coordinator/road-reports/${reportId}/photo`);
      setPhotoPreview({ id: reportId, url: URL.createObjectURL(blob) });
    } catch (error) {
      setPhotoError(error.message);
    }
  }

  async function handleSubmit(e) {
    e.preventDefault();
    try {
      const session = await apiRequest("/api/auth/login", {
        method: "POST",
        body: { email: form.email, password: form.password },
      });
      if (session.user.role !== "coordinator") {
        setForm((prev) => ({ ...prev, error: "Akun ini bukan akun koordinator." }));
        return;
      }
      setAuthToken(session.token);
      setForm((prev) => ({ ...prev, error: "" }));
      onLoginSuccess(session);
    } catch (error) {
      setForm((prev) => ({ ...prev, error: error.message }));
    }
  }

  async function handleRegisterSubmit(event) {
    event.preventDefault();
    const latEmpty = registerForm.lat === "";
    const lngEmpty = registerForm.lng === "";
    if (latEmpty !== lngEmpty) {
      setRegistrationFeedback({ type: "error", text: "Isi koordinat lintang dan bujur bersamaan." });
      return;
    }
    try {
      await apiRequest("/api/auth/register/coordinator", {
        method: "POST",
        body: {
          name: registerForm.name,
          email: registerForm.email,
          phone: registerForm.phone,
          password: registerForm.password,
          invite_code: registerForm.inviteCode,
          area: registerForm.area,
          posko: {
            name: registerForm.poskoName,
            address: registerForm.poskoAddress,
            phone: registerForm.poskoPhone,
            lat: Number(registerForm.lat),
            lng: Number(registerForm.lng),
          },
        },
      });
      setRegisterForm({
        name: "",
        email: "",
        phone: "",
        password: "",
        inviteCode: "",
        area: selectedArea,
        poskoName: "",
        poskoAddress: "",
        poskoPhone: "",
        lat: "",
        lng: "",
      });
      setRegistrationFeedback({ type: "success", text: "Koordinator dan posko berhasil didaftarkan." });
    } catch (error) {
      setRegistrationFeedback({ type: "error", text: error.message });
    }
  }

  async function handleCreateRegistrationLink() {
    setRegistrationLinkError("");
    try {
      setGeneratedRegistrationLink(await onCreateRegistrationLink?.());
    } catch (error) {
      setRegistrationLinkError(error.message);
    }
  }

  if (!account) {
    return (
      <div className="mx-auto max-w-lg rounded-2xl border border-slate-200/90 bg-white/95 p-6 shadow-2xs">
        <span className="inline-block rounded-md bg-red-50 px-2.5 py-1 text-[11px] font-bold tracking-wider text-red-700 uppercase ring-1 ring-red-200">
          LOGIN KOORDINATOR POSKO
        </span>
        <h2 className="mt-3 text-xl font-extrabold text-slate-900">
          Masuk ke Dashboard Koordinator
        </h2>
        <p className="mt-1 text-xs text-slate-500">
          Akses khusus koordinator posko untuk memantau notifikasi progres tugas relawan, memverifikasi laporan jalan rusak, dan mengelola posko.
        </p>

        <form onSubmit={handleSubmit} className="mt-5 space-y-3.5">
          <div>
            <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
              EMAIL KOORDINATOR
            </label>
            <input
              type="email"
              name="username"
              autoComplete="username"
              required
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              className="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
            />
          </div>

          <div>
            <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
              KATA SANDI
            </label>
            <input
              type="password"
              name="password"
              autoComplete="current-password"
              required
              value={form.password}
              onChange={(e) => setForm({ ...form, password: e.target.value })}
              className="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
            />
          </div>

          {form.error && (
            <p className="rounded-xl border border-red-200 bg-red-50 p-3 text-xs text-red-800">
              {form.error}
            </p>
          )}

          <div className="flex flex-wrap gap-2 pt-1">
            <button
              type="submit"
              className="cursor-pointer rounded-xl bg-red-600 px-5 py-2.5 text-xs font-bold text-white transition hover:bg-red-700"
            >
              Masuk sebagai Koordinator
            </button>
          </div>
        </form>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200/90 bg-white/95 px-5 py-3.5 shadow-2xs">
        <div>
          <span className="text-xs font-bold text-red-700">
            ● Koordinator Terverifikasi: {account.nama}
          </span>
          <h2 className="text-base font-extrabold text-slate-900">
            Pusat Pemantauan Tugas Relawan & Laporan Masuk
          </h2>
        </div>

        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            aria-expanded={registrationMenuOpen}
            aria-controls="coordinator-registration"
            onClick={() => {
              setRegistrationMenuOpen((open) => !open);
              setRegistrationFeedback(null);
              setRegisterForm((current) => ({ ...current, area: selectedArea }));
            }}
            className="cursor-pointer rounded-xl bg-red-600 px-3.5 py-2 text-xs font-bold text-white transition hover:bg-red-700"
          >
            Daftarkan koordinator &amp; posko
          </button>
          <button
            type="button"
            onClick={onLogout}
            className="cursor-pointer rounded-xl border border-slate-200 px-3.5 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
          >
            Keluar Koordinator
          </button>
        </div>
      </div>

      {registrationMenuOpen && (
        <section id="coordinator-registration" className="rounded-2xl border border-red-100 bg-white p-5 shadow-2xs">
          <div className="mb-4 flex flex-wrap items-start justify-between gap-3">
            <div>
              <h3 className="font-extrabold text-slate-900">Daftarkan koordinator dan posko</h3>
              <p className="mt-1 text-xs text-slate-500">Formulir ini tersedia dari dashboard koordinator. Pendaftaran baru memerlukan kode undangan jika diwajibkan.</p>
            </div>
            <button type="button" onClick={() => setRegistrationMenuOpen(false)} className="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-bold text-slate-700">
              Tutup
            </button>
          </div>
          <form onSubmit={handleRegisterSubmit} className="grid gap-3 sm:grid-cols-2" autoComplete="on">
            <input required name="name" autoComplete="name" placeholder="Nama koordinator" value={registerForm.name} onChange={(event) => setRegisterForm({ ...registerForm, name: event.target.value })} className="rounded-xl border bg-slate-50 px-3 py-2 text-sm"/>
            <input required type="email" name="email" autoComplete="email" placeholder="Email" value={registerForm.email} onChange={(event) => setRegisterForm({ ...registerForm, email: event.target.value })} className="rounded-xl border bg-slate-50 px-3 py-2 text-sm"/>
            <input required type="tel" name="phone" autoComplete="tel" placeholder="Telepon koordinator" value={registerForm.phone} onChange={(event) => setRegisterForm({ ...registerForm, phone: event.target.value })} className="rounded-xl border bg-slate-50 px-3 py-2 text-sm"/>
            <input required minLength={8} type="password" name="password" autoComplete="new-password" placeholder="Kata sandi (min. 8 karakter)" value={registerForm.password} onChange={(event) => setRegisterForm({ ...registerForm, password: event.target.value })} className="rounded-xl border bg-slate-50 px-3 py-2 text-sm"/>
            <select required name="area" autoComplete="off" value={registerForm.area} onChange={(event) => setRegisterForm({ ...registerForm, area: event.target.value })} className="rounded-xl border bg-slate-50 px-3 py-2 text-sm">
              {wilayahList.map((area) => <option key={area.id} value={area.id}>{area.nama}</option>)}
            </select>
            <input name="invite-code" autoComplete="off" placeholder="Kode undangan (jika diminta)" value={registerForm.inviteCode} onChange={(event) => setRegisterForm({ ...registerForm, inviteCode: event.target.value })} className="rounded-xl border bg-slate-50 px-3 py-2 text-sm"/>
            <input required name="organization" autoComplete="organization" placeholder="Nama posko" value={registerForm.poskoName} onChange={(event) => setRegisterForm({ ...registerForm, poskoName: event.target.value })} className="rounded-xl border bg-slate-50 px-3 py-2 text-sm"/>
            <input required name="street-address" autoComplete="street-address" placeholder="Alamat posko" value={registerForm.poskoAddress} onChange={(event) => setRegisterForm({ ...registerForm, poskoAddress: event.target.value })} className="rounded-xl border bg-slate-50 px-3 py-2 text-sm"/>
            <input type="tel" name="posko-phone" autoComplete="off" placeholder="Telepon posko (opsional)" value={registerForm.poskoPhone} onChange={(event) => setRegisterForm({ ...registerForm, poskoPhone: event.target.value })} className="rounded-xl border bg-slate-50 px-3 py-2 text-sm"/>
            <div className="grid grid-cols-2 gap-2">
              <input required type="number" name="latitude" autoComplete="off" step="any" placeholder="Lintang posko" value={registerForm.lat} onChange={(event) => setRegisterForm({ ...registerForm, lat: event.target.value })} className="min-w-0 rounded-xl border bg-slate-50 px-3 py-2 text-sm"/>
              <input required type="number" name="longitude" autoComplete="off" step="any" placeholder="Bujur posko" value={registerForm.lng} onChange={(event) => setRegisterForm({ ...registerForm, lng: event.target.value })} className="min-w-0 rounded-xl border bg-slate-50 px-3 py-2 text-sm"/>
            </div>
            {registrationFeedback && (
              <p role={registrationFeedback.type === "error" ? "alert" : "status"} className={`rounded-xl p-3 text-xs sm:col-span-2 ${registrationFeedback.type === "error" ? "border border-red-200 bg-red-50 text-red-800" : "border border-emerald-200 bg-emerald-50 text-emerald-800"}`}>
                {registrationFeedback.text}
              </p>
            )}
            <button className="rounded-xl bg-red-600 px-4 py-2.5 text-xs font-bold text-white sm:col-span-2">Daftarkan koordinator dan posko</button>
          </form>
        </section>
      )}

      <div className="grid gap-4 lg:grid-cols-12">
        <section className="rounded-2xl border border-slate-200 bg-white p-4 lg:col-span-8">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 className="font-extrabold text-slate-900">Peta Operasi Koordinator</h3>
              <p className="text-xs text-slate-500">Titik aman/sasaran adalah satu lokasi. Jalur adalah garis yang dibuat dari minimal dua titik peta.</p>
            </div>
            <div className="flex gap-2">
              <button
                type="button"
                onClick={() => setTargetCoords(selectedCoords)}
                disabled={!selectedCoords}
                className="rounded-lg bg-blue-600 px-3 py-1.5 text-xs font-bold text-white disabled:cursor-not-allowed disabled:opacity-50"
              >
                Tandai Sasaran
              </button>
              <button
                type="button"
                onClick={() => {
                  if (selectedCoords) {
                    setRouteCoords((prev) => [...prev, [selectedCoords.lat, selectedCoords.lng]]);
                  }
                }}
                disabled={!selectedCoords}
                className="rounded-lg border border-blue-300 bg-blue-50 px-3 py-1.5 text-xs font-bold text-blue-800 disabled:cursor-not-allowed disabled:opacity-50"
              >
                Tambah Titik Jalur
              </button>
              <button
                type="button"
                onClick={() => {
                  setRouteCoords([]);
                  setTargetCoords(null);
                  setSafeZoneSavedMsg("");
                }}
                className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-bold text-slate-700"
              >
                Reset
              </button>
            </div>
          </div>

          <p className="mb-3 text-[11px] text-slate-500" aria-live="polite">
            {targetCoords
              ? `Titik sasaran aktif: ${targetCoords.lat.toFixed(5)}, ${targetCoords.lng.toFixed(5)}`
              : selectedCoords
              ? `Titik peta dipilih (${selectedCoords.lat.toFixed(5)}, ${selectedCoords.lng.toFixed(5)}) — klik "Tandai Sasaran".`
              : "Klik peta lalu klik “Tandai Sasaran”."}
          </p>

          <div className="mb-3 grid gap-3 rounded-xl border border-slate-200 bg-slate-50 p-3 sm:grid-cols-2">
            <div className="space-y-2">
              <h4 className="text-xs font-bold text-slate-700">Titik / wilayah aman atau sasaran</h4>
              <p className="text-xs text-slate-500">Pilih satu titik di peta, lalu klik “Tandai Sasaran”. Isi nama lokasi, pilih status, dan simpan.</p>
              <input
                value={safeZoneDraft.name}
                onChange={(event) => setSafeZoneDraft({ ...safeZoneDraft, name: event.target.value })}
                placeholder="Contoh: Balai Desa Aman / Lokasi distribusi"
                className="w-full rounded-lg border bg-white p-2 text-sm"
              />
              <select
                value={safeZoneDraft.status}
                onChange={(event) => setSafeZoneDraft({ ...safeZoneDraft, status: event.target.value })}
                className="w-full rounded-lg border bg-white p-2 text-sm"
              >
                <option value="Aman Ditempati">Aman Ditempati</option>
                <option value="Aman Diakses">Aman Diakses</option>
                <option value="Titik Sasaran">Titik Sasaran</option>
              </select>
              <input
                value={safeZoneDraft.notes}
                onChange={(event) => setSafeZoneDraft({ ...safeZoneDraft, notes: event.target.value })}
                placeholder="Catatan verifikasi koordinator (opsional)"
                className="w-full rounded-lg border bg-white p-2 text-sm"
              />
              <button
                type="button"
                disabled={!targetCoords || !safeZoneDraft.name.trim()}
                onClick={async () => {
                  setSafeZoneSavedMsg("");
                  const notesCombined = [safeZoneDraft.status, safeZoneDraft.notes.trim()]
                    .filter(Boolean)
                    .join(" · ");
                  const payload = {
                    name: safeZoneDraft.name.trim(),
                    status: safeZoneDraft.status,
                    notes: notesCombined,
                    lat: targetCoords.lat,
                    lng: targetCoords.lng,
                  };
                  const saved = await (onSaveSafeZone ?? onSaveTarget)?.(payload);
                  if (saved) {
                    setSafeZoneDraft({ name: "", status: "Aman Ditempati", notes: "" });
                    setSafeZoneSavedMsg("Titik/wilayah terverifikasi tersimpan.");
                  }
                }}
                className="w-full rounded-lg border border-violet-300 bg-violet-50 px-3 py-2 text-xs font-bold text-violet-900 disabled:opacity-50"
              >
                Simpan titik / wilayah aman
              </button>
              {safeZoneSavedMsg && (
                <p role="status" className="text-xs font-semibold text-emerald-700">
                  {safeZoneSavedMsg}
                </p>
              )}
            </div>
            <div className="space-y-2 border-t border-slate-200 pt-3 sm:border-l sm:border-t-0 sm:pl-3 sm:pt-0">
              <div className="flex items-center justify-between gap-2">
                <h4 className="text-xs font-bold text-slate-700">Jalur akses (minimal 2 titik)</h4>
                <span className="text-xs text-slate-500" aria-live="polite">
                  {routeCoords.length} titik dipilih
                </span>
              </div>
              <p className="text-xs text-slate-500">Pilih titik di peta, lalu klik “Tambah Titik Jalur”. Ulangi untuk tiap belokan, lalu beri nama dan simpan.</p>
              <input
                value={routeDraft.name}
                onChange={(event) => setRouteDraft({ ...routeDraft, name: event.target.value })}
                placeholder="Contoh: Jalur utama ke posko"
                className="w-full rounded-lg border bg-white p-2 text-sm"
              />
              <div className="grid gap-2 sm:grid-cols-[auto_1fr]">
                <select
                  value={routeDraft.kind}
                  onChange={(event) => setRouteDraft({ ...routeDraft, kind: event.target.value })}
                  className="rounded-lg border bg-white p-2 text-sm"
                >
                  <option value="main">Jalur utama</option>
                  <option value="alternative">Jalur alternatif</option>
                </select>
                <button
                  type="button"
                  disabled={routeCoords.length < 2 || !routeDraft.name.trim()}
                  onClick={async () => {
                    const saved = await onSaveRoute?.({
                      name: routeDraft.name.trim(),
                      kind: routeDraft.kind,
                      description: "",
                      geometry: {
                        type: "LineString",
                        coordinates: routeCoords.map(([lat, lng]) => [lng, lat]),
                      },
                    });
                    if (saved) {
                      setRouteDraft({ name: "", kind: "main" });
                      setRouteCoords([]);
                    }
                  }}
                  className="rounded-lg bg-blue-700 px-3 py-2 text-xs font-bold text-white disabled:opacity-50"
                >
                  Simpan jalur akses
                </button>
              </div>
            </div>
          </div>
          <RouteRecommendation
            area={selectedArea}
            selectedCoords={selectedCoords}
            roads={jalanData}
            onRoute={setRecommendedRoute}
          />
          {mapSlot &&
            cloneElement(mapSlot, {
              routeCoords,
              recommendedRoute: recommendedRoute?.area === selectedArea ? recommendedRoute : null,
              targetCoords,
              allowPick: true,
              heightClass: "h-[430px] lg:h-[500px]",
            })}
          <div className="mt-3 text-xs text-slate-500">
            Jalur tersimpan: {accessRoutes.length} · Titik aman/sasaran tersimpan: {targetLocations.length}
          </div>
        </section>

        <section className="space-y-4 lg:col-span-4">
          <div className="rounded-2xl border border-slate-200 bg-white p-5">
            <h3 className="font-extrabold">Incident</h3>
            <form
              className="mt-3 space-y-2"
              onSubmit={async (event) => {
                event.preventDefault();
                if (await onCreateIncident?.(incidentDraft)) {
                  setIncidentDraft({ judul: "", jenis: "Erupsi", catatan: "" });
                }
              }}
            >
              <input required value={incidentDraft.judul} onChange={(event) => setIncidentDraft({ ...incidentDraft, judul: event.target.value })} placeholder="Nama incident" className="w-full rounded-lg border p-2 text-sm" />
              <select value={incidentDraft.jenis} onChange={(event) => setIncidentDraft({ ...incidentDraft, jenis: event.target.value })} className="w-full rounded-lg border p-2 text-sm">
                <option>Erupsi</option>
                <option>Banjir lahar</option>
                <option>Longsor</option>
                <option>Gempa/Tsunami</option>
              </select>
              <textarea value={incidentDraft.catatan} onChange={(event) => setIncidentDraft({ ...incidentDraft, catatan: event.target.value })} placeholder="Catatan incident" className="w-full rounded-lg border p-2 text-sm" />
              <button className="rounded-lg bg-red-600 px-3 py-2 text-xs font-bold text-white">Buat Incident Aktif</button>
            </form>

            <div className="mt-3 space-y-2">
              {incidents.map((incident) => (
                <div key={incident.id} className="rounded-lg border border-slate-200 p-3 text-xs">
                  <div className="flex items-center justify-between gap-2">
                    <strong>{incident.judul}</strong>
                    <span className={incident.status === "Aktif" ? "font-bold text-red-700" : "text-slate-500"}>{incident.status}</span>
                  </div>
                  <p className="mt-1 text-slate-600">{incident.jenis} · {incident.createdAt}</p>
                  {incident.status === "Aktif" && (
                    <button type="button" onClick={() => onCloseIncident?.(incident.id)} className="mt-2 rounded-lg border border-slate-300 px-2 py-1 font-bold">Tutup Incident & Lepas Relawan</button>
                  )}
                </div>
              ))}
              {incidents.length === 0 && <p className="text-xs text-slate-500">Belum ada incident untuk wilayah ini.</p>}
            </div>
          </div>

        </section>
      </div>

      <div className="grid gap-4 lg:grid-cols-12">
        <div className="rounded-2xl border border-slate-200/90 bg-white/95 p-5 shadow-2xs lg:col-span-6">
          <h3 className="text-sm font-extrabold text-slate-900">Tugas yang sudah diterbitkan</h3>
          <div className="mt-3 space-y-2">
            {tasks.map((task) => (
              <div key={task.id} className="rounded-xl border border-slate-200 p-3 text-xs">
                <strong>{task.judul}</strong>
                <p className="mt-1 text-slate-600">
                  Status: {task.status} · Relawan ditugaskan: {task.assigned_count || 0}/{task.needed_count}
                </p>
              </div>
            ))}
            {tasks.length === 0 && <p className="text-xs text-slate-500">Belum ada tugas di posko ini.</p>}
          </div>
        </div>

        <div className="rounded-2xl border border-slate-200/90 bg-white/95 p-5 shadow-2xs lg:col-span-6">
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-extrabold text-slate-900">
              Laporan Jalan Rusak Menunggu Verifikasi
            </h3>
            <span className="text-xs font-semibold text-slate-500">
              {laporanMasuk.length} laporan
            </span>
          </div>

          {laporanMasuk.length === 0 ? (
            <p className="mt-3 text-xs text-slate-500">
              Belum ada laporan baru dari relawan.
            </p>
          ) : (
            <div className="mt-3 space-y-2.5">
              {laporanMasuk.map((lap) => (
                <div
                  key={lap.id}
                  className="rounded-xl border border-slate-200 bg-slate-50/80 p-3 text-xs"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-bold text-slate-900">{lap.lokasi}</span>
                    <span className="rounded bg-slate-200 px-2 py-0.5 text-[11px] font-semibold text-slate-800">
                      {lap.tingkat}
                    </span>
                  </div>
                  <p className="mt-1 text-slate-700">{lap.catatan}</p>
                  <p className="mt-1 text-[11px] text-slate-500">
                    Pelapor: {lap.pelapor}
                    {lap.namaFile ? ` · File: ${lap.namaFile}` : ""}
                  </p>
                  {Number.isFinite(lap.lat) && Number.isFinite(lap.lng) && (
                    <p className="mt-1 text-[11px] text-slate-500">
                      Titik jalan rusak: {lap.lat.toFixed(5)}, {lap.lng.toFixed(5)}
                    </p>
                  )}
                  {Number.isFinite(lap.reporterLat) && Number.isFinite(lap.reporterLng) ? (
                    <p className="mt-1 text-[11px] font-semibold text-sky-800">
                      Posisi GPS relawan: {lap.reporterLat.toFixed(5)}, {lap.reporterLng.toFixed(5)}
                      {Number.isFinite(lap.reporterAccuracyM) ? ` · akurasi ±${Math.round(lap.reporterAccuracyM)} m` : ""}
                    </p>
                  ) : (
                    <p className="mt-1 text-[11px] text-slate-500">Posisi GPS relawan tidak tersedia.</p>
                  )}
                  {lap.photoAvailable && (
                    <button type="button" onClick={() => handleViewReportPhoto(lap.id)} className="mt-2 rounded-lg border px-2.5 py-1.5 font-bold">
                      Lihat foto laporan
                    </button>
                  )}
                  {photoError && <p role="alert" className="mt-2 text-red-700">{photoError}</p>}
                  {photoPreview?.id === lap.id && (
                    <div className="mt-2">
                      <img src={photoPreview.url} alt={`Foto laporan ${lap.lokasi}`} className="max-h-64 rounded-lg border object-contain"/>
                      <button type="button" onClick={() => setPhotoPreview(null)} className="mt-1 rounded-lg border px-2 py-1">Tutup foto</button>
                    </div>
                  )}
                  <div className="mt-3 flex gap-2">
                    <button type="button" onClick={() => onReviewReport?.(lap.id, true)} className="rounded-lg bg-emerald-600 px-3 py-1.5 font-bold text-white">Verifikasi & publikasikan</button>
                    <button type="button" onClick={() => onReviewReport?.(lap.id, false)} className="rounded-lg border border-slate-300 px-3 py-1.5 font-bold text-slate-700">Tolak</button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      <div className="grid gap-4 lg:grid-cols-2">
        <section className="rounded-2xl border border-slate-200 bg-white p-5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div><h3 className="font-extrabold">Pendaftaran relawan</h3><p className="text-xs text-slate-500">Token dan tautan pendaftaran untuk posko aktif.</p></div>
            <button type="button" onClick={handleCreateRegistrationLink} className="rounded-xl bg-red-600 px-3 py-2 text-xs font-bold text-white">Buat & salin tautan baru</button>
          </div>
          {generatedRegistrationLink && <p className="mt-3 break-all rounded-lg bg-slate-50 p-3 text-xs text-slate-700">Tautan siap dibagikan: <a className="underline" href={generatedRegistrationLink}>{generatedRegistrationLink}</a></p>}
          {registrationLinkError && <p role="alert" className="mt-2 text-xs text-red-700">{registrationLinkError}</p>}
          {relawanDaftar.length === 0 ? <p className="mt-3 text-sm text-slate-500">Belum ada pendaftar relawan.</p> : <div className="mt-3 space-y-2">{relawanDaftar.map((v) => <div key={v.id} className="rounded-xl border border-slate-200 p-3 text-sm"><div className="flex justify-between gap-2"><strong>{v.nama}</strong><span className="text-xs">{v.status}{v.assigned_role ? ` · ${v.assigned_role}` : ""}</span></div><p className="text-xs text-slate-600">{v.keahlian} · {v.kontak}</p>{v.status === "Menunggu" && <div className="mt-2 flex flex-wrap gap-2"><select aria-label={`Peran untuk ${v.nama}`} value={peranRelawan[v.id] || v.keahlian} onChange={(e) => setPeranRelawan({ ...peranRelawan, [v.id]: e.target.value })} className="rounded-lg border px-2 py-1 text-xs"><option>Logistik & Distribusi</option><option>Asesmen Lapangan & Jalur</option><option>Medis & Pertolongan Pertama</option><option>Dapur Umum & Posko</option></select><button type="button" onClick={() => onReviewVolunteer?.(v.id, true, peranRelawan[v.id] || v.keahlian)} className="rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-bold text-white">Setujui & tetapkan peran</button><button type="button" onClick={() => onReviewVolunteer?.(v.id, false)} className="rounded-lg border px-3 py-1.5 text-xs font-bold">Tolak</button></div>}</div>)}</div>}
        </section>

        <section className="rounded-2xl border border-slate-200 bg-white p-5">
          <h3 className="font-extrabold">Status Jalan Terverifikasi</h3>
          <div className="mt-3 space-y-2">
            {jalanData.map((jalan) => (
              <div key={jalan.id} className="rounded-xl border border-slate-200 p-3 text-sm">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <p className="font-bold text-slate-900">{jalan.lokasi}</p>
                  {jalan.tingkat && (
                    <span className="rounded bg-slate-100 px-2 py-0.5 text-xs font-semibold text-slate-700">
                      {jalan.tingkat}
                    </span>
                  )}
                </div>
                {jalan.catatan && (
                  <p className="mt-1 text-xs text-slate-600">{jalan.catatan}</p>
                )}
                <p className="mt-1 text-xs text-slate-500">{jalan.updatedAt || "Belum ada pembaruan"}</p>
                <select
                  value={jalan.statusPerbaikan}
                  onChange={(event) => onUpdateJalanStatus?.(jalan.id, event.target.value)}
                  className="mt-2 w-full rounded-lg border border-slate-300 px-2 py-1.5 text-xs font-semibold"
                >
                  <option>Rusak</option>
                  <option>Sedang Diperbaiki</option>
                  <option>Dapat Dilalui</option>
                </select>
              </div>
            ))}
            {jalanData.length === 0 && (
              <p className="text-xs text-slate-500">Belum ada jalan terverifikasi di wilayah ini.</p>
            )}
          </div>
        </section>

        <section className="rounded-2xl border border-slate-200 bg-white p-5">
          <h3 className="font-extrabold">Kelola posko</h3>
          {poskoList.map((p) => {
            const draft = poskoDraft[p.id] || {
              nama: p.nama,
              lokasi: p.lokasi,
              kontak: p.kontak,
              stok: p.stok || "",
              status: p.status,
              lat: String(p.lat),
              lng: String(p.lng),
            };
            return (
              <form
                key={p.id}
                className="mt-3 space-y-2 rounded-xl border border-slate-200 p-3"
                onSubmit={async (event) => {
                  event.preventDefault();
                  setPoskoFeedback((current) => ({ ...current, [p.id]: null }));
                  try {
                    const payload = {
                      ...p,
                      ...draft,
                      lat: Number(draft.lat),
                      lng: Number(draft.lng),
                    };
                    const updated = await onUpdatePosko?.(payload);
                    if (updated) {
                      setPoskoDraft((current) => {
                        const next = { ...current };
                        delete next[p.id];
                        return next;
                      });
                      setPoskoFeedback((current) => ({
                        ...current,
                        [p.id]: { type: "ok", text: "Data posko tersimpan." },
                      }));
                    } else {
                      setPoskoFeedback((current) => ({
                        ...current,
                        [p.id]: { type: "err", text: "Perubahan posko belum tersimpan." },
                      }));
                    }
                  } catch (error) {
                    setPoskoFeedback((current) => ({
                      ...current,
                      [p.id]: { type: "err", text: error?.message || "Gagal menyimpan posko." },
                    }));
                  }
                }}
              >
                <strong className="text-sm">{p.nama}</strong>
                <input aria-label={`Nama ${p.nama}`} value={draft.nama} onChange={(event) => setPoskoDraft({ ...poskoDraft, [p.id]: { ...draft, nama: event.target.value } })} className="w-full rounded-lg border px-2 py-1.5 text-sm"/>
                <input aria-label={`Alamat ${p.nama}`} value={draft.lokasi} onChange={(event) => setPoskoDraft({ ...poskoDraft, [p.id]: { ...draft, lokasi: event.target.value } })} className="w-full rounded-lg border px-2 py-1.5 text-sm"/>
                <input aria-label={`Kontak ${p.nama}`} value={draft.kontak} onChange={(event) => setPoskoDraft({ ...poskoDraft, [p.id]: { ...draft, kontak: event.target.value } })} className="w-full rounded-lg border px-2 py-1.5 text-sm"/>
                <input
                  aria-label={`Stok ${p.nama}`}
                  placeholder="Catatan stok bantuan"
                  value={draft.stok}
                  onChange={(event) => setPoskoDraft({ ...poskoDraft, [p.id]: { ...draft, stok: event.target.value } })}
                  className="w-full rounded-lg border px-2 py-1.5 text-sm"
                />
                <div className="grid grid-cols-2 gap-2">
                  <input aria-label={`Lintang ${p.nama}`} type="number" step="any" value={draft.lat} onChange={(event) => setPoskoDraft({ ...poskoDraft, [p.id]: { ...draft, lat: event.target.value } })} className="min-w-0 rounded-lg border px-2 py-1.5 text-sm"/>
                  <input aria-label={`Bujur ${p.nama}`} type="number" step="any" value={draft.lng} onChange={(event) => setPoskoDraft({ ...poskoDraft, [p.id]: { ...draft, lng: event.target.value } })} className="min-w-0 rounded-lg border px-2 py-1.5 text-sm"/>
                </div>
                <div className="flex items-center justify-between gap-2">
                  <select
                    aria-label={`Status ${p.nama}`}
                    value={draft.status}
                    onChange={(event) => setPoskoDraft({ ...poskoDraft, [p.id]: { ...draft, status: event.target.value } })}
                    className="rounded-lg border px-2 py-1.5 text-sm"
                  >
                    <option>Buka</option><option>Tutup</option>
                  </select>
                  <button className="rounded-lg bg-slate-900 px-3 py-2 text-xs font-bold text-white">Simpan posko</button>
                </div>
                {poskoFeedback[p.id] && (
                  <p
                    role={poskoFeedback[p.id].type === "err" ? "alert" : "status"}
                    className={`text-xs font-semibold ${
                      poskoFeedback[p.id].type === "err" ? "text-red-700" : "text-emerald-700"
                    }`}
                  >
                    {poskoFeedback[p.id].text}
                  </p>
                )}
              </form>
            );
          })}
          {poskoList.length === 0 && <p className="mt-3 text-xs text-slate-500">Data posko belum dimuat.</p>}
        </section>

        <section className="rounded-2xl border border-slate-200 bg-white p-5">
          <h3 className="font-extrabold">Tugas dan rute distribusi</h3>
          <form className="mt-3 space-y-2" onSubmit={async (e) => {
            e.preventDefault();
            const created = await onAddTugas?.({
              ...tugasBaru,
              volunteerIds: tugasBaru.volunteerIds.map(Number),
              routeGeometry: routeCoords.length > 1
                ? { type: "LineString", coordinates: routeCoords.map(([lat, lng]) => [lng, lat]) }
                : null,
            });
            if (created) setTugasBaru({ judul: "", rutePilihan: "", lat: "", lng: "", neededCount: "1", volunteerIds: [], incidentId: "" });
          }}>
            <input required placeholder="Nama tugas bantuan" value={tugasBaru.judul} onChange={(e) => setTugasBaru({ ...tugasBaru, judul: e.target.value })} className="w-full rounded-lg border p-2 text-sm"/>
            <textarea required placeholder="Rute aman / catatan pengantaran" value={tugasBaru.rutePilihan} onChange={(e) => setTugasBaru({ ...tugasBaru, rutePilihan: e.target.value })} className="w-full rounded-lg border p-2 text-sm"/>
            <label className="block text-xs font-semibold text-slate-700">
              Tugaskan kepada relawan terverifikasi
              <select
                multiple
                required
                value={tugasBaru.volunteerIds}
                onChange={(event) => setTugasBaru({
                  ...tugasBaru,
                  volunteerIds: Array.from(event.target.selectedOptions, (option) => option.value),
                })}
                className="mt-1 min-h-24 w-full rounded-lg border p-2 text-sm"
              >
                {relawanDaftar.filter((volunteer) => volunteer.status === "Disetujui").map((volunteer) => (
                  <option key={volunteer.id} value={String(volunteer.id)}>{volunteer.nama} · {volunteer.assigned_role || volunteer.keahlian}</option>
                ))}
              </select>
            </label>
            <div className="grid grid-cols-2 gap-2">
              <input required type="number" min={tugasBaru.volunteerIds.length || 1} value={tugasBaru.neededCount} onChange={(e) => setTugasBaru({ ...tugasBaru, neededCount: e.target.value })} placeholder="Relawan dibutuhkan" className="rounded-lg border p-2 text-sm"/>
              <select value={tugasBaru.incidentId} onChange={(e) => setTugasBaru({ ...tugasBaru, incidentId: e.target.value })} className="rounded-lg border p-2 text-sm">
                <option value="">Tanpa incident</option>
                {incidents.filter((incident) => incident.status === "Aktif").map((incident) => <option key={incident.id} value={incident.id}>{incident.judul}</option>)}
              </select>
            </div>
            <div className="grid grid-cols-2 gap-2">
              <input type="number" step="any" placeholder="Lintang tujuan" value={tugasBaru.lat} onChange={(e) => setTugasBaru({ ...tugasBaru, lat: e.target.value })} className="rounded-lg border p-2 text-sm"/>
              <input type="number" step="any" placeholder="Bujur tujuan" value={tugasBaru.lng} onChange={(e) => setTugasBaru({ ...tugasBaru, lng: e.target.value })} className="rounded-lg border p-2 text-sm"/>
            </div>
            <p className="text-xs text-slate-500" aria-live="polite">
              {selectedCoords
                ? `Titik peta dipilih: ${selectedCoords.lat.toFixed(5)}, ${selectedCoords.lng.toFixed(5)}`
                : "Klik peta di atas untuk memilih titik tujuan."}
            </p>
            <button
              type="button"
              onClick={() => selectedCoords && setTugasBaru((prev) => ({
                ...prev,
                lat: String(selectedCoords.lat),
                lng: String(selectedCoords.lng),
              }))}
              disabled={!selectedCoords}
              className="rounded-lg border border-blue-300 bg-blue-50 px-3 py-1.5 text-xs font-bold text-blue-800 disabled:cursor-not-allowed disabled:opacity-50"
            >
              Gunakan Titik Peta Terpilih
            </button>
            {titikRusakTerdekat?.jarakKm !== undefined && tugasBaru.lat && tugasBaru.lng && (
              <div className={`rounded-lg border p-3 text-xs ${titikRusakTerdekat.jarakKm <= 2 ? "border-red-300 bg-red-50 text-red-900" : "border-amber-200 bg-amber-50 text-amber-900"}`}>
                {titikRusakTerdekat.jarakKm <= 2
                  ? `Peringatan: tujuan berada ${titikRusakTerdekat.jarakKm.toFixed(1)} km dari jalan rusak "${titikRusakTerdekat.lokasi}".`
                  : `Titik terdekat dari tujuan adalah jalan "${titikRusakTerdekat.lokasi}" pada jarak ${titikRusakTerdekat.jarakKm.toFixed(1)} km.`}
              </div>
            )}
            <button className="rounded-lg bg-red-600 px-3 py-2 text-xs font-bold text-white">Terbitkan tugas ke relawan</button>
          </form>
        </section>

        <section className="rounded-2xl border border-slate-200 bg-white p-5">
          <h3 className="font-extrabold">Informasi bahaya MAGMA</h3>
          <p className="mt-1 text-xs text-slate-500">
            {wilayahList.find((area) => area.id === selectedArea)?.nama} · Data sumber MAGMA Indonesia, PVMBG.
          </p>
          <div className="mt-3 rounded-xl bg-slate-50 p-3 text-sm">
            <strong>{magma?.status || "Data belum tersedia"}</strong>
            <p className="mt-1 text-xs text-slate-600">{magma?.rekomendasi || "Rekomendasi belum tersedia dari sumber."}</p>
          </div>
          <p className="mt-2 text-xs text-slate-500">
            Pembaruan manual bahaya belum tersedia melalui backend; informasi ini bersumber dari MAGMA.
          </p>
        </section>
      </div>
    </div>
  );
} 