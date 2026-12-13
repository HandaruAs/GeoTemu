// Adapted from ibelick / Motion Primitives Accordion (21st.dev), MIT.
// Source and license: THIRD_PARTY.md.
import { useId, useState } from "react";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";

export default function AnimatedAccordion({ title, children, className = "", defaultOpen = false }) {
  const [expanded, setExpanded] = useState(defaultOpen);
  const id = useId();
  const reduce = useReducedMotion();
  return (
    <div className={`volcano-accordion ${className}`} data-expanded={expanded}>
      <h2>
        <button type="button" aria-expanded={expanded} aria-controls={id}
          onClick={() => setExpanded((value) => !value)}>
          <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor"
            strokeWidth="2" aria-hidden="true" style={{ transform: `rotate(${expanded ? 90 : 0}deg)` }}>
            <path d="m9 5 7 7-7 7" />
          </svg>
          {title}
        </button>
      </h2>
      <div id={id} inert={!expanded}>
        <AnimatePresence initial={false}>
          {expanded && <motion.div initial={{ height: 0, opacity: 0 }} animate={{ height: "auto", opacity: 1 }}
            exit={{ height: 0, opacity: 0 }} transition={reduce ? { duration: 0 } : { type: "spring", bounce: 0, duration: .35 }}
            className="volcano-accordion-content">
            <div>{children}</div>
          </motion.div>}
        </AnimatePresence>
      </div>
    </div>
  );
}
