import csv
import json
import math
import os
import random
from contextlib import asynccontextmanager
from pathlib import Path

from fastapi import FastAPI, HTTPException, Request
from pydantic import BaseModel, Field
from sklearn.linear_model import LogisticRegression
from sklearn.pipeline import make_pipeline
from sklearn.preprocessing import StandardScaler

from hazard_api import router as hazard_router


class Features(BaseModel):
    distance_km: float = Field(gt=0, allow_inf_nan=False)
    nearby_closures: int = Field(ge=0)

    def values(self):
        return [self.distance_km, self.nearby_closures]


class RankRequest(BaseModel):
    demo: bool = False
    routes: list[Features] = Field(min_length=1, max_length=100)


def train(samples):
    features, outcomes = zip(*samples)
    model = make_pipeline(StandardScaler(), LogisticRegression())
    return model.fit(features, outcomes)


def demo_samples():
    rng = random.Random(17)
    for _ in range(800):
        distance = rng.uniform(0.25, 12)
        closures = rng.randrange(5)
        chance = 1 / (1 + math.exp(-(3.5 - 0.32 * distance - 0.85 * closures)))
        yield [distance, closures], int(rng.random() < chance)


def read_samples(path):
    with Path(path).open(newline="", encoding="utf-8-sig") as source:
        for row in csv.DictReader(source):
            features = Features.model_validate(row)
            outcome = int(row["delivered"])
            if outcome not in (0, 1):
                raise ValueError("delivered must be 0 or 1")
            yield features.values(), outcome


@asynccontextmanager
async def lifespan(app):
    path = os.environ.get("GEOTEMU_TRAINING_CSV")
    app.state.operational_model = train(read_samples(path)) if path else None
    app.state.demo_model = (
        train(demo_samples()) if os.environ.get("GEOTEMU_ROUTING_DEMO") == "1" else None
    )
    yield


app = FastAPI(lifespan=lifespan)
app.include_router(hazard_router)


@app.get("/magma-zones/{area}")
def magma_zones(area: str):
    if area not in ("raung", "semeru"):
        raise HTTPException(404, "Kawasan belum tersedia.")
    directory = os.environ.get("GEOTEMU_MAGMA_ZONES")
    if not directory:
        raise HTTPException(503, "Data titik zonasi belum tersedia.")
    try:
        return json.loads((Path(directory) / f"{area}.json").read_text(encoding="utf-8"))
    except FileNotFoundError:
        raise HTTPException(503, "Data titik zonasi belum tersedia.") from None


@app.get("/risk/{area}")
def risk(area: str):
    path = os.environ.get("GEOTEMU_RISK_JSON")
    if not path or not Path(path).is_file():
        raise HTTPException(503, "Model arsip MAGMA belum tersedia.")
    artifact = json.loads(Path(path).read_text(encoding="utf-8"))
    estimate = artifact["areas"].get(area)
    if estimate is None:
        raise HTTPException(404, "Kawasan belum tersedia.")
    return {
        **estimate,
        **{key: artifact[key] for key in ("start", "as_of", "through", "horizon_days", "samples", "metrics")},
    }


def rule_scores(routes):
    """Skor aturan monoton untuk kondisi tanpa data latihan; bukan peluang terukur."""
    return [1 / (1 + route.distance_km / 10 + route.nearby_closures) for route in routes]


@app.post("/score")
def score(payload: RankRequest, request: Request):
    model = request.app.state.demo_model if payload.demo else request.app.state.operational_model
    if model is None:
        return {"scores": rule_scores(payload.routes), "source": "aturan"}
    scores = model.predict_proba([route.values() for route in payload.routes])[:, 1]
    return {"scores": scores.tolist(), "source": "simulasi" if payload.demo else "model"}
