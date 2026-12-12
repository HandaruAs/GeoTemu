"""Fit a Semeru deposit-extent model conditioned on a supplied runout distance."""

import argparse
import csv
import json
from pathlib import Path

from joblib import dump, load
import numpy as np
from pyproj import Transformer
import rasterio
from rasterio.enums import Resampling
from rasterio.features import rasterize, shapes
from rasterio.transform import from_origin
from rasterio.vrt import WarpedVRT
from scipy.ndimage import gaussian_filter, uniform_filter
from shapely import transform, union_all
from shapely.geometry import mapping, shape
from sklearn.ensemble import HistGradientBoostingClassifier
from sklearn.model_selection import LeaveOneOut

from terrain_semeru import CRATER, DEMNAS


CELL_SIZE_M = 100
CRS = "EPSG:32749"
SCORE_THRESHOLD = 0.5
HISTORY_SIGMA_M = 100
HISTORY_WEIGHT = 0.5
FEATURE_NAMES = (
    "along_southeast_km", "across_southeast_km", "elevation_m",
    "local_relief_m", "slope_deg", "log_drainage_area", "relative_distance",
)


def read_terrain(directory, bounds):
    left, bottom, right, top = bounds
    width = int((right - left) // CELL_SIZE_M)
    height = int((top - bottom) // CELL_SIZE_M)
    grid = from_origin(left, top, CELL_SIZE_M, CELL_SIZE_M)
    rasters = []
    for filename in ("DEMNAS-Semeru.tif", "kemiringan-derajat.tif", "akumulasi-drainase-km2.tif"):
        with rasterio.open(directory / filename) as source:
            with WarpedVRT(source, crs=CRS, transform=grid, width=width, height=height,
                           resampling=Resampling.average, dtype="float32", nodata=np.nan) as vrt:
                rasters.append(vrt.read(1))
    elevation, slope, drainage = rasters
    if not all(np.isfinite(raster).all() for raster in rasters):
        raise ValueError("Grid latihan memuat medan yang kosong.")

    rows, cols = np.indices((height, width), dtype=np.float32)
    origin_x, origin_y = Transformer.from_crs(4326, CRS, always_xy=True).transform(*CRATER)
    east_km = (left - origin_x + (cols + 0.5) * CELL_SIZE_M) / 1000
    north_km = (top - origin_y - (rows + 0.5) * CELL_SIZE_M) / 1000
    along = (east_km - north_km) / np.sqrt(2)
    across = (east_km + north_km) / np.sqrt(2)
    relief = elevation - uniform_filter(elevation, size=7, mode="nearest")
    static_features = np.column_stack([r.ravel() for r in (along, across, elevation, relief, slope, np.log1p(drainage))])
    return static_features, np.hypot(east_km, north_km).ravel(), (height, width), grid


def scenario_features(static_features, distance_km, runout_km):
    return np.column_stack((static_features, distance_km / runout_km))


def fit_model(features, masks, indices):
    # Weight each historical event equally while retaining more weight for the background.
    weights = []
    for index in indices:
        mask = masks[index]
        positive_fraction = mask.mean()
        weights.append(np.where(mask, 0.3 / positive_fraction, 0.7 / (1 - positive_fraction)))
    model = HistGradientBoostingClassifier(
        max_iter=95, max_leaf_nodes=9, min_samples_leaf=45, l2_regularization=2,
        early_stopping=False, random_state=48,
    )
    model.fit(np.concatenate([features[index] for index in indices]),
              np.concatenate([masks[index] for index in indices]), sample_weight=np.concatenate(weights))
    return model


def compare(predicted, target):
    overlap = np.count_nonzero(predicted & target)
    return {
        "iou": round(overlap / np.count_nonzero(predicted | target), 4),
        "recall": round(overlap / np.count_nonzero(target), 4),
        "predicted_area_km2": round(np.count_nonzero(predicted) * CELL_SIZE_M ** 2 / 1e6, 2),
    }


def historical_prior(reference, grid_shape):
    return gaussian_filter(reference.reshape(grid_shape).astype(np.float32),
                           sigma=HISTORY_SIGMA_M / CELL_SIZE_M, mode="constant").ravel()


def blend_scores(scores, prior, history_weight=HISTORY_WEIGHT):
    if prior is None:
        return scores
    return (1 - history_weight) * scores + history_weight * prior


def main(terrain_dir, labels_file, magma_file, scenario_date, output, use_historical_prior=False):
    labels = json.loads(labels_file.read_text(encoding="utf-8"))
    events = labels["features"]
    dates = [feature["properties"]["event_date_wib"] for feature in events]
    if len(set(dates)) != len(events) or len(events) < 3:
        raise ValueError("Diperlukan minimal tiga kejadian yang berbeda untuk pengujian ini.")
    with magma_file.open(encoding="utf-8-sig", newline="") as stream:
        matches = [row for row in csv.DictReader(stream)
                   if row["volcano_code"] == "SMR" and row["event_date_wib"] == scenario_date]
    if len(matches) != 1:
        raise ValueError("Tanggal skenario harus cocok dengan satu baris laporan Semeru.")
    scenario = matches[0]
    scenario_runout = float(scenario["runout_km"])
    runouts = [float(feature["properties"]["reported_runout_km"]) for feature in events]
    if not min(runouts) <= scenario_runout <= max(runouts):
        raise ValueError(f"Jarak skenario harus berada pada rentang latihan {min(runouts):g}–{max(runouts):g} km.")

    static, distance, grid_shape, grid = read_terrain(terrain_dir, labels["analysis_bounds_utm49s"])
    to_grid = Transformer.from_crs(4326, CRS, always_xy=True)
    masks = []
    for event in events:
        polygon = transform(shape(event["geometry"]), to_grid.transform, interleaved=False)
        if not polygon.is_valid or polygon.geom_type not in ("Polygon", "MultiPolygon"):
            raise ValueError("Label endapan harus berupa poligon yang valid.")
        target = rasterize([(polygon, 1)], out_shape=grid_shape, transform=grid, dtype="uint8").ravel().astype(bool)
        if not target.any() or target.all():
            raise ValueError("Label endapan tidak dapat dibandingkan dalam cakupan grid.")
        masks.append(target)
    features = [scenario_features(static, distance, runout) for runout in runouts]

    method = "terrain_and_historical_prior" if use_historical_prior else "terrain"
    evaluations = []
    for train_indices, test_indices in LeaveOneOut().split(events):
        held_out = int(test_indices[0])
        fold_model = fit_model(features, masks, train_indices)
        reference = np.logical_or.reduce([masks[index] for index in train_indices])
        prior = historical_prior(reference, grid_shape) if use_historical_prior else None
        terrain_scores = fold_model.predict_proba(features[held_out])[:, 1]
        terrain_prediction = terrain_scores >= SCORE_THRESHOLD
        predicted = blend_scores(terrain_scores, prior) >= SCORE_THRESHOLD
        evaluations.append({
            "held_out_event": dates[held_out],
            "reported_runout_km": runouts[held_out],
            "mapped_area_km2": round(masks[held_out].sum() * CELL_SIZE_M ** 2 / 1e6, 2),
            "runout_outside_fold_training_range": not min(runouts[index] for index in train_indices) <= runouts[held_out] <= max(runouts[index] for index in train_indices),
            "model": compare(predicted, masks[held_out]),
            "terrain_model": compare(terrain_prediction, masks[held_out]),
            "baseline_union_of_other_events": compare(reference, masks[held_out]),
        })

    final_model = fit_model(features, masks, range(len(events)))
    prior = historical_prior(np.logical_or.reduce(masks), grid_shape) if use_historical_prior else None
    prior_config = {"weight": HISTORY_WEIGHT, "gaussian_sigma_m": HISTORY_SIGMA_M} if use_historical_prior else None
    output.mkdir(parents=True, exist_ok=True)
    model_file = output / "model-endapan-apg-semeru.joblib"
    dump({"model": final_model, "feature_names": FEATURE_NAMES, "training_events": dates,
          "runout_range_km": [min(runouts), max(runouts)], "score_threshold": SCORE_THRESHOLD,
          "grid_crs": CRS, "cell_size_m": CELL_SIZE_M, "grid_shape": grid_shape,
          "analysis_bounds_utm49s": labels["analysis_bounds_utm49s"], "method": method,
          "historical_prior": prior, "historical_prior_config": prior_config}, model_file, compress=3)

    # Reopen the saved model and exercise the same inference path a local caller uses.
    saved = load(model_file)
    scenario_input = scenario_features(static, distance, scenario_runout)
    terrain_scores = saved["model"].predict_proba(scenario_input)[:, 1]
    scores = blend_scores(terrain_scores, saved["historical_prior"],
                          (saved["historical_prior_config"] or {}).get("weight", 0))
    mask = (scores >= saved["score_threshold"]).reshape(grid_shape).astype("uint8")
    geometry = union_all([shape(record).buffer(0) for record, _ in shapes(mask, mask=mask.astype(bool), transform=grid)])
    if geometry.is_empty or not geometry.is_valid:
        raise ValueError("Inferensi belum menghasilkan batas yang valid.")
    to_wgs84 = Transformer.from_crs(CRS, 4326, always_xy=True)
    result = {"type": "FeatureCollection", "features": [{
        "type": "Feature", "geometry": mapping(transform(geometry, to_wgs84.transform, interleaved=False)),
        "properties": {"event_date_wib": scenario_date, "given_runout_km": scenario_runout,
                       "runout_source": scenario["source"], "training_events": dates,
                       "method": method,
                       "area_km2": round(geometry.area / 1e6, 2), "cell_size_m": CELL_SIZE_M,
                       "status": "experimental_conditional_deposit_extent",
                       "limitations": "Skenario endapan bersyarat pada jarak luncur yang dimasukkan. Belum divalidasi untuk kejadian skenario dan tidak untuk keputusan evakuasi."},
    }]}
    (output / f"skenario-endapan-{scenario_date}.geojson").write_text(json.dumps(result, ensure_ascii=False), encoding="utf-8")

    report = {
        "task": "conditional_deposit_extent", "volcano": "Semeru", "independent_events": len(events),
        "label_source": str(labels_file), "labels": [event["properties"] for event in events],
        "terrain_source": DEMNAS, "cell_size_m": CELL_SIZE_M, "cells_per_event": len(distance),
        "features": FEATURE_NAMES, "threshold": SCORE_THRESHOLD, "validation": "leave_one_event_out",
        "method": method, "historical_prior_config": prior_config,
        "mean_iou_model": round(np.mean([fold["model"]["iou"] for fold in evaluations]), 4),
        "mean_iou_terrain_model": round(np.mean([fold["terrain_model"]["iou"] for fold in evaluations]), 4),
        "mean_iou_baseline": round(np.mean([fold["baseline_union_of_other_events"]["iou"] for fold in evaluations]), 4),
        "mean_recall_model": round(np.mean([fold["model"]["recall"] for fold in evaluations]), 4),
        "mean_recall_terrain_model": round(np.mean([fold["terrain_model"]["recall"] for fold in evaluations]), 4),
        "mean_recall_baseline": round(np.mean([fold["baseline_union_of_other_events"]["recall"] for fold in evaluations]), 4),
        "folds": evaluations, "example": result["features"][0]["properties"],
        "limitations": ["Batas endapan hasil digitasi gambar terbitan. Sel di luar batas adalah latar menurut peta rujukan.",
                        "Evaluasi bersyarat pada jarak luncur yang sudah diketahui, dengan tiga kejadian dari gunung yang sama.",
                        "Skor klasifikasi belum dikalibrasi sebagai probabilitas bahaya."],
    }
    (output / "evaluasi-ml-apg-semeru.json").write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps({"training_events": dates, "mean_iou_model": report["mean_iou_model"],
                      "mean_iou_baseline": report["mean_iou_baseline"], "folds": evaluations,
                      "example": report["example"]}, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("terrain_dir", type=Path)
    parser.add_argument("labels", type=Path)
    parser.add_argument("magma_csv", type=Path)
    parser.add_argument("scenario_date")
    parser.add_argument("output", type=Path)
    parser.add_argument("--historical-prior", action="store_true", help="Blend terrain scores with past mapped deposits.")
    args = parser.parse_args()
    main(args.terrain_dir, args.labels, args.magma_csv, args.scenario_date, args.output, args.historical_prior)
