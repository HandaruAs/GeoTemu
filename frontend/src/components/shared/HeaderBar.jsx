import { useEffect, useId, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { apiRequest, setAuthToken } from "../../data/apiClient";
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

function EyeIcon({ visible }) {
  return (
    <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor"
      strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12Z" />
      <circle cx="12" cy="12" r="3" />
      {!visible && <path d="m3 3 18 18" />}
    </svg>
  );
}

function CloseIcon() {
  return (
    <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor"
      strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
      <path d="M18 6 6 18" />
      <path d="m6 6 12 12" />
    </svg>
  );
}

export default function HeaderBar({
  wilayahList, selectedArea, setSelectedArea, role, setRole,
  loggedInRelawan, loggedInKoordinator, onLogoutRole,
  onLoginSuccess, onShowMap, onShowAccess, accessOpen = false,
}) {
  const [loginOpen, setLoginOpen] = useState(false);
  const [loginForm, setLoginForm] = useState({ email: "", password: "", error: "", submitting: false });
  const [showPassword, setShowPassword] = useState(false);
  const loginButton = useRef(null);
  const dialogId = useId();
  const publicMap = role === "masyarakat";
  const session = role === "relawan" ? loggedInRelawan : role === "koordinator" ? loggedInKoordinator : null;

  useEffect(() => {
    if (!loginOpen) return undefined;
    function closeOnEscape(event) {
      if (event.key === "Escape" && !loginForm.submitting) {
        setLoginOpen(false);
        loginButton.current?.focus();
      }
    }
    document.addEventListener("keydown", closeOnEscape);
    return () => document.removeEventListener("keydown", closeOnEscape);
  }, [loginOpen, loginForm.submitting]);

  function showMap() {
    if (publicMap) onShowMap?.();
    else setRole("masyarakat");
  }

  async function handleLogin(event) {
    event.preventDefault();
    setLoginForm((current) => ({ ...current, error: "", submitting: true }));
    try {
      const sessionResult = await apiRequest("/api/auth/login", {
        method: "POST",
        body: { email: loginForm.email, password: loginForm.password },
      });
      if (!sessionResult?.token) {
        throw new Error("Sesi login tidak lengkap. Silakan coba lagi.");
      }
      if (!["coordinator", "volunteer"].includes(sessionResult.user?.role)) {
        throw new Error("Jenis akun tidak dikenali.");
      }
      setAuthToken(sessionResult.token);
      onLoginSuccess(sessionResult);
      setLoginOpen(false);
      setLoginForm({ email: "", password: "", error: "", submitting: false });
    } catch (error) {
      setLoginForm((current) => ({ ...current, error: error.message, submitting: false }));
    }
  }

  function openCoordinatorRegistration() {
    setLoginOpen(false);
    setRole("koordinator");
  }

  return (
    <>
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

        <div className="geotemu-nav-account">
          {session ? (
            <div className="geotemu-nav-session-controls">
              <span className="geotemu-nav-login geotemu-nav-role">
                <UserIcon />
                {role === "relawan" ? "Relawan" : "Koordinator"}
              </span>
              <button type="button" className="geotemu-nav-logout" onClick={onLogoutRole}>Keluar</button>
            </div>
          ) : (
            <button ref={loginButton} type="button" className="geotemu-nav-login"
              aria-label="Login" aria-haspopup="dialog" aria-expanded={loginOpen} aria-controls={dialogId}
              onClick={() => {
                setLoginForm({ email: "", password: "", error: "", submitting: false });
                setShowPassword(false);
                setLoginOpen(true);
              }}>
              <UserIcon />
              <span className="geotemu-nav-login-label">Login</span>
            </button>
          )}
        </div>
      </header>

      {loginOpen && createPortal(
        <div className="geotemu-login-overlay">
          <section id={dialogId} className="geotemu-login-dialog geotemu-glass" role="dialog"
            aria-modal="true" aria-labelledby={`${dialogId}-title`}>
            <div className="geotemu-login-heading">
              <div>
                <h2 id={`${dialogId}-title`}>Login GeoTemu</h2>
                <p>Masuk dengan email dan kata sandi akunmu.</p>
              </div>
              <button
                type="button"
                className="geotemu-login-close"
                aria-label="Tutup login"
                disabled={loginForm.submitting}
                onClick={() => setLoginOpen(false)}
              >
                <CloseIcon />
              </button>
            </div>
            <form className="geotemu-login-form" onSubmit={handleLogin}>
              <label>
                Email
                <input type="email" autoComplete="username" required value={loginForm.email}
                  onChange={(event) => setLoginForm((current) => ({ ...current, email: event.target.value }))} />
              </label>
              <label>
                Kata sandi
                <span className="geotemu-password-field">
                  <input type={showPassword ? "text" : "password"} autoComplete="current-password" required
                    value={loginForm.password}
                    onChange={(event) => setLoginForm((current) => ({ ...current, password: event.target.value }))} />
                  <button type="button" className="geotemu-password-toggle"
                    aria-label={showPassword ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"}
                    aria-pressed={showPassword} onClick={() => setShowPassword((visible) => !visible)}>
                    <EyeIcon visible={showPassword} />
                  </button>
                </span>
              </label>
              {loginForm.error && <p className="geotemu-login-error" role="alert">{loginForm.error}</p>}
              <button type="submit" className="geotemu-login-submit" disabled={loginForm.submitting}>
                {loginForm.submitting ? "Memeriksa..." : "Login"}
              </button>
            </form>
            <div className="geotemu-login-footer">
              <span>Dashboard otomatis sesuai role akun. Pendaftaran relawan melalui tautan/QR posko.</span>
              <button type="button" onClick={openCoordinatorRegistration}>Daftarkan koordinator &amp; posko</button>
            </div>
          </section>
        </div>,
        document.body,
      )}
    </>
  );
}