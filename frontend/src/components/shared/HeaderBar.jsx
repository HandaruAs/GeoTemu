import { useEffect, useId, useRef, useState } from "react";
import "./GeoMapWorkspace.css";
import GeoTemuLogo from "./GeoTemuLogo";

function UserIcon() {
  return (
    <svg className="geotemu-nav-user-icon" viewBox="0 0 24 24" width="18" height="18"
      fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"
      strokeLinejoin="round" aria-hidden="true" focusable="false">
      <circle cx="12" cy="8" r="4" />
      <path d="M4 21a8 8 0 0 1 16 0" />
    </svg>
  );
}

export default function HeaderBar({
  wilayahList, selectedArea, setSelectedArea, role, setRole,
  loggedInRelawan, loggedInKoordinator, onLogoutRole,
  onShowMap, onShowAccess, accessOpen = false,
}) {
  const [openMenu, setOpenMenu] = useState(false);
  const menuRef = useRef(null);
  const menuButton = useRef(null);
  const menuId = useId();
  const publicMap = role === "masyarakat";

  useEffect(() => {
    if (!openMenu) return;
    function closeOnOutside(event) {
      if (!menuRef.current.contains(event.target)) setOpenMenu(false);
    }
    document.addEventListener("pointerdown", closeOnOutside);
    return () => document.removeEventListener("pointerdown", closeOnOutside);
  }, [openMenu]);

  function showMap() {
    setOpenMenu(false);
    if (publicMap) onShowMap?.();
    else setRole("masyarakat");
  }

  function chooseRole(nextRole) {
    setOpenMenu(false);
    setRole(nextRole);
  }

  const session = role === "relawan" ? loggedInRelawan : role === "koordinator" ? loggedInKoordinator : null;

  return (
    <header className="geotemu-nav geotemu-glass" data-workspace={publicMap ? "public" : "staff"}>
      <button type="button" className="geotemu-brand" onClick={showMap} aria-label="GeoTemu, kembali ke peta">
        <GeoTemuLogo />
      </button>

      <nav aria-label="Navigasi utama" className="geotemu-nav-links">
        <button type="button" className="geotemu-nav-link" aria-pressed={publicMap && !accessOpen} onClick={showMap}>
          Peta
        </button>
        {publicMap ? (
          <button type="button" className="geotemu-nav-link" aria-expanded={accessOpen}
            aria-controls={accessOpen ? "geotemu-map-details" : undefined} onClick={onShowAccess}>
            Posko &amp; akses
          </button>
        ) : (
          <select aria-label="Pilih Kawasan" value={selectedArea} onChange={(event) => setSelectedArea(event.target.value)}>
            {wilayahList.map(({ id, nama }) => <option key={id} value={id}>{nama}</option>)}
          </select>
        )}
      </nav>

      <div className="geotemu-nav-account" ref={menuRef} onKeyDown={(event) => {
        if (event.key === "Escape" && openMenu) {
          event.preventDefault();
          setOpenMenu(false);
          menuButton.current.focus();
        }
      }}>
        <button ref={menuButton} type="button" className="geotemu-nav-login" aria-expanded={openMenu}
          aria-label={role === "relawan" ? "Relawan" : role === "koordinator" ? "Koordinator" : "Masuk Petugas"}
          aria-controls={menuId} onClick={() => setOpenMenu((value) => !value)}>
          <UserIcon />
          <span>{role === "relawan" ? "Relawan" : role === "koordinator" ? "Koordinator" : "Masuk Petugas"}</span>
        </button>
        <div id={menuId} className="geotemu-nav-menu geotemu-glass" hidden={!openMenu}>
          {session?.nama && <p className="geotemu-nav-session">{session.nama}</p>}
          <button type="button" onClick={() => chooseRole("relawan")}>Relawan</button>
          <button type="button" onClick={() => chooseRole("koordinator")}>Koordinator</button>
          {(loggedInRelawan || loggedInKoordinator) && (
            <button type="button" onClick={() => {
              setOpenMenu(false);
              onLogoutRole?.();
            }}>Keluar akun</button>
          )}
        </div>
      </div>
    </header>
  );
}
