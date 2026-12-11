export default function MagmaPixelCorner({ position = "top-right" }) {
  const isTopRight = position === "top-right";

  return (
    <div
      aria-hidden="true"
      className={`pointer-events-none fixed z-0 opacity-90 ${
        isTopRight ? "top-0 right-0" : "bottom-0 left-0"
      }`}
    >
      <svg
        width="160"
        height="160"
        viewBox="0 0 160 160"
        fill="none"
        className={isTopRight ? "" : "rotate-180"}
      >
        <rect x="80" y="0" width="40" height="40" fill="#B91C1C" />
        <rect x="120" y="0" width="40" height="40" fill="#991B1B" />
        <rect x="120" y="40" width="40" height="40" fill="#DC2626" />
        <rect x="80" y="40" width="40" height="40" fill="#F97316" />
        <rect x="40" y="0" width="40" height="40" fill="#EA580C" />
        <rect x="120" y="80" width="40" height="40" fill="#F59E0B" />
        <rect x="140" y="120" width="20" height="40" fill="#FACC15" />
        <rect x="20" y="0" width="20" height="20" fill="#FDBA74" />
      </svg>
    </div>
  );
}