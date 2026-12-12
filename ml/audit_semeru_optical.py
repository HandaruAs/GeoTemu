"""Compare Sentinel-2 scenes around a reported Semeru APG event."""

import argparse
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timedelta, timezone
import json
from pathlib import Path
from urllib.parse import urlencode, urlparse
from urllib.request import urlopen

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np
from pyproj import Transformer
import rasterio
from rasterio.enums import Resampling
from rasterio.transform import array_bounds, from_origin
from rasterio.vrt import WarpedVRT
from scipy.ndimage import binary_dilation

from terrain_semeru import CRATER


STAC = "https://earth-search.aws.element84.com/v1"
COLLECTION = "sentinel-2-c1-l2a"
TILE = "T49MGM"
CRS = "EPSG:32749"
WIB = timezone(timedelta(hours=7))
RESOLUTION = 20
BANDS = ("red", "green", "blue", "nir", "swir22", "scl")
VALID_CLASSES = (4, 5, 6)
SCENE_HOST = "e84-earth-search-sentinel-data.s3.us-west-2.amazonaws.com"


def find_item(day):
    area = [112.905, -8.157, 112.98, -8.093]
    query = urlencode({"collections": COLLECTION, "bbox": ",".join(map(str, area)),
                       "datetime": f"{day}T00:00:00Z/{day}T16:59:59Z", "limit": 100})
    with urlopen(f"{STAC}/search?{query}", timeout=20) as response:
        result = json.load(response)
    exact = [item for item in result["features"] if TILE in item["id"].split("_")]
    if len(exact) != 1:
        raise ValueError(f"Tile {TILE} pada {day} memiliki {len(exact)} hasil.")
    return exact[0]


def clip_scenes(item, grid, dimensions, out):
    def read_band(key):
        asset = item["assets"][key]
        url = urlparse(asset["href"])
        if url.scheme != "https" or url.netloc != SCENE_HOST or not url.path.endswith(".tif"):
            raise ValueError(f"Aset {key} memakai alamat di luar sumber COG yang ditentukan.")
        height, width = dimensions
        resampling = Resampling.nearest if key == "scl" else Resampling.average
        with rasterio.Env(GDAL_DISABLE_READDIR_ON_OPEN="EMPTY_DIR", GDAL_HTTP_TIMEOUT="15",
                          GDAL_HTTP_MAX_RETRY="1", CPL_VSIL_CURL_ALLOWED_EXTENSIONS=".tif"):
            with rasterio.open(asset["href"]) as source:
                with WarpedVRT(source, crs=CRS, transform=grid, width=width, height=height,
                               resampling=resampling, dtype="float32", nodata=np.nan) as clipped:
                    pixels = clipped.read(1)
        spec = asset["raster:bands"][0]
        return pixels * spec.get("scale", 1) + spec.get("offset", 0)

    file = out / f"{item['id']}.tif"
    if file.exists():
        with rasterio.open(file) as scene:
            if scene.crs.to_string() == CRS and scene.transform == grid and scene.shape == dimensions and scene.descriptions == BANDS:
                return scene.read()
    with ThreadPoolExecutor(max_workers=4) as pool:
        data = np.stack(list(pool.map(read_band, BANDS)))
    temporary = file.with_suffix(".part.tif")
    with rasterio.open(temporary, "w", driver="GTiff", height=dimensions[0], width=dimensions[1],
                       count=len(BANDS), dtype="float32", crs=CRS, transform=grid,
                       nodata=np.nan, compress="deflate") as scene:
        scene.write(data)
        scene.descriptions = BANDS
        scene.update_tags(stac_id=item["id"], acquired_utc=item["properties"]["datetime"])
    temporary.replace(file)
    return data


def quality_mask(scene):
    unclear = ~np.isin(scene[5], VALID_CLASSES) | ~np.isfinite(scene[:5]).all(axis=0)
    return ~binary_dilation(unclear, iterations=2)


def nbr(scene):
    nir, swir = scene[3:5]
    valid = (nir >= 0) & (swir >= 0) & (nir + swir > 0.02)
    return np.divide(nir - swir, nir + swir, out=np.full_like(nir, np.nan), where=valid)


