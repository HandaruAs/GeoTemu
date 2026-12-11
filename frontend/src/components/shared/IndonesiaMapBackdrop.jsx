export default function IndonesiaMapBackdrop() {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none fixed inset-0 z-0 overflow-hidden opacity-[0.075] select-none"
    >
      <svg
        viewBox="0 0 1200 520"
        fill="none"
        className="h-full w-full object-cover"
        preserveAspectRatio="xMidYMid slice"
      >
        <defs>
          <linearGradient id="indoGrad" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="#991b1b" />
            <stop offset="50%" stopColor="#c2410c" />
            <stop offset="100%" stopColor="#0f172a" />
          </linearGradient>
        </defs>

        {/* Siluet sederhana kepulauan Indonesia (Sumatra, Jawa, Kalimantan, Sulawesi, Papua) */}
        <path
          d="M115 165 L155 190 L225 255 L270 305 L255 318 L205 268 L138 205 L102 180 Z"
          fill="url(#indoGrad)"
        />
        <path
          d="M285 322 L355 328 L435 336 L475 344 L470 356 L425 348 L350 340 L282 334 Z"
          fill="url(#indoGrad)"
        />
        <path
          d="M365 165 L430 135 L495 152 L515 215 L475 265 L405 262 L365 215 Z"
          fill="url(#indoGrad)"
        />
        <path
          d="M565 170 L605 165 L618 205 L655 215 L645 232 L615 228 L602 275 L585 272 L592 220 L555 202 Z"
          fill="url(#indoGrad)"
        />
        <path
          d="M495 338 L555 342 L615 352 L655 362 L650 372 L605 362 L550 352 L492 348 Z"
          fill="url(#indoGrad)"
        />
        <path
          d="M845 210 L935 195 L1035 215 L1085 265 L1065 325 L985 320 L915 285 L855 255 Z"
          fill="url(#indoGrad)"
        />

        {/* Garis lintang/bujur tipis agar terasa seperti peta pemantauan */}
        <line x1="0" y1="140" x2="1200" y2="140" stroke="#475569" strokeWidth="0.7" strokeDasharray="6 6" />
        <line x1="0" y1="280" x2="1200" y2="280" stroke="#475569" strokeWidth="0.7" strokeDasharray="6 6" />
        <line x1="0" y1="420" x2="1200" y2="420" stroke="#475569" strokeWidth="0.7" strokeDasharray="6 6" />
      </svg>
    </div>
  );
}