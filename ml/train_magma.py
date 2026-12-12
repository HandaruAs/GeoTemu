"""Study whether recent MAGMA notices predict another notice within seven days."""

import argparse
import json
from collections import Counter
from datetime import date, timedelta
from pathlib import Path

from sklearn.linear_model import LogisticRegression
from sklearn.metrics import brier_score_loss
from sklearn.pipeline import make_pipeline
from sklearn.preprocessing import StandardScaler

from collect_magma import save

HORIZON = 7
WINDOWS = (1, 7, 14)
CODES = {"raung": "RAU", "semeru": "SMR"}


def archive_days(directory, code, start, end):
    def read(page):
        path = directory / f"{code}_{start}_{end}_{page:04}.json"
        return json.loads(path.read_text(encoding="utf-8"))

    first = read(1)
    entries = {}
    for index in range(1, max(1, first["last_page"]) + 1):
        page = first if index == 1 else read(index)
        for event in page["events"]:
            day = date.fromisoformat(event["day"])
            if start <= day <= end:
                entries[event["id"]] = day
    if len(entries) != first["total"]:
        raise ValueError(f"Arsip {code} belum lengkap atau memiliki ID ganda.")
    return Counter(entries.values())


def features(daily, day):
    return [
        sum(daily[day - timedelta(days=offset)] for offset in range(window))
        for window in WINDOWS
    ]


def labeled_rows(daily, start, end):
    for offset in range(max(WINDOWS) - 1, (end - start).days - HORIZON + 1):
        day = start + timedelta(days=offset)
        observed = any(daily[day + timedelta(days=lead)] for lead in range(1, HORIZON + 1))
        yield day, features(daily, day), int(observed)


def train(directory, start, end, split=None):
    windows = [(start, end)] if split is None else [(start, split), (split + timedelta(days=1), end)]
    catalogs = {
        area: sum((archive_days(directory, code, first, last) for first, last in windows), Counter())
        for area, code in CODES.items()
    }
    rows = [row for catalog in catalogs.values() for row in labeled_rows(catalog, start, end)]
    cutoff = start + timedelta(days=int((end - start).days * 0.8))
    early = [(x, y) for day, x, y in rows if day + timedelta(days=HORIZON) < cutoff]
    later = [(x, y) for day, x, y in rows if day >= cutoff]
    if not early or not later or len({y for _, y in early}) < 2:
        raise ValueError("Arsip belum cukup untuk pelatihan dan pengujian berdasarkan waktu.")
    x_train, y_train = zip(*early)
    x_test, y_test = zip(*later)
    model = make_pipeline(StandardScaler(), LogisticRegression())
    model.fit(x_train, y_train)
    test_scores = model.predict_proba(x_test)[:, 1]
    metrics = {
        "test_from": cutoff.isoformat(),
        "train_samples": len(early),
        "test_samples": len(later),
        "brier": round(float(brier_score_loss(y_test, test_scores)), 4),
        "baseline_brier": round(float(brier_score_loss(y_test, [sum(y_train) / len(y_train)] * len(later))), 4),
        "persistence_brier": round(float(brier_score_loss(y_test, [int(x[1] > 0) for x in x_test])), 4),
        "test_positive": sum(y_test),
    }

    # After evaluation, fit the delivered model with all available labeled rows.
    model.fit([x for _, x, _ in rows], [y for _, _, y in rows])
    return {
        "start": start.isoformat(),
        "as_of": end.isoformat(),
        "through": (end + timedelta(days=HORIZON)).isoformat(),
        "horizon_days": HORIZON,
        "samples": len(rows),
        "metrics": metrics,
        "areas": {
            area: {
                "archive_records": sum(daily.values()),
                "score": round(float(model.predict_proba([features(daily, end)])[0, 1]), 3),
            }
            for area, daily in catalogs.items()
        },
    }


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("start", type=date.fromisoformat)
    parser.add_argument("end", type=date.fromisoformat)
    parser.add_argument("directory", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--split", type=date.fromisoformat)
    args = parser.parse_args()
    artifact = train(args.directory, args.start, args.end, args.split)
    save(args.output, artifact)
    print(json.dumps(artifact), flush=True)
