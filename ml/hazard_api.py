"""Endpoint paparan bahaya untuk backend Go."""

from fastapi import APIRouter, HTTPException
from pydantic import BaseModel, Field

router = APIRouter()
AREAS = ("raung", "semeru")


class RouteLine(BaseModel):
    line: list[tuple[float, float]] = Field(min_length=2, max_length=5000)


class ExposureRequest(BaseModel):
    area: str
    routes: list[RouteLine] = Field(min_length=1, max_length=100)


def layers():
    # Impor di dalam handler supaya endpoint lama tetap hidup bila shapely belum terpasang.
    try:
        import hazard_layers
    except ImportError:
        raise HTTPException(503, "Modul lapisan bahaya belum terpasang.") from None
    return hazard_layers


@router.get("/hazard/{area}")
def hazard(area: str):
    if area not in AREAS:
        raise HTTPException(404, "Kawasan belum tersedia.")
    module = layers()
    available = []
    for key in module.LAYERS.get(area, {}):
        loaded = module.load(area, key)
        if loaded is not None:
            available.append(loaded[1])
    if not available:
        raise HTTPException(503, "Lapisan bahaya belum tersedia.")
    return {"area": area, "calibrated": False, "layers": available}


@router.post("/route-exposure")
def route_exposure(payload: ExposureRequest):
    if payload.area not in AREAS:
        raise HTTPException(404, "Kawasan belum tersedia.")
    module = layers()
    if not module.LAYERS.get(payload.area):
        raise HTTPException(503, "Lapisan bahaya belum tersedia.")
    try:
        exposures = [module.route_exposure(payload.area, route.line) for route in payload.routes]
    except ValueError as error:
        raise HTTPException(503, str(error)) from None
    return {"calibrated": False, "exposures": exposures}
