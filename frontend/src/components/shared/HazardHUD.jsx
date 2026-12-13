import { motion, useIsPresent, useReducedMotion } from "motion/react";
import HazardIcon from "./HazardIcon";
import ExposurePanel from "./ExposurePanel";
import AnimatedAccordion from "../ui/AnimatedAccordion";
import "./HazardHUD.css";

const number = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 });

export default function HazardHUD({ name, volcano, index, evidence, reports, distance, onClose, exposure, exposureSurface, exposureStatus, onInspect }) {
  const reduce = useReducedMotion();
  const present = useIsPresent();
  const maximum = Math.max(1, ...reports.map((r) => r.toKm));
  return <motion.div className="hazard-hud" aria-label={`Informasi ${name}`} inert={!present}
    initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} transition={{ duration: reduce ? 0 : .24 }}>
    <section className="hud-status hud-glass" aria-label="Bahaya dipilih">
      <span className="hud-symbol"><HazardIcon index={index} /></span>
      <div><span className="hud-eyebrow">{volcano} / LAPISAN BAHAYA</span><h2>{name}</h2></div>
      <span className="hud-kind">{evidence.kind}</span>
      <button className="hud-close" type="button" onClick={onClose} aria-label="Tutup informasi bahaya">
        <svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true"><path d="m6 6 12 12M6 18 18 6" /></svg>
      </button>
    </section>

    {reports.length > 0 && <section className="hud-chart hud-glass" aria-label="Grafik jarak laporan">
      <span className="hud-eyebrow">CATATAN JARAK</span><h3>Jarak per laporan <span>km</span></h3>
      <div className="hud-bars">{reports.map((report) => <a key={report.source} href={report.source} target="_blank" rel="noreferrer" className="hud-bar-row"
        aria-label={`${report.date}: ${report.toKm} km, ${report.advisory ? "acuan pembatasan" : "pengamatan"}`}>
        <span className="hud-bar-label">{report.date}<small>{report.advisory ? "Acuan pembatasan historis" : "Pengamatan"}</small></span>
        <span className="hud-bar-track"><motion.span initial={{ scaleX: reduce ? 1 : 0 }} animate={{ scaleX: 1 }}
          transition={{ duration: reduce ? 0 : .5 }} style={{ width: `${report.toKm / maximum * 100}%` }} /></span>
        <b>{number.format(report.toKm)}</b>
      </a>)}</div>
      <p className="hud-footnote">Arsip laporan, bukan pembacaan waktu nyata.</p>
    </section>}

    <section className="hud-report hud-glass" aria-label="Analisis paparan dan sumber bahaya">
      <ExposurePanel analysis={exposure} basis={exposureSurface} status={exposureStatus} onInspect={onInspect} />
      <AnimatedAccordion className="exposure-source" title="Detail sumber lapisan" defaultOpen={!exposure.available}>
      <span className="hud-eyebrow">RINGKASAN SUMBER</span><h3>{evidence.title || name}</h3>
      {Number.isFinite(distance) && <div className="hud-metric"><strong>{number.format(distance)}<small> km</small></strong><span>{evidence.metricLabel || "Jarak acuan peta"}</span></div>}
      <p className="hud-description">{evidence.description}</p>
      {evidence.note && <p className="hud-note">{evidence.note}</p>}
      {evidence.source && <a className="hud-source" href={evidence.source} target="_blank" rel="noreferrer">{evidence.sourceLabel || "Buka sumber"} <span aria-hidden="true">↗</span></a>}
      </AnimatedAccordion>
    </section>
  </motion.div>;
}
