"""Terrain feature extraction for GeoTemu using a projected DEMNAS GeoTIFF."""

import argparse
import heapq
import json
import math
from hashlib import sha256
from pathlib import Path

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.collections import LineCollection
from matplotlib.colors import LightSource
import numpy as np
from pyproj import Transformer
import rasterio
from rasterio.plot import plotting_extent


DEMNAS = "https://geoservices.big.go.id/raster/rest/services/DEMNAS/DEM_Indonesia/ImageServer"
CRATER = (112.92, -8.108)  # Longitude, latitude in MAGMA's Semeru activity report.
NEIGHBORS = [(dr, dc) for dr in (-1, 0, 1) for dc in (-1, 0, 1) if dr or dc]


def drainage(surface, dx, dy):
    """Fill pits from the raster edge, then route to the steepest D8 neighbor."""
    height, width = surface.shape
    filled = surface.ravel().copy()
    flood_parent = np.full(filled.size, -1, dtype=np.int32)
    visited = np.zeros(surface.shape, dtype=bool)
    visited[[0, -1], :] = True
    visited[:, [0, -1]] = True
    queue = [(float(filled[index]), int(index)) for index in np.flatnonzero(visited)]
    heapq.heapify(queue)
    visited = visited.ravel()
    order = []
    while queue:
        elevation, index = heapq.heappop(queue)
        order.append(index)
        row, col = divmod(index, width)
        for dr, dc in NEIGHBORS:
            r, c = row + dr, col + dc
            if not (0 <= r < height and 0 <= c < width):
                continue
            other = r * width + c
            if not visited[other]:
                visited[other] = True
                filled[other] = max(elevation, filled[other])
                flood_parent[other] = index
                heapq.heappush(queue, (float(filled[other]), other))

    flooded = filled.reshape(surface.shape)
    downstream = flood_parent.reshape(surface.shape).copy()
    pixel_ids = np.arange(filled.size, dtype=np.int32).reshape(surface.shape)
    best = np.zeros((height - 2, width - 2), dtype=np.float32)
    interior = flooded[1:-1, 1:-1]
    for dr, dc in NEIGHBORS:
        neighbor = np.s_[1 + dr: height - 1 + dr, 1 + dc: width - 1 + dc]
        gradient = (interior - flooded[neighbor]) / math.hypot(dc * dx, dr * dy)
        better = gradient > best
        best[better] = gradient[better]
        downstream[1:-1, 1:-1][better] = pixel_ids[neighbor][better]

    downstream = downstream.ravel()
    rank = np.empty(filled.size, dtype=np.int32)
    rank[order] = np.arange(filled.size, dtype=np.int32)
    valid = downstream >= 0
    if not np.all(rank[downstream[valid]] < rank[valid]):
        raise ValueError("Arah drainase membentuk putaran.")
    count = np.ones(filled.size, dtype=np.int32)
    for index in reversed(order):
        other = downstream[index]
        if other >= 0:
            count[other] += count[index]
    if count[downstream < 0].sum() != filled.size:
        raise ValueError("Akumulasi drainase tidak konsisten.")
    return downstream, count


def stream_segments(downstream, count, threshold):
    in_stream = count >= threshold
    receiver = downstream.copy()
    valid = in_stream & (receiver >= 0)
    valid[valid] = in_stream[receiver[valid]]
    receiver[~valid] = -1
    indegree = np.bincount(receiver[valid], minlength=len(in_stream))
    for start in np.flatnonzero(valid & (indegree != 1)):
        path = [int(start)]
        while receiver[path[-1]] >= 0:
            path.append(int(receiver[path[-1]]))
            if indegree[path[-1]] != 1:
                break
        yield path


