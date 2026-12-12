import { cloneElement, useState } from "react";
import RouteRecommendation from "./RouteRecommendation";

const AKUN_KOORDINATOR = {
  nama: "Koordinator Posko Terpadu",
  email: "koordinator@geotemu.id",
  kodeAkses: "POSKO-2026",
};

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
  notifications = [],
  laporanMasuk = [],
  relawanDaftar = [],
  poskoList = [],
  wilayahList = [],
  selectedArea,
  magma,
  onReviewReport,
  onReviewVolunteer,
  onUpdatePosko,
  onAddPosko,
  onAddTugas,
  onUpdateBahaya,
  onCreateRegistrationLink,
  registrationLink,
  mapSlot,
  jalanData = [],
  incidents = [],
  selectedCoords,
  onCreateIncident,
  onCloseIncident,
  onUpdateJalanStatus,
  onPanggilRelawan,
}) {
  const [form, setForm] = useState({
    email: AKUN_KOORDINATOR.email,
    kodeAkses: "POSKO-2026",
    error: "",
  });
  const [poskoBaru, setPoskoBaru] = useState({ nama: "", lokasi: "", kontak: "", stok: "", lat: "", lng: "" });
  const [peranRelawan, setPeranRelawan] = useState({});
  const [tugasBaru, setTugasBaru] = useState({ judul: "", rutePilihan: "", lat: "", lng: "" });
  const [routeCoords, setRouteCoords] = useState([]);
  const [recommendedRoute, setRecommendedRoute] = useState(null);
  const [targetCoords, setTargetCoords] = useState(null);
  const [panggilan, setPanggilan] = useState({ peran: "Semua Peran", pesan: "" });
  const [incidentDraft, setIncidentDraft] = useState({ judul: "", jenis: "Erupsi", catatan: "" });
  const [bahayaDraft, setBahayaDraft] = useState(null);
  const bahayaBaru = bahayaDraft?.areaId === selectedArea ? bahayaDraft : { status: magma?.status || "", rekomendasi: magma?.rekomendasi || "", catatanSaatKejadian: magma?.catatanSaatKejadian || "", catatanPascaKejadian: magma?.catatanPascaKejadian || "" };
  const setBahayaBaru = (next) => setBahayaDraft({ ...next, areaId: selectedArea });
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

  function handleSubmit(e) {
    e.preventDefault();
    if (!form.email.trim() || !form.kodeAkses.trim()) {
      setForm((prev) => ({
        ...prev,
        error: "Isi email dan kode akses koordinator terlebih dahulu.",
      }));
      return;
    }
    setForm((prev) => ({ ...prev, error: "" }));
    onLoginSuccess({
      nama: AKUN_KOORDINATOR.nama,
      email: form.email.trim(),
    });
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
              required
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              className="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm outline-none focus:border-red-500 focus:bg-white"
            />
          </div>

          <div>
            <label className="block text-[11px] font-bold tracking-wider text-slate-600 uppercase">
              KODE AKSES POSKO
            </label>
            <input
              type="password"
              required
              value={form.kodeAkses}
              onChange={(e) => setForm({ ...form, kodeAkses: e.target.value })}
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
            <button
              type="button"
              onClick={() => onLoginSuccess(AKUN_KOORDINATOR)}
              className="cursor-pointer rounded-xl border border-slate-200 bg-slate-50 px-4 py-2.5 text-xs font-semibold text-slate-700 hover:bg-slate-100"
            >
              Masuk Cepat Koordinator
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

        <button
          type="button"
          onClick={onLogout}
          className="cursor-pointer rounded-xl border border-slate-200 px-3.5 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
        >
          Keluar Koordinator
        </button>
      </div>

      <div className="grid gap-4 lg:grid-cols-12">
        <section className="rounded-2xl border border-slate-200 bg-white p-4 lg:col-span-8">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 className="font-extrabold text-slate-900">Peta Operasi Koordinator</h3>
              <p className="text-xs text-slate-500">Klik peta untuk memilih titik, lalu tandai sasaran atau tambah titik jalur.</p>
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
                }}
                className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-bold text-slate-700"
              >
                Reset
              </button>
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
        </section>

        <section className="space-y-4 lg:col-span-4">
          <div className="rounded-2xl border border-slate-200 bg-white p-5">
            <h3 className="font-extrabold">Incident</h3>
            <form
              className="mt-3 space-y-2"
              onSubmit={(event) => {
                event.preventDefault();
                onCreateIncident?.(incidentDraft);
                setIncidentDraft({ judul: "", jenis: "Erupsi", catatan: "" });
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

          <div className="rounded-2xl border border-slate-200 bg-white p-5">
            <h3 className="font-extrabold">Panggil Relawan</h3>
            <form
              className="mt-3 space-y-2"
              onSubmit={(event) => {
                event.preventDefault();
                onPanggilRelawan?.(panggilan.peran, panggilan.pesan);
              }}
            >
              <select value={panggilan.peran} onChange={(event) => setPanggilan({ ...panggilan, peran: event.target.value })} className="w-full rounded-lg border p-2 text-sm">
                <option>Semua Peran</option>
                <option>Logistik & Distribusi</option>
                <option>Asesmen Lapangan & Jalur</option>
                <option>Medis & Pertolongan Pertama</option>
                <option>Dapur Umum & Posko</option>
              </select>
              <textarea required value={panggilan.pesan} onChange={(event) => setPanggilan({ ...panggilan, pesan: event.target.value })} placeholder="Pesan panggilan" className="w-full rounded-lg border p-2 text-sm" />
              <button className="rounded-lg bg-slate-900 px-3 py-2 text-xs font-bold text-white">Panggil Berdasarkan Peran</button>
            </form>
          </div>
        </section>
      </div>

      <div className="grid gap-4 lg:grid-cols-12">
        {/* Notifikasi Perubahan Status Tugas Relawan */}
        <div className="rounded-2xl border border-slate-200/90 bg-white/95 p-5 shadow-2xs lg:col-span-6">
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-extrabold text-slate-900">
              Notifikasi Update Status Tugas Relawan
            </h3>
            <span className="rounded-full bg-red-100 px-2.5 py-0.5 text-xs font-bold text-red-800">
              {notifications.length} notif
            </span>
          </div>

          {notifications.length === 0 ? (
            <p className="mt-3 text-xs text-slate-500">
              Belum ada pembaruan status tugas dari relawan. Jika relawan mengubah status tugasnya, notifikasi akan langsung muncul di sini.
            </p>
          ) : (
            <div className="mt-3 space-y-2.5">
              {notifications.map((notif) => (
                <div
                  key={notif.id}
                  className="rounded-xl border border-amber-200 bg-amber-50/60 p-3 text-xs"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-bold text-slate-900">{notif.tugasJudul}</span>
                    <span className="rounded bg-white px-2 py-0.5 text-[11px] font-bold text-red-700 ring-1 ring-amber-200">
                      {notif.statusBaru}
                    </span>
                  </div>
                  <p className="mt-1 text-slate-700">
                    Oleh <strong>{notif.relawanNama}</strong> · {notif.waktu}
                  </p>
                  {notif.catatan && (
                    <p className="mt-1 text-slate-600">Catatan: {notif.catatan}</p>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Antrean Laporan Jalan Rusak Masuk */}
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
                  {lap.lat && lap.lng && <p className="mt-1 text-[11px] text-slate-500">Koordinat: {lap.lat.toFixed(5)}, {lap.lng.toFixed(5)}</p>}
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
          <div className="flex flex-wrap items-center justify-between gap-3"><div><h3 className="font-extrabold">Pendaftaran relawan</h3><p className="text-xs text-slate-500">Buat tautan dan tinjau pendaftar untuk wilayah aktif.</p></div><button type="button" onClick={onCreateRegistrationLink} className="rounded-xl bg-red-600 px-3 py-2 text-xs font-bold text-white">Buat & salin tautan</button></div>
          {registrationLink && <p className="mt-3 break-all rounded-lg bg-slate-50 p-3 text-xs text-slate-700">Tautan siap dibagikan: <a className="underline" href={registrationLink}>{registrationLink}</a></p>}
          {relawanDaftar.filter((v) => v.areaId === selectedArea).length === 0 ? <p className="mt-3 text-sm text-slate-500">Belum ada pendaftar baru.</p> : <div className="mt-3 space-y-2">{relawanDaftar.filter((v) => v.areaId === selectedArea).map((v) => <div key={v.id} className="rounded-xl border border-slate-200 p-3 text-sm"><div className="flex justify-between gap-2"><strong>{v.nama}</strong><span className="text-xs">{v.status}{v.assignedRole ? ` · ${v.assignedRole}` : ""}</span></div><p className="text-xs text-slate-600">{v.keahlian} · {v.kontak} · {v.kodePosko}</p>{v.status === "Menunggu" && <div className="mt-2 flex flex-wrap gap-2"><select aria-label={`Peran untuk ${v.nama}`} value={peranRelawan[v.id] || v.keahlian} onChange={(e) => setPeranRelawan({ ...peranRelawan, [v.id]: e.target.value })} className="rounded-lg border px-2 py-1 text-xs"><option>Logistik & Distribusi</option><option>Asesmen Lapangan & Jalur</option><option>Medis & Pertolongan Pertama</option><option>Dapur Umum & Posko</option></select><button type="button" onClick={() => onReviewVolunteer?.(v.id, true, peranRelawan[v.id] || v.keahlian)} className="rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-bold text-white">Setujui & tetapkan peran</button><button type="button" onClick={() => onReviewVolunteer?.(v.id, false)} className="rounded-lg border px-3 py-1.5 text-xs font-bold">Tolak</button></div>}</div>)}</div>}
        </section>

        <section className="rounded-2xl border border-slate-200 bg-white p-5">
          <h3 className="font-extrabold">Status Jalan Terverifikasi</h3>
          <div className="mt-3 space-y-2">
            {jalanData.map((jalan) => (
              <div key={jalan.id} className="rounded-xl border border-slate-200 p-3 text-sm">
                <p className="font-bold text-slate-900">{jalan.lokasi}</p>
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
          <div className="mt-3 space-y-2">{poskoList.map((p) => <div key={p.id} className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 p-3 text-sm"><div><strong>{p.nama}</strong><p className="text-xs text-slate-500">{p.lokasi} · {p.kontak} · Stok: {p.stok || "Belum diisi"}</p><input aria-label={`Stok ${p.nama}`} placeholder="Perbarui stok bantuan" value={p.stok || ""} onChange={(e) => onUpdatePosko?.({ ...p, stok: e.target.value })} className="mt-1 rounded-lg border px-2 py-1 text-xs"/></div><select aria-label={`Status ${p.nama}`} value={p.status} onChange={(e) => onUpdatePosko?.({ ...p, status: e.target.value })} className="rounded-lg border px-2 py-1"><option>Buka</option><option>Tutup</option></select></div>)}</div>
          <form className="mt-4 grid gap-2 sm:grid-cols-2" onSubmit={(e) => { e.preventDefault(); onAddPosko?.({ ...poskoBaru, lat: Number(poskoBaru.lat), lng: Number(poskoBaru.lng), status: "Buka" }); setPoskoBaru({ nama: "", lokasi: "", kontak: "", stok: "", lat: "", lng: "" }); }}>
            <input required placeholder="Nama posko" value={poskoBaru.nama} onChange={(e) => setPoskoBaru({ ...poskoBaru, nama: e.target.value })} className="rounded-lg border p-2 text-sm"/>
            <input required placeholder="Lokasi/alamat" value={poskoBaru.lokasi} onChange={(e) => setPoskoBaru({ ...poskoBaru, lokasi: e.target.value })} className="rounded-lg border p-2 text-sm"/>
            <input required placeholder="Kontak" value={poskoBaru.kontak} onChange={(e) => setPoskoBaru({ ...poskoBaru, kontak: e.target.value })} className="rounded-lg border p-2 text-sm"/>
            <input placeholder="Stok bantuan" value={poskoBaru.stok} onChange={(e) => setPoskoBaru({ ...poskoBaru, stok: e.target.value })} className="rounded-lg border p-2 text-sm"/>
            <div className="flex gap-2">
              <input required type="number" step="any" placeholder="Lintang" value={poskoBaru.lat} onChange={(e) => setPoskoBaru({ ...poskoBaru, lat: e.target.value })} className="min-w-0 rounded-lg border p-2 text-sm"/>
              <input required type="number" step="any" placeholder="Bujur" value={poskoBaru.lng} onChange={(e) => setPoskoBaru({ ...poskoBaru, lng: e.target.value })} className="min-w-0 rounded-lg border p-2 text-sm"/>
            </div>
            <button type="button" onClick={() => selectedCoords && setPoskoBaru((prev) => ({ ...prev, lat: String(selectedCoords.lat), lng: String(selectedCoords.lng) }))} disabled={!selectedCoords} className="rounded-lg border border-blue-300 bg-blue-50 px-3 py-2 text-xs font-bold text-blue-800 disabled:opacity-50">Gunakan Titik Peta</button>
            <button className="rounded-lg bg-slate-900 px-3 py-2 text-xs font-bold text-white sm:col-span-2">Tambah posko</button>
          </form>
        </section>

        <section className="rounded-2xl border border-slate-200 bg-white p-5">
          <h3 className="font-extrabold">Tugas dan rute distribusi</h3>
          <form className="mt-3 space-y-2" onSubmit={(e) => { e.preventDefault(); onAddTugas?.(tugasBaru); setTugasBaru({ judul: "", rutePilihan: "", lat: "", lng: "" }); }}>
            <input required placeholder="Nama tugas bantuan" value={tugasBaru.judul} onChange={(e) => setTugasBaru({ ...tugasBaru, judul: e.target.value })} className="w-full rounded-lg border p-2 text-sm"/>
            <textarea required placeholder="Rute aman / catatan pengantaran" value={tugasBaru.rutePilihan} onChange={(e) => setTugasBaru({ ...tugasBaru, rutePilihan: e.target.value })} className="w-full rounded-lg border p-2 text-sm"/>
            <div className="grid grid-cols-2 gap-2">
              <input type="number" step="any" placeholder="Lintang tujuan" value={tugasBaru.lat} onChange={(e) => setTugasBaru({ ...tugasBaru, lat: e.target.value })} className="rounded-lg border p-2 text-sm"/>
              <input type="number" step="any" placeholder="Bujur tujuan" value={tugasBaru.lng} onChange={(e) => setTugasBaru({ ...tugasBaru, lng: e.target.value })} className="rounded-lg border p-2 text-sm"/>
            </div>
            <button type="button" onClick={() => targetCoords && setTugasBaru((prev) => ({ ...prev, lat: String(targetCoords.lat), lng: String(targetCoords.lng) }))} disabled={!targetCoords} className="rounded-lg border border-blue-300 bg-blue-50 px-3 py-1.5 text-xs font-bold text-blue-800 disabled:opacity-50">Ambil Titik Sasaran Peta</button>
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
          <h3 className="font-extrabold">Pembaruan bahaya lanjutan</h3><p className="mt-1 text-xs text-slate-500">Wilayah: {wilayahList.find((w) => w.id === selectedArea)?.nama}</p>
          <form className="mt-3 space-y-2" onSubmit={(e) => { e.preventDefault(); onUpdateBahaya?.({ ...bahayaBaru, updatedAt: new Date().toLocaleString("id-ID") }); }}><input value={bahayaBaru.status} onChange={(e) => setBahayaBaru({ ...bahayaBaru, status: e.target.value })} placeholder="Status bahaya" className="w-full rounded-lg border p-2 text-sm"/><textarea value={bahayaBaru.rekomendasi} onChange={(e) => setBahayaBaru({ ...bahayaBaru, rekomendasi: e.target.value })} placeholder="Rekomendasi umum" className="w-full rounded-lg border p-2 text-sm"/><textarea value={bahayaBaru.catatanSaatKejadian} onChange={(e) => setBahayaBaru({ ...bahayaBaru, catatanSaatKejadian: e.target.value })} placeholder="Info saat kejadian" className="w-full rounded-lg border p-2 text-sm"/><textarea value={bahayaBaru.catatanPascaKejadian} onChange={(e) => setBahayaBaru({ ...bahayaBaru, catatanPascaKejadian: e.target.value })} placeholder="Info pascakejadian" className="w-full rounded-lg border p-2 text-sm"/><button className="rounded-lg bg-red-600 px-3 py-2 text-xs font-bold text-white">Simpan pembaruan</button></form>
        </section>
      </div>
    </div>
  );
}
