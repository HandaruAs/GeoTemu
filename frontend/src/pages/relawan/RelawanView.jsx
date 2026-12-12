import { useCallback, useEffect, useRef, useState } from "react";
import { apiRequest, setAuthToken } from "../../data/apiClient";

const ALLOWED_IMAGE_TYPES = ["image/jpeg", "image/png", "image/webp"];
const MAX_SIZE_BYTES = 2 * 1024 * 1024; // 2 MB

function locationErrorMessage(error) {
  if (error.code === 1) return "Izin lokasi ditolak. Aktifkan izin lokasi atau pilih titik secara manual.";
  if (error.code === 2) return "GPS tidak tersedia. Isi koordinat manual atau pilih titik pada peta.";
  if (error.code === 3) return "GPS terlalu lama merespons. Coba lagi atau pilih titik secara manual.";
  return "Lokasi GPS tidak dapat dibaca. Pilih titik secara manual.";
}

export default function RelawanView({
  account,
  onLoginSuccess,
  onLogout,
  tugasList,
  accessRoutes = [],
  onUpdateTugasStatus,
  selectedCoords,
  onSelectCoords,
  onSubmitLaporan,
  mapSlot,
}) {
  const [authTab, setAuthTab] = useState(
    new URLSearchParams(window.location.search).get("daftar") === "relawan" ? "daftar" : "login"
  ); // "login" | "daftar"
  const [loginForm, setLoginForm] = useState({
    email: "",
    password: "",
    error: "",
  });

  const [daftarForm, setDaftarForm] = useState({
    nama: "",
    email: "",
    kontak: "",
    keahlian: "Logistik & Distribusi",
    password: "",
    joinToken: new URLSearchParams(window.location.search).get("token") || "",
  });
  const [daftarPesan, setDaftarPesan] = useState("");
  const [daftarError, setDaftarError] = useState(false);

  const [catatanTugasMap, setCatatanTugasMap] = useState({});
  const [notifikasiTerkirim, setNotifikasiTerkirim] = useState("");

  const [laporan, setLaporan] = useState({
    lokasi: "",
    tingkat: "Sedang",
    catatan: "",
    file: null,
    accessRouteId: "",
    errorFile: "",
    sukses: "",
  });
  const [reporterGps, setReporterGps] = useState(null);
  const [gpsStatus, setGpsStatus] = useState("idle");
  const [gpsMessage, setGpsMessage] = useState("");
  const selectedCoordsRef = useRef(selectedCoords);
  const accountId = account?.id;

  useEffect(() => {
    selectedCoordsRef.current = selectedCoords;
  }, [selectedCoords]);

  const requestReporterGps = useCallback(() => {
    if (!navigator.geolocation) {
      setReporterGps(null);
      setGpsStatus("error");
      setGpsMessage("Perangkat atau browser ini tidak mendukung GPS. Isi koordinat manual atau pilih titik pada peta.");
      return;
    }

    setReporterGps(null);
    setGpsStatus("loading");
    setGpsMessage("");
    try {
      navigator.geolocation.getCurrentPosition(
        ({ coords }) => {
          const location = {
            lat: coords.latitude,
            lng: coords.longitude,
            accuracy: coords.accuracy,
          };
          if (!Number.isFinite(location.lat) || !Number.isFinite(location.lng)) {
            setGpsStatus("error");
            setGpsMessage("Koordinat GPS tidak valid. Pilih titik secara manual.");
            return;
          }
          setReporterGps(location);
          setGpsStatus("success");
          if (!selectedCoordsRef.current) {
            onSelectCoords?.({ lat: location.lat, lng: location.lng });
          }
        },
        (error) => {
          setGpsStatus("error");
          setGpsMessage(locationErrorMessage(error));
        },
        { enableHighAccuracy: true, timeout: 15000, maximumAge: 0 },
      );
    } catch {
      setGpsStatus("error");
      setGpsMessage("GPS tidak dapat diakses. Pilih titik secara manual.");
    }
  }, [onSelectCoords]);

  useEffect(() => {
    if (accountId) requestReporterGps();
  }, [accountId, requestReporterGps]);

  async function handleLoginSubmit(e) {
    e.preventDefault();
    try {
      const session = await apiRequest("/api/auth/login", {
        method: "POST",
        body: { email: loginForm.email, password: loginForm.password },
      });
      if (session.user.role !== "volunteer") {
        setLoginForm((prev) => ({ ...prev, error: "Akun ini bukan akun relawan." }));
        return;
      }
      setAuthToken(session.token);
      setLoginForm((prev) => ({ ...prev, error: "" }));
      onLoginSuccess(session);
    } catch (error) {
      setLoginForm((prev) => ({ ...prev, error: error.message }));
    }
  }

  async function handleDaftarSubmit(e) {
    e.preventDefault();
    setDaftarPesan("");
    setDaftarError(false);
    try {
      const result = await apiRequest("/api/auth/register/volunteer", {
        method: "POST",
        body: {
          join_token: daftarForm.joinToken.trim(),
          name: daftarForm.nama,
          email: daftarForm.email,
          phone: daftarForm.kontak,
          password: daftarForm.password,
          skill: daftarForm.keahlian,
        },
      });
      setDaftarPesan(result.message);
    } catch (error) {
      setDaftarError(true);
      setDaftarPesan(error.message);
    }
  }

  async function handleStatusChange(tugasId, tugasJudul, newStatus) {
    const note = catatanTugasMap[tugasId] || "";
    const updated = await onUpdateTugasStatus?.(tugasId, newStatus, note);
    if (updated) setNotifikasiTerkirim(`Status tugas "${tugasJudul}" diperbarui menjadi "${newStatus}".`);
  }

  function handleFileChange(e) {
    const file = e.target.files?.[0];
    if (!file) {
      setLaporan((prev) => ({ ...prev, file: null, errorFile: "" }));
      return;
    }

    const isAllowedType = ALLOWED_IMAGE_TYPES.includes(file.type);

    if (!isAllowedType) {
      setLaporan((prev) => ({
        ...prev,
        file: null,
        errorFile: "Format foto didukung: JPG, PNG, atau WEBP.",
      }));
      return;
    }

    if (file.size > MAX_SIZE_BYTES) {
      setLaporan((prev) => ({
        ...prev,
        file: null,
        errorFile: "Ukuran file maksimal 2 MB.",
      }));
      return;
    }

    setLaporan((prev) => ({ ...prev, file, errorFile: "" }));
  }

  async function handleKirimLaporan(e) {
    e.preventDefault();
    if (laporan.errorFile) return;
    if (!Number.isFinite(selectedCoords?.lat) || !Number.isFinite(selectedCoords?.lng)) {
      setLaporan((prev) => ({ ...prev, sukses: "", errorFile: "Pilih titik lokasi pada peta sebelum mengirim laporan." }));
      return;
    }
    const formData = new FormData();
    formData.set("location_name", laporan.lokasi);
    formData.set("lat", String(selectedCoords.lat));
    formData.set("lng", String(selectedCoords.lng));
    formData.set("severity", { Ringan: "light", Sedang: "moderate", Terputus: "severed" }[laporan.tingkat]);
    formData.set("description", laporan.catatan);
    if (reporterGps) {
      formData.set("reporter_lat", String(reporterGps.lat));
      formData.set("reporter_lng", String(reporterGps.lng));
      if (Number.isFinite(reporterGps.accuracy)) {
        formData.set("reporter_accuracy_m", String(reporterGps.accuracy));
      }
    }
    if (laporan.accessRouteId) formData.set("access_route_id", laporan.accessRouteId);
    if (laporan.file) formData.set("photo", laporan.file);
    try {
      await onSubmitLaporan?.(formData);
      setLaporan({
        lokasi: "",
        tingkat: "Sedang",
        catatan: "",
        file: null,
        accessRouteId: "",
        errorFile: "",
        sukses: "Laporan terkirim dan menunggu verifikasi koordinator.",
      });
    } catch (error) {
      setLaporan((prev) => ({ ...prev, sukses: "", errorFile: error.message }));
    }
  }

  function updateReportCoordinate(axis, rawValue) {
    const value = rawValue === "" ? null : Number(rawValue);
    onSelectCoords?.({
      lat: axis === "lat" ? value : selectedCoords?.lat ?? null,
      lng: axis === "lng" ? value : selectedCoords?.lng ?? null,
    });
  }

  // Belum login sebagai akun relawan
  if (!account) {
    return (
      <div className="overflow-hidden rounded-2xl border border-slate-200/90 bg-white/95 shadow-2xs">
        <div className="grid lg:grid-cols-12">
          <div className="flex flex-col justify-between border-b border-slate-200/80 bg-slate-50/90 p-7 lg:col-span-5 lg:border-r lg:border-b-0">
            <div>
              <span className="inline-block rounded-md bg-red-50 px-2.5 py-1 text-[11px] font-bold tracking-wider text-red-700 uppercase ring-1 ring-red-200">
                AKSES AKUN RELAWAN
              </span>
              <h2 className="mt-4 text-2xl font-extrabold tracking-tight text-slate-900">
                Masuk dengan Akun Relawan Anda
              </h2>
              <p className="mt-2.5 text-xs leading-relaxed text-slate-600">
                Setiap relawan masuk menggunakan akun masing-masing untuk melihat tugas yang diberikan koordinator, memperbarui progres penyelesaian tugas, serta mengirim laporan kondisi jalan.
              </p>
            </div>

            <div className="mt-6 space-y-2 border-t border-slate-200 pt-4 text-xs text-slate-600">
              <p>Gunakan email dan kata sandi saat pendaftaran. Akun baru aktif setelah disetujui koordinator.</p>
            </div>
          </div>

          <div className="p-7 lg:col-span-7">
            <div className="mx-auto max-w-md">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h3 className="text-xl font-extrabold text-slate-900">
                  {authTab === "login" ? "Login Relawan" : "Daftar Relawan Posko"}
                </h3>
              </div>

              {authTab === "login" ? (
                <form onSubmit={handleLoginSubmit} className="mt-5 space-y-3.5">
                  <div>
                    <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
                      EMAIL AKUN RELAWAN
                    </label>
                    <input
                      type="email"
                      required
                      value={loginForm.email}
                      onChange={(e) =>
                        setLoginForm({ ...loginForm, email: e.target.value })
                      }
                      className="mt-1.5 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-sm outline-none focus:border-red-500 focus:bg-white"
                    />
                  </div>

                  <div>
                    <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
                      KATA SANDI
                    </label>
                    <input
                      type="password"
                      required
                      value={loginForm.password}
                      onChange={(e) =>
                        setLoginForm({ ...loginForm, password: e.target.value })
                      }
                      className="mt-1.5 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-sm outline-none focus:border-red-500 focus:bg-white"
                    />
                  </div>

                  {loginForm.error && (
                    <p className="rounded-xl border border-red-200 bg-red-50 p-3 text-xs text-red-800">
                      {loginForm.error}
                    </p>
                  )}

                  <button
                    type="submit"
                    className="w-full cursor-pointer rounded-xl bg-red-600 py-2.5 text-sm font-bold text-white shadow-2xs transition hover:bg-red-700"
                  >
                    Masuk ke Ruang Tugas Relawan
                  </button>

                  <p className="text-center text-xs text-slate-500">
                    Belum punya akun posko?{" "}
                    <button
                      type="button"
                      onClick={() => setAuthTab("daftar")}
                      className="cursor-pointer font-bold text-red-600 hover:underline"
                    >
                      Daftar melalui tautan / QR posko
                    </button>
                  </p>
                </form>
              ) : (
                <form onSubmit={handleDaftarSubmit} className="mt-5 space-y-3">
                  <div>
                    <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
                      NAMA LENGKAP
                    </label>
                    <input
                      type="text"
                      required
                      value={daftarForm.nama}
                      onChange={(e) =>
                        setDaftarForm({ ...daftarForm, nama: e.target.value })
                      }
                      placeholder="Masukkan nama lengkap"
                      className="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
                    />
                  </div>

                  <div className="grid gap-3 sm:grid-cols-2">
                    <div>
                      <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
                        EMAIL
                      </label>
                      <input
                        type="email"
                        required
                        value={daftarForm.email}
                        onChange={(e) => setDaftarForm({ ...daftarForm, email: e.target.value })}
                        placeholder="nama@email.com"
                        className="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
                      />
                    </div>
                    <div>
                      <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
                        NO. KONTAK / WHATSAPP
                      </label>
                      <input
                        type="text"
                        required
                        value={daftarForm.kontak}
                        onChange={(e) =>
                          setDaftarForm({ ...daftarForm, kontak: e.target.value })
                        }
                        placeholder="08xxxxxxxxxx"
                        className="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
                      />
                    </div>
                    <div>
                      <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
                        TOKEN PENDAFTARAN POSKO
                      </label>
                      <input
                        type="text"
                        value={daftarForm.joinToken}
                        onChange={(e) =>
                          setDaftarForm({ ...daftarForm, joinToken: e.target.value })
                        }
                        required
                        placeholder="Buka tautan pendaftaran koordinator"
                        className="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
                      />
                    </div>
                  </div>

                  <div>
                    <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
                      KATA SANDI (MIN. 8 KARAKTER)
                    </label>
                    <input
                      type="password"
                      required
                      minLength={8}
                      value={daftarForm.password}
                      onChange={(e) => setDaftarForm({ ...daftarForm, password: e.target.value })}
                      className="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
                    />
                  </div>

                  <div>
                    <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
                      PERAN / TANGGUNG JAWAB
                    </label>
                    <select
                      value={daftarForm.keahlian}
                      onChange={(e) =>
                        setDaftarForm({ ...daftarForm, keahlian: e.target.value })
                      }
                      className="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
                    >
                      <option>Logistik & Distribusi</option>
                      <option>Asesmen Lapangan & Jalur</option>
                      <option>Medis & Pertolongan Pertama</option>
                      <option>Dapur Umum & Posko</option>
                    </select>
                  </div>

                  <button
                    type="submit"
                    className="w-full cursor-pointer rounded-xl bg-red-600 py-2.5 text-sm font-bold text-white shadow-2xs transition hover:bg-red-700"
                  >
                    Kirim Pendaftaran
                  </button>

                  {daftarPesan && (
                    <p className={`rounded-xl border p-3 text-xs ${daftarError ? "border-red-200 bg-red-50 text-red-800" : "border-emerald-200 bg-emerald-50 text-emerald-900"}`}>
                      {daftarPesan}
                    </p>
                  )}
                  <p className="text-center text-xs text-slate-500">
                    Sudah terdaftar?{" "}
                    <button
                      type="button"
                      onClick={() => setAuthTab("login")}
                      className="cursor-pointer font-bold text-red-600 hover:underline"
                    >
                      Kembali ke Login Relawan
                    </button>
                  </p>
                </form>
              )}
            </div>
          </div>
        </div>
      </div>
    );
  }

  // Sudah login sebagai akun relawan
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200/90 bg-white/95 px-5 py-3.5 shadow-2xs">
        <div>
          <span className="text-xs font-bold text-emerald-700">
            ● Akun Aktif: {account.nama} ({account.peran})
          </span>
          <h2 className="text-base font-extrabold text-slate-900">
            Tugas Tanggung Jawab & Pelaporan Lapangan
          </h2>
        </div>

        <button
          type="button"
          onClick={onLogout}
          className="cursor-pointer rounded-xl border border-slate-200 px-3.5 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
        >
          Keluar Akun
        </button>
      </div>

      {notifikasiTerkirim && (
        <div className="rounded-xl border border-emerald-200 bg-emerald-50/90 px-4 py-2.5 text-xs font-semibold text-emerald-900">
          {notifikasiTerkirim}
        </div>
      )}

      {mapSlot}

      <div className="grid gap-4 xl:grid-cols-12">
        {/* Daftar Tugas & Update Status */}
        <div className="space-y-3 rounded-2xl border border-slate-200/90 bg-white/95 p-5 shadow-2xs xl:col-span-7">
          <div>
            <h3 className="text-sm font-extrabold text-slate-900">
              Tugas Tanggung Jawab dari Koordinator
            </h3>
            <p className="text-xs text-slate-500">
              Perbarui status tugas. Perubahan tersimpan di server dan dapat dilihat koordinator saat memuat dashboard.
            </p>
          </div>

          <div className="space-y-3">
            {tugasList.map((tgs) => (
              <div
                key={tgs.id}
                className="rounded-xl border border-slate-200/80 bg-slate-50/70 p-4"
              >
                <div className="flex flex-wrap items-start justify-between gap-2">
                  <div>
                    <p className="text-sm font-bold text-slate-900">{tgs.judul}</p>
                    <p className="mt-1 text-xs text-slate-600">
                      <strong>Rute / Catatan Koordinator:</strong> {tgs.rutePilihan}
                    </p>
                  </div>

                  <span
                    className={`rounded-md px-2.5 py-1 text-xs font-bold ${
                      tgs.statusApi === "done" || tgs.statusApi === "declined"
                        ? "bg-emerald-100 text-emerald-800"
                        : tgs.statusApi === "in_progress"
                        ? "bg-amber-100 text-amber-900"
                        : "bg-slate-200 text-slate-800"
                    }`}
                  >
                    {tgs.status}
                  </span>
                </div>

                <div className="mt-3 grid gap-2 sm:grid-cols-12">
                  <input
                    type="text"
                    placeholder="Catatan progres singkat (opsional)..."
                    value={catatanTugasMap[tgs.id] ?? tgs.catatanRelawan ?? ""}
                    onChange={(e) =>
                      setCatatanTugasMap((prev) => ({
                        ...prev,
                        [tgs.id]: e.target.value,
                      }))
                    }
                    className="rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs outline-none focus:border-red-500 sm:col-span-7"
                  />

                  <select
                    aria-label={`Ubah status tugas ${tgs.judul}`}
                    value={tgs.statusApi}
                    onChange={(e) =>
                      handleStatusChange(tgs.id, tgs.judul, e.target.value)
                    }
                    className="cursor-pointer rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-800 outline-none focus:border-red-500 sm:col-span-5"
                    disabled={["done", "declined"].includes(tgs.statusApi)}
                  >
                    <option value="invited" disabled={tgs.statusApi !== "invited"}>Status: Ditugaskan</option>
                    <option value="accepted" disabled={tgs.statusApi !== "invited"}>Status: Diterima</option>
                    <option value="in_progress" disabled={tgs.statusApi !== "accepted"}>Status: Sedang Berjalan</option>
                    <option value="done" disabled={tgs.statusApi !== "in_progress"}>Status: Selesai</option>
                    <option value="declined" disabled={!["invited", "accepted", "in_progress"].includes(tgs.statusApi)}>Tolak tugas</option>
                  </select>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Form Laporan Kondisi Jalan + Unggah File */}
        <form
          onSubmit={handleKirimLaporan}
          className="space-y-3 rounded-2xl border border-slate-200/90 bg-white/95 p-5 shadow-2xs xl:col-span-5"
        >
          <h3 className="text-sm font-extrabold text-slate-900">
            Form Laporan Kondisi Jalan & Unggah File
          </h3>

          <div className="space-y-2 rounded-xl border border-sky-200 bg-sky-50/70 px-3.5 py-3 text-xs text-sky-950">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <p className="font-bold">Posisi GPS relawan</p>
              <button type="button" onClick={requestReporterGps} disabled={gpsStatus === "loading"}
                className="rounded-lg border border-sky-300 bg-white px-2.5 py-1.5 font-bold text-sky-900 disabled:cursor-wait disabled:opacity-60">
                {gpsStatus === "loading" ? "Mencari GPS…" : reporterGps ? "Perbarui GPS" : "Coba GPS lagi"}
              </button>
            </div>
            {reporterGps ? (
              <p>
                {reporterGps.lat.toFixed(5)}, {reporterGps.lng.toFixed(5)}
                {Number.isFinite(reporterGps.accuracy) ? ` · akurasi ±${Math.round(reporterGps.accuracy)} m` : ""}
                {" · "}posisi ini dikirim ke koordinator bersama laporan.
              </p>
            ) : (
              <p>{gpsStatus === "loading" ? "Sedang mengambil lokasi perangkat…" : "GPS belum tersedia. Kamu tetap dapat menentukan titik laporan secara manual."}</p>
            )}
            {gpsMessage && <p role="status" className="text-amber-800">{gpsMessage}</p>}
          </div>

          <div className="space-y-2 rounded-xl border border-amber-200 bg-amber-50/70 px-3.5 py-3 text-xs text-amber-950">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <p className="font-bold">Titik jalan rusak</p>
              {reporterGps && (
                <button type="button" onClick={() => onSelectCoords?.({ lat: reporterGps.lat, lng: reporterGps.lng })}
                  className="rounded-lg border border-amber-300 bg-white px-2.5 py-1.5 font-bold text-amber-900">
                  Gunakan titik GPS
                </button>
              )}
            </div>
            <p>
              {Number.isFinite(selectedCoords?.lat) && Number.isFinite(selectedCoords?.lng)
                ? `${selectedCoords.lat.toFixed(5)}, ${selectedCoords.lng.toFixed(5)}`
                : "Belum dipilih"}
            </p>
            <p>Klik titik pada peta atau isi koordinat di bawah untuk melaporkan lokasi jalan yang berbeda dari posisi GPS-mu.</p>
            <div className="grid gap-2 sm:grid-cols-2">
              <label className="grid gap-1 font-semibold">
                Lintang
                <input type="number" min="-90" max="90" step="any" value={Number.isFinite(selectedCoords?.lat) ? selectedCoords.lat : ""}
                  onChange={(event) => updateReportCoordinate("lat", event.target.value)}
                  className="min-w-0 rounded-lg border border-amber-200 bg-white px-2.5 py-2 text-sm font-normal text-slate-900" />
              </label>
              <label className="grid gap-1 font-semibold">
                Bujur
                <input type="number" min="-180" max="180" step="any" value={Number.isFinite(selectedCoords?.lng) ? selectedCoords.lng : ""}
                  onChange={(event) => updateReportCoordinate("lng", event.target.value)}
                  className="min-w-0 rounded-lg border border-amber-200 bg-white px-2.5 py-2 text-sm font-normal text-slate-900" />
              </label>
            </div>
            {Number.isFinite(selectedCoords?.lat) && Number.isFinite(selectedCoords?.lng) && (
              <p className="font-semibold">Titik laporan siap dikirim ke koordinator.</p>
            )}
          </div>

          <input
            type="text"
            required
            placeholder="Nama ruas jalan / patokan lokasi"
            value={laporan.lokasi}
            onChange={(e) => setLaporan({ ...laporan, lokasi: e.target.value })}
            className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
          />

          <select
            value={laporan.tingkat}
            onChange={(e) => setLaporan({ ...laporan, tingkat: e.target.value })}
            className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
          >
            <option value="Ringan">Tingkat Kerusakan: Ringan</option>
            <option value="Sedang">Tingkat Kerusakan: Sedang</option>
            <option value="Terputus">Tingkat Kerusakan: Terputus / Berat</option>
          </select>

          {accessRoutes.length > 0 && (
            <label className="block text-xs font-semibold text-slate-700">
              Jalur akses terkait (opsional)
              <select
                value={laporan.accessRouteId}
                onChange={(e) => setLaporan({ ...laporan, accessRouteId: e.target.value })}
                className="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm font-normal outline-none focus:border-red-500 focus:bg-white"
              >
                <option value="">Tidak terkait jalur tertentu</option>
                {accessRoutes.map((route) => (
                  <option key={route.id} value={route.id}>{route.name}</option>
                ))}
              </select>
            </label>
          )}

          <textarea
            rows={3}
            required
            placeholder="Jelaskan kondisi jalan, hambatan akses, atau rute alternatif..."
            value={laporan.catatan}
            onChange={(e) => setLaporan({ ...laporan, catatan: e.target.value })}
            className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
          />

          <div className="rounded-xl border border-dashed border-slate-300 bg-slate-50/70 p-3">
            <label className="block text-[11px] font-bold tracking-wider text-slate-700 uppercase">
              UNGGAH FOTO OPSIONAL (JPG/PNG/WEBP, MAKS. 2 MB)
            </label>
            <input
              type="file"
              accept=".jpg,.jpeg,.png,.webp,image/jpeg,image/png,image/webp"
              onChange={handleFileChange}
              className="mt-1.5 block w-full cursor-pointer text-xs text-slate-600"
            />
            {laporan.file && !laporan.errorFile && (
              <p className="mt-1.5 text-xs font-semibold text-emerald-700">
                File terpilih: {laporan.file.name} (
                {(laporan.file.size / 1024).toFixed(1)} KB)
              </p>
            )}
            {laporan.errorFile && (
              <p className="mt-1.5 text-xs font-semibold text-red-600">
                {laporan.errorFile}
              </p>
            )}
          </div>

          <button
            type="submit"
            className="w-full cursor-pointer rounded-xl bg-red-600 py-2.5 text-xs font-bold text-white shadow-2xs transition hover:bg-red-700"
          >
            Kirim Laporan ke Koordinator
          </button>

          {laporan.sukses && (
            <p className="rounded-xl border border-emerald-200 bg-emerald-50 p-3 text-xs text-emerald-900">
              {laporan.sukses}
            </p>
          )}
        </form>
      </div>
    </div>
  );
}