def export_terrain(dem, output, min_km2):
    output.mkdir(parents=True, exist_ok=True)
    with rasterio.open(dem) as ds:
        if ds.crs is None or ds.crs.to_epsg() != 32749:
            raise ValueError("Gunakan DEM dengan CRS WGS 84 / UTM 49S (EPSG:32749).")
        transform = ds.transform
        if transform.b or transform.d or transform.a <= 0 or transform.e >= 0:
            raise ValueError("Gunakan grid utara-atas tanpa rotasi.")
        data = ds.read(1, masked=True)
        if np.any(data.mask) or not np.isfinite(data.data).all():
            raise ValueError("DEM memiliki sel NoData di cakupan analisis.")
        surface = data.data.astype(np.float32)
        profile = ds.profile
        extent = plotting_extent(ds)
        bounds = list(ds.bounds)

    dx, dy = transform.a, abs(transform.e)
    pixel_area = dx * dy
    slope_y, slope_x = np.gradient(surface, dy, dx)
    slope = np.degrees(np.arctan(np.hypot(slope_x, slope_y)))
    downstream, count = drainage(surface, dx, dy)
    for filename, values in (
        ("kemiringan-derajat.tif", slope),
        ("akumulasi-drainase-km2.tif", (count.astype(np.float32) * pixel_area / 1e6).reshape(surface.shape)),
    ):
        with rasterio.open(output / filename, "w", **{
            **profile, "dtype": "float32", "nodata": None, "compress": "deflate",
        }) as dst:
            dst.write(values.astype(np.float32), 1)

    to_lonlat = Transformer.from_crs(32749, 4326, always_xy=True)
    to_grid = Transformer.from_crs(4326, 32749, always_xy=True)
    features, projected_segments = [], []
    for path in stream_segments(downstream, count, math.ceil(min_km2 * 1e6 / pixel_area)):
        rows, cols = np.divmod(path, surface.shape[1])
        xs, ys = transform * (cols + 0.5, rows + 0.5)
        lng, lat = to_lonlat.transform(xs, ys)
        if not np.all((112 < lng) & (lng < 114) & (-9 < lat) & (lat < -7)):
            raise ValueError("Koordinat GeoJSON berada di luar cakupan Semeru.")
        coords = [[round(float(x), 7), round(float(y), 7)] for x, y in zip(lng, lat)]
        features.append({
            "type": "Feature",
            "properties": {"area_hulu_km2": round(float(count[path[-1]] * pixel_area / 1e6), 3)},
            "geometry": {"type": "LineString", "coordinates": coords},
        })
        projected_segments.append(np.column_stack([xs, ys]))
    if not features:
        raise ValueError("Belum ada jalur yang memenuhi ambang luas hulu.")
    payload = {"type": "FeatureCollection", "features": features}
    (output / "jalur-lembah-semeru.geojson").write_text(json.dumps(payload), encoding="utf-8")

    fig, ax = plt.subplots(figsize=(9, 10), constrained_layout=True)
    hillshade = LightSource(azdeg=315, altdeg=40).hillshade(surface, dx=dx, dy=dy)
    ax.imshow(hillshade, extent=extent, origin="upper", cmap="gray", vmin=0, vmax=1)
    ax.add_collection(LineCollection(projected_segments, colors="#1ed2f5", linewidths=0.8, label="Jalur drainase turunan DEMNAS"))
    crater_x, crater_y = to_grid.transform(*CRATER)
    ax.scatter(crater_x, crater_y, s=65, c="#f08a38", edgecolors="white", label="Sumber erupsi Semeru · MAGMA")
    ax.set_title("Medan dan jalur drainase Semeru", loc="left", weight="bold", fontsize=20)
    ax.set_xlabel("Easting (m) · UTM 49S")
    ax.set_ylabel("Northing (m) · UTM 49S")
    ax.ticklabel_format(style="plain", useOffset=False)
    ax.legend(loc="lower right", framealpha=0.95)
    ax.text(0, -0.08, "Sumber elevasi: DEMNAS BIG. Jalur biru diturunkan dari bentuk medan.",
            transform=ax.transAxes, fontsize=9)
    fig.savefig(output / "peta-medan-semeru.png", dpi=160)
    plt.close(fig)

    summary = {
        "dem_source": DEMNAS,
        "dem_sha256": sha256(dem.read_bytes()).hexdigest(),
        "raster_crs": "EPSG:32749",
        "geojson_coordinate_order": "longitude, latitude (WGS 84)",
        "bounds_utm": bounds,
        "grid_shape": list(surface.shape),
        "pixel_m": [dx, dy],
        "elevation_m": [float(surface.min()), float(surface.max())],
        "slope_p95_degrees": round(float(np.percentile(slope, 95)), 2),
        "drainage_threshold_km2": min_km2,
        "stream_features": len(features),
        "method": "boundary priority flood, D8 direction and contributing area",
    }
    (output / "metadata-medan.json").write_text(json.dumps(summary, indent=2), encoding="utf-8")
    print(json.dumps(summary, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("dem", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--min-km2", type=float, default=0.8)
    args = parser.parse_args()
    if not math.isfinite(args.min_km2) or args.min_km2 <= 0:
        parser.error("--min-km2 harus positif")
    export_terrain(args.dem, args.output, args.min_km2)
