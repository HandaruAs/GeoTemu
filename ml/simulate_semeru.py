"""Historical-footprint scenarios for Semeru. This is a geometric replay."""

import argparse
import json
import math
from io import BytesIO
from pathlib import Path
from zipfile import ZipFile

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.colors import LightSource
from matplotlib.path import Path as PlotPath
from matplotlib.patches import PathPatch
import numpy as np
from pyproj import CRS, Transformer
import rasterio
from rasterio.plot import plotting_extent
import shapefile
from shapely import get_parts, make_valid, orient_polygons, transform, union_all
from shapely.geometry import Point, box, mapping, shape

from terrain_semeru import CRATER

SOURCE = "https://sentinel-asia.org/EO/2021/article20211204ID.html"
FIELD_REPORT = "https://geologi.esdm.go.id/media-center/kepala-pvmbg-waspadai-awan-panas-erupsi-sekunder-dan-lahar"
MAGMA = "https://vsi.esdm.go.id/press-release/"
SCENARIOS = [
    (3.5, "18 Juli 2026", MAGMA + "kejadian-awan-panas-guguran-di-g-semeru-jawa-timur-18-juli-2026"),
    (4.5, "19 Juni 2026", MAGMA + "kejadian-awan-panas-guguran-di-g-semeru-jawa-timur"),
    (6, "14 Februari 2026", MAGMA + "kejadian-awan-panas-guguran-di-g-semeru-jawa-timur-periode-1-sampai-14-februari-2026"),
    (11, "Desember 2021", FIELD_REPORT),
    (13.8, "19 November 2025", MAGMA + "penurunan-tingkat-aktivitas-gunungapi-semeru-jawa-timur-tanggal-29-november-2025"),
]


def read_footprint(filename):
    with ZipFile(filename) as archive:
        members = [name for name in archive.namelist() if not name.startswith("__MACOSX/")]

        def read(extension):
            names = [name for name in members if name.endswith(extension)]
            if len(names) != 1:
                raise ValueError(f"Arsip harus memiliki satu file {extension}.")
            return archive.read(names[0])

        source_crs = CRS.from_wkt(read(".prj").decode("utf-8"))
        reader = shapefile.Reader(shp=BytesIO(read(".shp")), dbf=BytesIO(read(".dbf")))
        project = Transformer.from_crs(source_crs, 32749, always_xy=True)
        polygons = [
            transform(make_valid(shape(item.shape.__geo_interface__)), project.transform, interleaved=False)
            for item in reader.iterShapeRecords() if item.record["DN"] == 1
        ]
        if not polygons:
            raise ValueError("Arsip EOS-RS tidak memiliki poligon dengan DN=1.")
    return union_all(polygons)


def scenario_geometry(footprint, origin, km):
    reach = origin.buffer(km * 1000, quad_segs=96)
    # Use the southeast quadrant because the documented 2026 events ran that way.
    x, y = origin.x, origin.y
    sector = box(x, y - km * 1000, x + km * 1000, y)
    clipped = footprint.intersection(reach).intersection(sector)
    polygons = [part for part in get_parts(clipped) if part.geom_type == "Polygon" and part.area >= 625]
    if not polygons:
        raise ValueError(f"Skenario {km} km berada di luar jejak EOS-RS.")
    return union_all(polygons).simplify(10, preserve_topology=True)


