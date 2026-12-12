"""Snapshot official MAGMA classifications at named map sampling points."""

import argparse
import json
import time
from datetime import datetime, timezone
from pathlib import Path
from urllib.parse import urlencode
from urllib.request import Request, urlopen

from collect_magma import save

BASE = "https://vsi.esdm.go.id/data/api/public/geohazard/my-location"
SAMPLES = {
    "raung": (
        (-8.125, 114.042), (-8.134, 114.04), (-8.113, 114.045),
        (-8.125, 113.98), (-8.128, 114.015), (-8.125, 113.942),
        (-8.095, 113.981), (-8.156, 113.982), (-8.178, 114.004),
        (-8.104, 114.015), (-8.138, 113.955), (-8.167, 113.957),
    ),
    "semeru": (
        (-8.091, 112.919), (-8.103, 112.901), (-8.130, 112.909),
        (-8.1077, 112.9223), (-8.119, 112.937), (-8.134, 112.952),
        (-8.148, 112.967), (-8.164, 112.982), (-8.179, 112.998),
        (-8.196, 113.013), (-8.21, 113.029), (-8.15, 112.938),
        (-8.147, 112.985), (-8.094, 112.945), (-8.12, 112.897),
    ),
}


def extract(area, lat, lng, data):
    volcano = data.get("volcano") or {}
    zone = volcano.get("indga")
    remark = volcano.get("remark")
    if str(volcano.get("namobj", "")).casefold() != area or zone not in (1, 2, 3) or not remark:
        return None
    return {"lat": lat, "lng": lng, "zone": zone, "description": remark}


def collect(directory):
    directory.mkdir(parents=True, exist_ok=True)
    next_request = 0.0
    for area, coordinates in SAMPLES.items():
        points = []
        for lat, lng in coordinates:
            time.sleep(max(0, next_request - time.monotonic()))
            query = urlencode({"lat": lat, "lng": lng})
            request = Request(f"{BASE}?{query}", headers={"Accept": "application/json"})
            with urlopen(request, timeout=15) as response:
                data = json.load(response)["data"]
            next_request = time.monotonic() + 3.2
            point = extract(area, lat, lng, data)
            if point is not None:
                points.append(point)
        save(directory / f"{area}.json", {
            "source": "MAGMA Indonesia · PVMBG",
            "checked_at": datetime.now(timezone.utc).isoformat(),
            "samples_checked": len(coordinates),
            "points": points,
        })
        print(f"{area}: {len(points)} dari {len(coordinates)} titik memiliki klasifikasi KRB", flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("directory", type=Path)
    collect(parser.parse_args().directory)