def plot(before, after, before_time, after_time, delta, masks, corridor, grid, center, event, output):
    west, south, east, north = array_bounds(*corridor.shape, grid)
    extent = [west, east, south, north]
    figure, axes = plt.subplots(1, 3, figsize=(13, 5.6))
    figure.subplots_adjust(left=0.025, right=0.985, top=0.83, bottom=0.2, wspace=0.11)
    figure.suptitle(f"Semeru · Pemeriksaan citra awan panas {event:%d/%m/%Y}",
                    weight="bold", fontsize=16, y=0.96)
    for panel, image, label in zip(axes[:2], (before, after), (before_time, after_time)):
        rgb = np.clip(np.nan_to_num(image[:3].transpose(1, 2, 0)) / 0.28, 0, 1) ** 0.8
        panel.imshow(rgb, extent=extent)
        panel.set_title(label.strftime("%d/%m/%Y · %H.%M WIB"))
    cmap = plt.get_cmap("BrBG").with_extremes(bad="#d8dbe0")
    change = axes[2].imshow(np.where(masks, delta, np.nan), extent=extent, cmap=cmap, vmin=-0.4, vmax=0.4)
    axes[2].set_title("Perubahan NBR · sesudah − sebelum")
    color_axis = axes[2].inset_axes([0, -0.105, 1, 0.045])
    figure.colorbar(change, cax=color_axis, orientation="horizontal",
                    label="Abu-abu: piksel tidak lolos pemeriksaan citra")
    for panel in axes:
        panel.contour(corridor, levels=[0.5], colors="#203b77" if panel is axes[2] else "#ffffff",
                      linestyles="dashed", linewidths=1, extent=extent, origin="upper")
        panel.scatter(*center, marker="^", s=33, color="#ff941b", edgecolors="#182139", linewidths=0.7)
        panel.plot([west + 300, west + 1300], [south + 350, south + 350], color="#101c2c", lw=3)
        panel.text(west + 800, south + 435, "1 km", color="#101c2c", ha="center", fontsize=8,
                   bbox={"facecolor": "white", "edgecolor": "none", "pad": 1.5})
        panel.set_axis_off()
    figure.text(0.5, 0.04, "Garis putus-putus menunjukkan area pemeriksaan. Perubahan spektral belum menunjukkan jenis endapan.",
                ha="center", fontsize=9)
    figure.savefig(output, dpi=160)
    plt.close(figure)


