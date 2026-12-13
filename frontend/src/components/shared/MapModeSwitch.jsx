import { useId } from "react";
import { motion, useReducedMotion } from "motion/react";
import "./MapModeSwitch.css";

function ModeIcon({ mode }) {
  return <svg viewBox="0 0 24 24" width="23" height="23" fill="none" stroke="currentColor"
    strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    {mode === "satellite" ? <><path d="m8 9 7 7 3-3-7-7Z" /><path d="m4 5 4-3 3 4-4 3Zm12 13 3-4 3 3-3 4Z" /><path d="m6 14 4 4M3 15a6 6 0 0 0 6 6M3 19v2h2" /></>
      : mode === "terrain" ? <><path d="M3 19c3-1 2-5 5-5s3 4 6 4 3-3 7-2M3 13c3 0 3-7 7-7s4 7 8 6l3-1M6 21c3-3 4 0 7 0s4-2 8-1M9 11c1-3 2-3 4 1" /></>
        : <><path d="M8 3 6 21M18 3l-2 18M3 8l18 2M3 16l18 2" /><path d="m10 4-.3 3M9 11l-.3 3m-.3 4L8 21m12-7-3-.3M6 12l-3-.3" /></>}
  </svg>;
}

export default function MapModeSwitch({ modes, value, onChange }) {
  const id = useId();
  const reduce = useReducedMotion();
  return <div className="geotemu-map-tools geotemu-glass map-mode-switch" role="group" aria-label="Mode peta">
    {modes.map((mode) => <motion.button key={mode.value} type="button" aria-label={mode.label}
      aria-pressed={value === mode.value} onClick={() => onChange(mode.value)}
      whileHover={reduce ? undefined : { y: -2 }} whileTap={reduce ? undefined : { scale: .88 }}
      transition={{ type: "spring", stiffness: 420, damping: 26 }}>
      {value === mode.value && <motion.span className="map-mode-active" layoutId={`${id}-active`}
        transition={reduce ? { duration: 0 } : { type: "spring", stiffness: 380, damping: 30 }} />}
      <span className="map-mode-icon"><ModeIcon mode={mode.value} /></span>
      <span className="map-mode-tooltip" aria-hidden="true">{mode.label}</span>
    </motion.button>)}
  </div>;
}
