import { useEffect, useId, useRef, useState } from "react";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";

export default function HazardSelect({ label, value, options, onChange }) {
  const [open, setOpen] = useState(false);
  const root = useRef(null);
  const trigger = useRef(null);
  const listId = useId();
  const reduce = useReducedMotion();
  const selected = options.find((option) => option.value === value) ?? options[0];

  useEffect(() => {
    if (!open) return;
    const close = (event) => {
      if (!root.current.contains(event.target)) setOpen(false);
    };
    document.addEventListener("pointerdown", close);
    return () => document.removeEventListener("pointerdown", close);
  }, [open]);

  function choose(nextValue) {
    onChange(nextValue);
    setOpen(false);
    trigger.current.focus();
  }

  return (
    <div className="hazard-select" ref={root} onKeyDown={(event) => {
      if (event.key === "Escape" && open) {
        event.stopPropagation();
        setOpen(false);
        trigger.current.focus();
      }
    }}>
      <span className="hazard-select-label">{label}</span>
      <button ref={trigger} type="button" className="hazard-select-trigger"
        aria-label={`${label}: ${selected.label}`} aria-expanded={open}
        aria-controls={listId} onClick={() => setOpen((current) => !current)}>
        {selected.label}
        <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor"
          strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="m6 9 6 6 6-6" />
        </svg>
      </button>
      <AnimatePresence>
      {open && <motion.ul id={listId} className="hazard-select-list"
        initial={{ opacity: 0, height: 0, y: -4 }} animate={{ opacity: 1, height: "auto", y: 0 }}
        exit={{ opacity: 0, height: 0, y: -4 }} inert={!open}
        transition={{ duration: reduce ? 0 : .2 }}>
        {options.map((option) => (
          <li key={option.value}>
            <button type="button" aria-pressed={option.value === value}
              onClick={() => choose(option.value)}>
              {option.label}
              {option.value === value && <span aria-hidden="true">✓</span>}
            </button>
          </li>
        ))}
      </motion.ul>}
      </AnimatePresence>
    </div>
  );
}
