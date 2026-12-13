import { useId } from "react";
import { motion, useIsPresent, useReducedMotion } from "motion/react";
import "./HazardDock.css";
import HazardIcon from "./HazardIcon";

export default function HazardDock({ hazards, value, onChange }) {
  const id = useId();
  const reduce = useReducedMotion();
  const present = useIsPresent();
  return <motion.div className="hazard-dock" role="group" aria-label="Eksplorasi bahaya" inert={!present}
    initial={{ y: reduce ? 0 : 80, opacity: 0 }} animate={{ y: 0, opacity: 1 }} exit={{ y: reduce ? 0 : 110, opacity: 0 }}
    transition={{ duration: reduce ? 0 : .32, ease: [.22, .8, .25, 1] }} style={{ pointerEvents: present ? "auto" : "none" }}>
    {hazards.map(({ name }, index) => <motion.button key={name} type="button" aria-label={name}
      data-hazard={index} aria-pressed={name === value} onClick={() => onChange(name === value ? "" : name)}
      whileTap={reduce ? undefined : { scale: .88 }} whileHover={reduce ? undefined : { y: -3 }}>
      {name === value && <motion.span className="hazard-dock-active" layoutId={`${id}-active`}
        transition={reduce ? { duration: 0 } : { type: "spring", stiffness: 380, damping: 30 }} />}
      <HazardIcon index={index} />
      <span className="hazard-dock-tooltip" aria-hidden="true">{name}</span>
    </motion.button>)}
  </motion.div>;
}
