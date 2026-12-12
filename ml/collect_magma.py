"""Download completed pages of the MAGMA eruption-notification archive."""

import argparse
import json
import os
import time
from datetime import date
from pathlib import Path
from urllib.parse import urlencode
from urllib.request import Request, urlopen


def save(path, data):
    temporary = path.with_suffix(".tmp")
    temporary.write_text(json.dumps(data), encoding="utf-8")
    temporary.replace(path)


def collect(directory, start, end, token):
    directory.mkdir(parents=True, exist_ok=True)
    base = "https://vsi.esdm.go.id/data/api/v2/volcano/ven/filter"
    next_request = 0.0
    for code in ("RAU", "SMR"):
        prefix = f"{code}_{start}_{end}"
        page_number = 1
        while True:
            path = directory / f"{prefix}_{page_number:04}.json"
            if path.is_file():
                page = json.loads(path.read_text(encoding="utf-8"))
            else:
                time.sleep(max(0, next_request - time.monotonic()))
                query = urlencode(dict(code=code, start_date=start, end_date=end, page=page_number))
                headers = {"Accept": "application/json", "Authorization": f"Bearer {token}"}
                with urlopen(Request(f"{base}?{query}", headers=headers), timeout=20) as response:
                    raw = json.load(response)
                next_request = time.monotonic() + 3.2
                meta = raw["meta"]
                if meta["current_page"] != page_number:
                    raise ValueError("Nomor halaman MAGMA berbeda dari permintaan")
                # Store only the fields needed for modeling.
                page = {
                    "last_page": meta["last_page"],
                    "total": meta["total"],
                    "events": [
                        {"id": row["id"], "day": row["local_date"]}
                        for row in raw["data"] if row["code_ga"] == code
                    ],
                }
                save(path, page)
                print(f"{code} {start}–{end} halaman {page_number}/{page['last_page']}", flush=True)
            if page_number >= page["last_page"]:
                break
            page_number += 1


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("start", type=date.fromisoformat)
    parser.add_argument("end", type=date.fromisoformat)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--token-file", type=Path, default=Path("../backend/.magma_token"))
    args = parser.parse_args()
    token = os.environ.get("MAGMA_TOKEN") or args.token_file.read_text(encoding="utf-8").strip()
    collect(args.directory, args.start, args.end, token)
