"""Build a Semeru lahar corridor from the DEMNAS drainage network."""

import argparse
import json
import math
from datetime import datetime, timezone
from pathlib import Path

import numpy as np
from pyproj import Transformer
from shapely import transform as reproject
from shapely.geometry import LineString, Point, mapping
from shapely.ops import unary_union

CRATER = (112.92, -8.108)
EARTH_RADIUS_M = 6371008.8
RUNOUT_SOURCE = (
    "https://vsi.esdm.go.id/press-release/"
    "penurunan-tingkat-aktivitas-gunungapi-semeru-jawa-timur-tanggal-29-november-2025"
)


def distance_m(a, b):
    lat1, lat2 = math.radians(a[1]), math.radians(b[1])
    delta = math.radians(b[0] - a[0])
    h = math.sin((lat2 - lat1) / 2) ** 2 + math.cos(lat1) * math.cos(lat2) * math.sin(delta / 2) ** 2
    return 2 * EARTH_RADIUS_M * math.asin(math.sqrt(h))


def reproject_geometry(geometry, transformer):
    return reproject(geometry, lambda coordinates: np.column_stack(
        transformer(coordinates[:, 0], coordinates[:, 1])
    ))


def boundary_point(inside, outside, runout_m):
    for _ in range(40):
        middle = ((inside[0] + outside[0]) / 2, (inside[1] + outside[1]) / 2)
        if distance_m(middle, CRATER) <= runout_m:
            inside = middle
        else:
            outside = middle
    return inside


def clip(coordinates, runout_m):
    if distance_m(coordinates[0], CRATER) > runout_m:
        return []
    kept = [coordinates[0]]
    for previous, current in zip(coordinates, coordinates[1:]):
        if distance_m(current, CRATER) <= runout_m:
            kept.append(current)
            continue
        kept.append(boundary_point(previous, current, runout_m))
        break
    return kept if len(kept) > 1 else []


def channels(features, seed_km, runout_km):
    starts = {tuple(f["geometry"]["coordinates"][0]): index for index, f in enumerate(features)}
    following = {
        index: starts[tuple(f["geometry"]["coordinates"][-1])]
        for index, f in enumerate(features)
        if tuple(f["geometry"]["coordinates"][-1]) in starts
    }
    seeds = [
        index for index, f in enumerate(features)
        if distance_m(f["geometry"]["coordinates"][0], CRATER) <= seed_km * 1000
    ]
    lines, seen = [], set()
    for seed in seeds:
        index = seed
        while index is not None and index not in seen:
            seen.add(index)
            kept = clip(features[index]["geometry"]["coordinates"], runout_km * 1000)
            if kept:
                lines.append(LineString(kept))
            index = following.get(index)
    return lines, len(seeds)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("drainage", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--metadata", type=Path)
    parser.add_argument("--check", type=Path)
    parser.add_argument("--seed-km", type=float, default=3.0)
    parser.add_argument("--runout-km", type=float, default=17.0)
    parser.add_argument("--buffer-m", type=float, default=150.0)
    args = parser.parse_args()

    features = json.loads(args.drainage.read_text(encoding="utf-8"))["features"]
    lines, seed_count = channels(features, args.seed_km, args.runout_km)
    if not lines:
        raise SystemExit("Tidak ada saluran yang berasal dari lereng atas.")

    to_utm = Transformer.from_crs(4326, 32749, always_xy=True).transform
    to_wgs = Transformer.from_crs(32749, 4326, always_xy=True).transform
    # Koordinat GeoJSON dalam derajat, jadi lebar buffer harus dihitung di UTM.
    corridor_utm = unary_union([
        reproject_geometry(line, to_utm).buffer(args.buffer_m) for line in lines
    ])
    corridor = reproject_geometry(corridor_utm, to_wgs)

    properties = {
        "hazard": "Lahar",
        "source": "DEMNAS BIG, diolah dengan terrain_semeru.py",
        "method": "saluran drainase dari lereng atas, dipotong pada jarak luncur, dibuffer",
        "seed_radius_km": args.seed_km,
        "runout_km": args.runout_km,
        "runout_source": RUNOUT_SOURCE,
        "buffer_m": args.buffer_m,
        "channels": len(lines),
        "area_km2": round(corridor_utm.area / 1e6, 3),
        "generated_at": datetime.now(timezone.utc).isoformat(),
        "limitations": (
            "Koridor diturunkan dari bentuk medan, bukan batas resmi KRB. "
            "Lebar koridor adalah asumsi. Tidak untuk keputusan evakuasi."
        ),
    }
    if args.metadata:
        properties["dem_sha256"] = json.loads(args.metadata.read_text(encoding="utf-8")).get("dem_sha256")

    args.output.write_text(json.dumps({
        "type": "FeatureCollection",
        "features": [{"type": "Feature", "properties": properties, "geometry": mapping(corridor)}],
    }), encoding="utf-8")

    report = {
        key: properties[key]
        for key in ("channels", "area_km2", "seed_radius_km", "runout_km", "buffer_m")
    }
    report["seed_channels"] = seed_count
    if args.check:
        points = json.loads(args.check.read_text(encoding="utf-8"))["points"]
        report["krb_points_mentioning_lahar"] = [
            {
                "lat": point["lat"],
                "lng": point["lng"],
                "zone": point["zone"],
                "distance_m": round(corridor_utm.distance(Point(to_utm(point["lng"], point["lat"])))),
            }
            for point in points
            if "lahar" in str(point.get("description", "")).casefold()
        ]
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    main()