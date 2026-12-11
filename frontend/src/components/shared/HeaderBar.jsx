import { useState, useRef, useEffect } from "react";

export default function HeaderBar({
  wilayahList,
  selectedArea,
  setSelectedArea,
  role,
  setRole,
  loggedInRelawan,
  loggedInKoordinator,
  onLogoutRole,
  onBackLanding,
}) {
  const [openMenu, setOpenMenu] = useState(false);
  const menuRef = useRef(null);

  useEffect(() => {
    function handleOutsideClick(e) {
      if (menuRef.current && !menuRef.current.contains(e.target)) {
        setOpenMenu(false);
      }
    }
    document.addEventListener("mousedown", handleOutsideClick);
    return () => document.removeEventListener("mousedown", handleOutsideClick);
  }, []);

  const activeSessionLabel =
    role === "relawan" && loggedInRelawan
      ? `Relawan: ${loggedInRelawan.nama}`
      : role === "koordinator" && loggedInKoordinator
      ? `Koordinator: ${loggedInKoordinator.nama}`
      : null;

  return (
    <header className="relative z-30 rounded-2xl border border-slate-200/90 bg-white/95 px-5 py-3 shadow-2xs backdrop-blur-xs">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <div className="flex flex-wrap items-center gap-3">
          <button
            type="button"
            onClick={onBackLanding}
            className="cursor-pointer text-left transition hover:opacity-80"
            title="Kembali ke halaman awal"
          >
            <span className="text-lg font-extrabold tracking-tight text-slate-900">
              GeoTemu
            </span>
            <span className="ml-2 rounded-md bg-red-50 px-2 py-0.5 text-xs font-semibold text-red-700 ring-1 ring-red-200">
              MAGMA · PVMBG
            </span>
          </button>

          {activeSessionLabel && (
            <span className="rounded-full bg-emerald-50 px-3 py-1 text-xs font-semibold text-emerald-800 ring-1 ring-emerald-200">
              {activeSessionLabel}
            </span>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <button
            type="button"
            onClick={() => setRole("masyarakat")}
            className={`cursor-pointer rounded-xl px-4 py-2 text-xs font-bold transition ${
              role === "masyarakat"
                ? "bg-red-600 text-white shadow-2xs"
                : "border border-slate-200 bg-slate-50 text-slate-700 hover:bg-slate-100"
            }`}
          >
            Info Publik
          </button>

          <select
            aria-label="Pilih Kawasan"
            value={selectedArea}
            onChange={(e) => setSelectedArea(e.target.value)}
            className="cursor-pointer rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-xs font-semibold text-slate-800 outline-none transition focus:border-red-500 focus:bg-white"
          >
            <option value="" disabled>
              Pilih Kawasan
            </option>
            {wilayahList.map((w) => (
              <option key={w.id} value={w.id}>
                {w.nama}
              </option>
            ))}
          </select>

          {/* Dropdown Masuk Petugas: 2 opsi saja (Relawan & Koordinator) */}
          <div className="relative" ref={menuRef}>
            <button
              type="button"
              onClick={() => setOpenMenu((prev) => !prev)}
              className="inline-flex cursor-pointer items-center gap-2 rounded-xl border border-slate-300 bg-white px-4 py-2 text-xs font-bold text-slate-800 shadow-2xs transition hover:bg-slate-50"
            >
              <span>
                {role === "relawan"
                  ? "Relawan"
                  : role === "koordinator"
                  ? "Koordinator"
                  : "Masuk Petugas"}
              </span>
              <span className="text-[10px] text-slate-500">▼</span>
            </button>

            {openMenu && (
              <div className="absolute right-0 z-40 mt-2 w-48 rounded-2xl border border-slate-200 bg-white p-1.5 shadow-lg">
                <button
                  type="button"
                  onClick={() => {
                    setRole("relawan");
                    setOpenMenu(false);
                  }}
                  className="flex w-full cursor-pointer items-center justify-between rounded-xl px-3.5 py-2 text-left text-xs font-semibold text-slate-800 hover:bg-slate-50"
                >
                  <span>Relawan</span>
                  {role === "relawan" && (
                    <span className="h-2 w-2 rounded-full bg-red-600" />
                  )}
                </button>

                <button
                  type="button"
                  onClick={() => {
                    setRole("koordinator");
                    setOpenMenu(false);
                  }}
                  className="flex w-full cursor-pointer items-center justify-between rounded-xl px-3.5 py-2 text-left text-xs font-semibold text-slate-800 hover:bg-slate-50"
                >
                  <span>Koordinator</span>
                  {role === "koordinator" && (
                    <span className="h-2 w-2 rounded-full bg-red-600" />
                  )}
                </button>

                {(loggedInRelawan || loggedInKoordinator) && (
                  <div className="mt-1 border-t border-slate-100 pt-1">
                    <button
                      type="button"
                      onClick={() => {
                        onLogoutRole?.();
                        setOpenMenu(false);
                      }}
                      className="w-full cursor-pointer rounded-xl px-3.5 py-2 text-left text-xs font-semibold text-red-600 hover:bg-red-50"
                    >
                      Keluar Akun
                    </button>
                  </div>
                )}
              </div>
            )}
          </div>
        </div>
      </div>
    </header>
  );
}