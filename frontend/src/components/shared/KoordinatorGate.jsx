import { useState } from "react";

const AKUN_KOORDINATOR = {
  nama: "Koordinator Posko Terpadu",
  email: "koordinator@geotemu.id",
  kodeAkses: "POSKO-2026",
};

export default function KoordinatorGate({
  account,
  onLoginSuccess,
  onLogout,
  notifications = [],
  laporanMasuk = [],
}) {
  const [form, setForm] = useState({
    email: AKUN_KOORDINATOR.email,
    kodeAkses: "POSKO-2026",
    error: "",
  });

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
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}