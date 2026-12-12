"""Lapisan bahaya untuk paparan rute, dibaca dari artefak di luar repositori."""

import json
import math
import os
from pathlib import Path

from shapely import contains_xy, prepare
from shapely.geometry import shape

EARTH_RADIUS_M = 6371008.8
STEP_M = 25.0

# Titik kawah mengikuti laporan aktivitas MAGMA, dalam urutan [lintang, bujur].
CRATERS = {"semeru": (-8.108, 112.92)}

# Berkas di dalam GEOTEMU_HAZARD_DIR. Koordinat artefak GeoJSON: [bujur, lintang].
LAYERS = {
    "semeru": {
        "awan-panas": {"file": "semeru-apg-ml-v2.geojson", "name": "Awan panas"},
        "lahar": {"file": "koridor-lahar-semeru.geojson", "name": "Lahar"},
    },
}


def distance_m(a, b):
    """Jarak lingkar besar antara dua titik [lintang, bujur] dalam meter."""
    lat1, lat2 = math.radians(a[0]), math.radians(b[0])
    delta = math.radians(b[1] - a[1])
    h = math.sin((lat2 - lat1) / 2) ** 2 + math.cos(lat1) * math.cos(lat2) * math.sin(delta / 2) ** 2
    return 2 * EARTH_RADIUS_M * math.asin(math.sqrt(h))


def sample(coordinates):
    """Titik di sepanjang rute [lintang, bujur] dengan jarak paling banyak STEP_M."""
    points = [tuple(coordinates[0])]
    for previous, current in zip(coordinates, coordinates[1:]):
        steps = max(1, int(distance_m(previous, current) // STEP_M))
        for step in range(1, steps + 1):
            fraction = step / steps
            points.append((
                previous[0] + (current[0] - previous[0]) * fraction,
                previous[1] + (current[1] - previous[1]) * fraction,
            ))
    return points


def load(area, hazard):
    """Kembalikan (geometri, properti), atau None bila artefaknya tidak tersedia."""
    spec = LAYERS.get(area, {}).get(hazard)
    root = os.environ.get("GEOTEMU_HAZARD_DIR")
    if spec is None or not root:
        return None
    path = Path(root) / spec["file"]
    if not path.is_file():
        return None
    features = json.loads(path.read_text(encoding="utf-8")).get("features") or []
    if len(features) != 1:
        raise ValueError(f"{path.name} harus berisi tepat satu fitur.")
    geometry = shape(features[0]["geometry"])
    prepare(geometry)
    properties = dict(features[0].get("properties") or {})
    properties.update({"area": area, "hazard_key": hazard, "hazard": spec["name"]})
    return geometry, properties


def covered_length(geometry, points):
    lengths = [distance_m(a, b) for a, b in zip(points, points[1:])]
    inside = contains_xy(geometry, [p[1] for p in points], [p[0] for p in points])
    return sum(length for length, flag in zip(lengths, inside[1:]) if flag)


def route_exposure(area, coordinates):
    """Paparan satu rute [lintang, bujur] terhadap setiap lapisan bahaya yang tersedia."""
    points = sample(coordinates)
    total = sum(distance_m(a, b) for a, b in zip(points, points[1:]))
    crater = CRATERS.get(area)
    layers, missing = [], []
    for hazard in LAYERS.get(area, {}):
        loaded = load(area, hazard)
        if loaded is None:
            missing.append(hazard)
            continue
        geometry, properties = loaded
        covered = covered_length(geometry, points)
        layers.append({
            "hazard": properties["hazard"],
            "hazard_key": hazard,
            "inside_m": round(covered),
            "inside_share": round(covered / total, 4) if total else 0.0,
            "properties": properties,
        })
    return {
        "area": area,
        "length_m": round(total),
        "nearest_crater_m": round(min(distance_m(p, crater) for p in points)) if crater else None,
        "layers": layers,
        "missing": missing,
    }