def plot(dem, origin, scenarios, destination):
    with rasterio.open(dem) as ds:
        if ds.crs is None or ds.crs.to_epsg() != 32749:
            raise ValueError("DEM harus memakai EPSG:32749.")
        elevation = ds.read(1, masked=True)
        if np.any(elevation.mask) or not np.isfinite(elevation.data).all():
            raise ValueError("DEM mengandung data elevasi kosong.")
        shade = LightSource(azdeg=315, altdeg=45).hillshade(
            elevation.data, dx=ds.res[0], dy=ds.res[1])
        extent = plotting_extent(ds)

    fig, axes = plt.subplots(2, 2, figsize=(11, 10.5))
    fig.patch.set_facecolor("#f4f1e9")
    fig.subplots_adjust(top=0.85, bottom=0.12, left=0.06, right=0.96, wspace=0.1, hspace=0.21)
    fig.text(0.06, 0.951, "Skenario jangkauan awan panas Semeru", fontsize=23, weight="bold")
    fig.text(0.06, 0.915, "Jejak satelit EOS-RS 2021 dibatasi dengan empat jarak rujukan", fontsize=12, color="#4b5563")
    x, y = origin.x, origin.y
    panels = [scenario for scenario in scenarios if scenario[0] != 4.5]
    for ax, (km, date, _, polygon) in zip(axes.flat, panels):
        ax.imshow(shade, extent=extent, origin="upper", cmap="gray", vmin=0, vmax=1)
        reach = origin.buffer(km * 1000, quad_segs=96)
        ax.plot(*reach.exterior.xy, color="#213d63", linewidth=1, linestyle="--")
        for part in get_parts(orient_polygons(polygon)):
            rings = (part.exterior, *part.interiors)
            path = PlotPath.make_compound_path(*(PlotPath(np.asarray(ring.coords), closed=True) for ring in rings))
            ax.add_patch(PathPatch(path, facecolor="#ae210d", alpha=0.77, edgecolor="#ffbf63", linewidth=0.55))
        ax.scatter(x, y, s=42, c="#ffca65", edgecolors="#111827", zorder=3)
        ax.set_xlim(x - 2200, x + 13000)
        ax.set_ylim(y - 12000, y + 2200)
        distance = f"{km:g}".replace(".", ",")
        ax.set_title(f"{distance} km  ·  {date}", loc="left", fontsize=13, weight="bold")
        ax.set_xticks([])
        ax.set_yticks([])
        ax.plot([x + 6100, x + 8100], [y - 8700, y - 8700], color="#111827", linewidth=2)
        ax.text(x + 7100, y - 8500, "2 km", ha="center", fontsize=8, color="#111827")
    fig.text(0.06, 0.08, "Merah: potongan jejak satelit 2021  ·  Putus-putus: skala jarak dari sumber  ·  Kuning: titik sumber", fontsize=10)
    fig.text(0.06, 0.048, "Rekonstruksi visual untuk riset. Bentuk kejadian baru dapat berbeda. DEMNAS BIG · EOS-RS · MAGMA/PVMBG", fontsize=9, color="#4b5563")
    fig.savefig(destination, dpi=160)
    plt.close(fig)


def main(dem, archive, output):
    output.mkdir(parents=True, exist_ok=True)
    origin = Point(Transformer.from_crs(4326, 32749, always_xy=True).transform(*CRATER))
    to_wgs84 = Transformer.from_crs(32749, 4326, always_xy=True)
    footprint = read_footprint(archive)
    scenarios = [(km, date, source, scenario_geometry(footprint, origin, km)) for km, date, source in SCENARIOS]
    features = []
    for km, date, source, polygon in scenarios:
        if polygon.is_empty or not polygon.is_valid:
            raise ValueError("Poligon skenario tidak valid.")
        geometry = transform(polygon, to_wgs84.transform, interleaved=False)
        features.append({
            "type": "Feature",
            "properties": {"km": km, "referenceDate": date, "referenceUrl": source,
                           "shapeSource": SOURCE, "areaKm2": round(polygon.area / 1e6, 3)},
            "geometry": mapping(geometry),
        })
    payload = {"type": "FeatureCollection", "features": features}
    (output / "skenario-awan-panas-semeru.geojson").write_text(json.dumps(payload, separators=(",", ":")), encoding="utf-8")
    plot(dem, origin, scenarios, output / "skenario-awan-panas-semeru.png")
    print(json.dumps([feature["properties"] for feature in features], indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("dem", type=Path)
    parser.add_argument("archive", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    main(args.dem, args.archive, args.output)
