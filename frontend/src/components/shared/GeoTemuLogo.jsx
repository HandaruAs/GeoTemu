import symbol from "../../assets/brand/geotemu-symbol.svg";
import wordmark from "../../assets/brand/geotemu-wordmark.svg";
import "./GeoTemuLogo.css";

export default function GeoTemuLogo({ symbolOnly = false }) {
  return (
    <span className="geotemu-logo" role="img" aria-label="GeoTemu">
      <img className="geotemu-logo-symbol" src={symbol} alt="" width="38" height="38" />
      {!symbolOnly && <img className="geotemu-logo-wordmark" src={wordmark} alt="" width="112" height="25" />}
    </span>
  );
}
