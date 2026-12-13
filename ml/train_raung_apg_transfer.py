"""Train on Semeru deposit outlines and run a conditional scenario on Raung terrain."""

import argparse
import json
from pathlib import Path

import numpy as np
from joblib import dump
from pyproj import Transformer
import rasterio
from rasterio.enums import Resampling
from rasterio.features import rasterize, shapes
from rasterio.vrt import WarpedVRT
from scipy.ndimage import uniform_filter
from shapely import make_valid, set_precision, transform, union_all
from shapely.geometry import mapping, shape
from sklearn.model_selection import LeaveOneOut

from terrain_semeru import CRATER, DEMNAS, drainage
from train_semeru_apg import CELL_SIZE_M, SCORE_THRESHOLD, compare, fit_model

RAUNG = (114.042, -8.125)
ASSUMED_REACH_KM = 4


def terrain(dem, crs, center, bounds):
    west, south, east, north = bounds
    width = int((east - west) // CELL_SIZE_M)
    height = int((north - south) // CELL_SIZE_M)
    grid = rasterio.transform.from_origin(west, north, CELL_SIZE_M, CELL_SIZE_M)
    with rasterio.open(dem) as source, WarpedVRT(source, crs=crs, transform=grid, width=width,
            height=height, resampling=Resampling.average, dtype="float32", nodata=np.nan) as vrt:
        elevation = vrt.read(1)
    if not np.isfinite(elevation).all():
        raise ValueError(f"DEM tidak lengkap di area latihan: {dem}")
    dy, dx = np.gradient(elevation, CELL_SIZE_M)
    _, drainage_cells = drainage(elevation, CELL_SIZE_M, CELL_SIZE_M)
    relief = elevation - uniform_filter(elevation, size=7, mode="nearest")
    slope = np.degrees(np.arctan(np.hypot(dx, dy)))
    x, y = Transformer.from_crs(4326, crs, always_xy=True).transform(*center)
    rows, cols = np.indices(elevation.shape)
    distance = np.hypot(west + (cols + 0.5) * CELL_SIZE_M - x,
                        north - (rows + 0.5) * CELL_SIZE_M - y).ravel() / 1000
    return np.column_stack((relief.ravel(), slope.ravel(), np.log1p(drainage_cells / 100))), distance, grid, elevation.shape


def main(semeru_dem, labels_path, raung_dem, output):
    labels = json.loads(labels_path.read_text(encoding="utf-8"))
    events = labels["features"]
    dates = [event["properties"]["event_date_wib"] for event in events]
    static, distance, grid, dimensions = terrain(semeru_dem, 32749, CRATER, labels["analysis_bounds_utm49s"])
    projection = Transformer.from_crs(4326, 32749, always_xy=True)
    masks = []
    features = []
    for event in events:
        polygon = transform(shape(event["geometry"]), projection.transform, interleaved=False)
        raster = rasterize([(polygon, 1)], out_shape=dimensions, transform=grid, dtype="uint8")
        masks.append(raster.ravel().astype(bool))
        features.append(np.column_stack((static, distance / event["properties"]["reported_runout_km"])))
    folds = []
    for train, test in LeaveOneOut().split(events):
        index = test[0]
        scores = fit_model(features, masks, train).predict_proba(features[index])[:, 1]
        folds.append({"event": dates[index], **compare(scores >= SCORE_THRESHOLD, masks[index])})
    model = fit_model(features, masks, range(len(events)))

    x, y = Transformer.from_crs(4326, 32750, always_xy=True).transform(*RAUNG)
    static, distance, grid, dimensions = terrain(raung_dem, 32750, RAUNG, (x-7700, y-7700, x+7700, y+7700))
    scores = model.predict_proba(np.column_stack((static, distance / ASSUMED_REACH_KM)))[:, 1]
    selected = ((scores >= SCORE_THRESHOLD) & (distance <= ASSUMED_REACH_KM)).reshape(dimensions)
    polygons = [make_valid(shape(geom)) for geom, _ in shapes(selected.astype("uint8"), mask=selected, transform=grid)]
    area = union_all(polygons)
    if area.is_empty or not area.is_valid:
        raise ValueError("Model transfer tidak menghasilkan poligon yang valid.")
    properties = {
        "volcano_code": "RAU", "method": "experimental_transfer_learning",
        "given_runout_km": ASSUMED_REACH_KM, "area_km2": round(area.area / 1e6, 2),
        "training_events_semeru": dates, "validated_on_raung": False, "terrain_source": DEMNAS,
        "mean_iou_semeru": round(float(np.mean([fold["iou"] for fold in folds])), 4),
        "scenario_basis": "Jangkauan 4 km adalah asumsi skenario, bukan pengamatan atau pembatasan resmi.",
    }
    to_geo = Transformer.from_crs(32750, 4326, always_xy=True).transform
    geographic = transform(area.simplify(20), to_geo, interleaved=False)
    feature = {"type": "Feature", "properties": properties,
               "geometry": mapping(set_precision(geographic, 0.000001))}
    output.mkdir(parents=True, exist_ok=True)
    dump(model, output / "model-transfer-apg-raung.joblib", compress=3)
    (output / "skenario-apg-raung.geojson").write_text(json.dumps(feature, ensure_ascii=False), encoding="utf-8")
    report = {"scenario": properties, "holdout_semeru": folds}
    (output / "evaluasi-transfer-apg.json").write_text(json.dumps(report, indent=2, ensure_ascii=False), encoding="utf-8")
    print(json.dumps(report, ensure_ascii=False))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("semeru_dem", "labels_path", "raung_dem", "output"):
        parser.add_argument(name, type=Path)
    main(**vars(parser.parse_args()))
