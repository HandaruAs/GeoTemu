// Original 32px SVG drawings. Each moving group depicts a part of the event.
const cone = <path d="M3 27 12 12h5l8 15M11 12q3 3 7 0" />;

export default function HazardIcon({ index }) {
  const art = [
    <>{cone}<g className="hazard-pyro-rear"><path d="M13 17c1-4 5-4 6-1 3-2 6 0 5 3 4-1 6 2 4 5H17c-4 0-6-4-4-7Z" fill="currentColor" fillOpacity=".16" /></g><g className="hazard-pyro-front"><path d="M16 25c-2-3 1-6 4-4 1-4 6-3 6 0 4-1 6 4 3 6H16" /><path d="M19 29h3m3 0h3" /></g></>,
    <>{cone}<path d="M13 14c-3 4 3 4 0 8s1 5 2 6" strokeWidth="3.4" opacity=".3" /><path className="hazard-lava-flow" d="M13 14c-3 4 3 4 0 8s1 5 2 6" strokeWidth="2" /><g className="hazard-lava-drop"><circle cx="18" cy="23" r="1.2" fill="currentColor" stroke="none" /></g></>,
    <><path d="M3 27 12 9l5 9 12 9M10 12l4 3" /><g className="hazard-avalanche-one"><path d="m15 15 3-1 2 3-3 2Z" fill="currentColor" fillOpacity=".3" /></g><g className="hazard-avalanche-two"><path d="m21 20 3-1 2 3-3 2Z" fill="currentColor" fillOpacity=".2" /></g><path d="M20 29h10" /></>,
    <><path d="m3 13 6-8 5 8m10-5 5 7M13 15c-6 4 7 5 3 9l-4 5M19 14c-4 4 9 6 5 10l-4 5" /><path className="hazard-lahar-water" d="M16 16c-6 4 8 5 4 10" strokeWidth="2.5" /><g className="hazard-lahar-debris"><path d="m14 21 2-1 2 2-2 1Z" fill="currentColor" /></g></>,
    <><path d="M4 29 12 19h6l7 10M12 19q3 2 6 0" /><g className="hazard-ash-plume"><path d="M12 17V12C5 12 5 7 10 6c0-5 7-5 9-2 6-1 9 5 4 8h-6v5" fill="currentColor" fillOpacity=".12" /></g><g className="hazard-ash-fall"><circle cx="6" cy="15" r=".8" fill="currentColor" /><circle cx="24" cy="16" r=".8" fill="currentColor" /><circle cx="27" cy="12" r=".8" fill="currentColor" /></g></>,
    <><path d="m3 29 9-13h6l10 13M12 16q3 2 6 0" /><path className="hazard-ballistic-trail" d="M15 14Q7 0 3 12m14 1Q24 0 29 10" strokeDasharray="2 3" opacity=".5" /><g className="hazard-ballistic-left"><path d="m3 8 2 1-1 3-3-1Z" fill="currentColor" fillOpacity=".3" /></g><g className="hazard-ballistic-right"><path d="m26 7 3-1 2 3-3 2Z" fill="currentColor" fillOpacity=".3" /></g></>,
    <><path d="M4 28 11 21h10l7 7M11 21q5 3 10 0" /><g className="hazard-gas-one"><path d="M12 19c-7-4 5-6 0-10" /></g><g className="hazard-gas-two"><path d="M18 18c-7-5 6-7 0-13" /></g><g className="hazard-gas-three"><path d="M23 17c-3-3 4-5 1-8" /></g></>,
  ];
  return <svg className="hazard-art" viewBox="0 0 32 32" width="28" height="28" fill="none" stroke="currentColor"
    strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{art[index]}</svg>;
}