def main(days, event_time, runout_km, output):
    event = datetime.fromisoformat(event_time)
    event = event.replace(tzinfo=WIB) if event.tzinfo is None else event.astimezone(WIB)
    output.mkdir(parents=True, exist_ok=True)
    x, y = Transformer.from_crs(4326, CRS, always_xy=True).transform(*CRATER)
    x0, y0 = int(x // RESOLUTION) * RESOLUTION, int(y // RESOLUTION) * RESOLUTION
    grid = from_origin(x0 - 1300, y0 + 1200, RESOLUTION, RESOLUTION)
    outer_m = max(4250, runout_km * 1000 + 500)
    terminal_start_m = max(250, runout_km * 1000 - 1000)
    extra_cells = int(np.ceil(max(0, outer_m - 5000) / RESOLUTION))
    dimensions = (335 + extra_cells, 315 + extra_cells)
    rows, cols = np.indices(dimensions)
    dx = grid.c + (cols + 0.5) * RESOLUTION - x
    dy = grid.f - (rows + 0.5) * RESOLUTION - y
    direction = np.degrees(np.arctan2(dx, dy)) % 360
    distance = np.hypot(dx, dy)
    corridor = (direction >= 90) & (direction <= 175) & (distance >= 250) & (distance <= outer_m)
    terminal = corridor & (distance >= terminal_start_m)

    with ThreadPoolExecutor(max_workers=4) as pool:
        items = list(pool.map(find_item, days))
    scenes = []
    for item in items:
        time = datetime.fromisoformat(item["properties"]["datetime"]).astimezone(WIB)
        scene = clip_scenes(item, grid, dimensions, output)
        usable = quality_mask(scene)
        scenes.append((time, scene, usable, item))
        print(item["id"], time.isoformat(), "usable pct", round(100 * usable[corridor].mean(), 1), flush=True)
    ordered = sorted(scenes, key=lambda entry: entry[0])
    earlier = [entry for entry in ordered if entry[0] < event]
    later = [entry for entry in ordered if entry[0] > event]
    if not earlier or not later:
        raise ValueError("Butuh citra sebelum dan sesudah waktu kejadian.")
    pair_stats = []
    event_pairs = []
    for index, one in enumerate(ordered[:-1]):
        for two in ordered[index + 1:]:
            delta = nbr(two[1]) - nbr(one[1])
            usable = one[2] & two[2] & np.isfinite(delta)
            clean = delta[usable & corridor]
            statistics = {
                "before": one[3]["id"], "after": two[3]["id"],
                "pair_usable_pct": round(100 * usable[corridor].mean(), 2),
                "terminal_usable_pct": round(100 * usable[terminal].mean(), 2),
                "median_delta_nbr": round(float(np.median(clean)), 4) if clean.size else None,
                "p10_delta_nbr": round(float(np.quantile(clean, 0.1)), 4) if clean.size else None,
            }
            pair_stats.append(statistics)
            if one[0] < event < two[0]:
                event_pairs.append((statistics, one, two))

    selected, one, two = max(event_pairs, key=lambda entry: (entry[0]["pair_usable_pct"], entry[1][0] - entry[2][0]))
    delta = nbr(two[1]) - nbr(one[1])
    valid = one[2] & two[2] & np.isfinite(delta)
    path = output / f"perbandingan-sentinel-{event.date()}.png"
    plot(one[1], two[1], one[0], two[0], delta, valid, corridor, grid, (x, y), event, path)
    profile = {"driver": "GTiff", "height": dimensions[0], "width": dimensions[1], "count": 1,
               "dtype": "float32", "crs": CRS, "transform": grid, "nodata": np.nan, "compress": "deflate"}
    with rasterio.open(output / f"perubahan-nbr-{event.date()}.tif", "w", **profile) as dataset:
        dataset.write(np.where(valid, delta, np.nan).astype("float32"), 1)
        dataset.update_tags(before=one[3]["id"], after=two[3]["id"], interpretation="spectral_change_only")
    report = {
        "event_time_wib": event.isoformat(),
        "tile": TILE,
        "cell_m": RESOLUTION,
        "north_reference": "UTM grid north",
        "reported_runout_km": runout_km,
        "review_corridor": {"azimuth_degrees": [90, 175], "distance_m": [250, outer_m],
                            "terminal_distance_m": [terminal_start_m, outer_m]},
        "mask": {"valid_scl_classes": VALID_CLASSES, "additional_dilation_cells": 2},
        "scenes": [{"id": item["id"], "acquired_wib": time.isoformat(),
                    "stac": f"{STAC}/collections/{COLLECTION}/items/{item['id']}",
                    "usable_in_corridor_pct": round(100 * usable[corridor].mean(), 2)}
                   for time, _, usable, item in ordered],
        "comparisons": pair_stats,
        "displayed_pair": selected,
        "output_scope": "spectral_change_review", "usable_as_training_label": False,
    }
    (output / f"audit-sentinel-{event.date()}.json").write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    print(json.dumps(pair_stats, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("event_time_wib", help="Local event datetime, for example YYYY-MM-DDTHH:MM")
    parser.add_argument("output", type=Path)
    parser.add_argument("days", nargs="+", help="Sentinel-2 acquisition dates, YYYY-MM-DD")
    parser.add_argument("--runout-km", type=float, required=True, help="Reported distance in kilometers")
    args = parser.parse_args()
    if not np.isfinite(args.runout_km) or args.runout_km <= 0:
        parser.error("--runout-km must be positive and finite.")
    main(args.days, args.event_time_wib, args.runout_km, args.output)
