"""Collect MAGMA special reports for a spatial-label audit."""

import argparse
import html
import json
import os
import re
import time
from pathlib import Path
from urllib.parse import urlencode, urlsplit
from urllib.request import Request, urlopen

from collect_magma import save

BASE = "https://vsi.esdm.go.id/data/api/v2/press-release"
VECTOR_EXTENSIONS = (".geojson", ".shp", ".gpkg", ".kml", ".kmz", ".gml")
DISTANCES = re.compile(
    r"\b(?:jarak luncur|meluncur sejauh|landaan|jarak jalar)[^.;]{0,120}"
    r"\d+(?:[.,]\d+)?\s*(?:meter|kilometer|km|m)\b",
    re.IGNORECASE,
)


def collect(token, directory):
    directory.mkdir(parents=True, exist_ok=True)
    next_request = 0.0

    def get(resource):
        nonlocal next_request
        time.sleep(max(0, next_request - time.monotonic()))
        headers = {"Accept": "application/json", "Authorization": f"Bearer {token}"}
        with urlopen(Request(BASE + resource, headers=headers), timeout=20) as response:
            data = json.load(response)
        next_request = time.monotonic() + 3.2
        return data

    reports = []
    page_number = 1
    while True:
        page = get("?" + urlencode({"volcode": "SMR", "page": page_number, "limit": 100}))
        for summary in page["data"]:
            route = summary["route"]
            if not re.fullmatch(r"[a-z0-9-]+", route):
                raise ValueError("Rute laporan MAGMA tidak valid.")
            path = directory / f"{route}.json"
            if not path.exists():
                detail = get("/" + route)["data"]
                narrative = " ".join(html.unescape(re.sub(r"<[^>]+>", " ", detail.get("content") or "")).split())
                attachments = [
                    {"name": attachment.get("name", ""), "caption": attachment.get("caption") or "",
                     "type": kind}
                    for kind in ("maps", "images", "documents")
                    for attachment in (detail.get(kind) or [])
                ]
                save(path, {
                    "report_url": detail["detail_url"],
                    "published_at": detail["date"],
                    "title": detail["title"],
                    "attachments": attachments,
                    "candidate_mentions": [
                        narrative[max(0, hit.start() - 170):hit.end() + 120]
                        for hit in DISTANCES.finditer(narrative)
                    ],
                })
            reports.append(json.loads(path.read_text(encoding="utf-8")))
        if page_number >= page["meta"]["last_page"]:
            break
        page_number += 1

    vectors = [
        {"report_url": report["report_url"], **attachment}
        for report in reports for attachment in report["attachments"]
        if urlsplit(attachment["name"]).path.casefold().endswith(VECTOR_EXTENSIONS)
    ]
    audit = {
        "api": BASE,
        "volcano": "SMR",
        "report_count": len(reports),
        "vector_attachment_candidates": vectors,
        "reports": reports,
    }
    save(directory / "audit-apg.json", audit)
    print(f"{len(reports)} laporan; {len(vectors)} kandidat lampiran vektor.", flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--token-file", type=Path, default=Path("../backend/.magma_token"))
    args = parser.parse_args()
    token = os.environ.get("MAGMA_TOKEN") or args.token_file.read_text(encoding="utf-8").strip()
    collect(token, args.output)
