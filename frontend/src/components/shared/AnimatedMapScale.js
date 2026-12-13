import L from "leaflet";

// Keep Leaflet's distance calculation and physical bar width; animate only its label.
const AnimatedMapScale = L.Control.Scale.extend({
  _updateScale(scale, text, ratio) {
    scale.style.width = `${Math.round(this.options.maxWidth * ratio)}px`;
    if (scale.dataset.value === text) return;
    const previous = scale.dataset.value;
    scale.dataset.value = text;
    scale.setAttribute("role", "img");
    scale.setAttribute("aria-label", `Échelle : ${text}`.replace("Échelle", "Skala peta"));
    const window = document.createElement("span");
    window.className = "map-scale-window";
    const current = document.createElement("span");
    current.textContent = text;
    current.className = "map-scale-value";
    window.append(current);
    scale.replaceChildren(window);
    if (!previous || globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const old = document.createElement("span");
    old.textContent = previous;
    old.className = "map-scale-value";
    window.append(old);
    const timing = { duration: 300, easing: "cubic-bezier(.22,.8,.25,1)", fill: "both" };
    old.animate([{ transform: "translateY(0)", opacity: 1 }, { transform: "translateY(-110%)", opacity: 0 }], timing)
      .finished.then(() => old.remove()).catch(() => {});
    current.animate([{ transform: "translateY(110%)", opacity: 0 }, { transform: "translateY(0)", opacity: 1 }], timing);
  },
});

export default AnimatedMapScale;
