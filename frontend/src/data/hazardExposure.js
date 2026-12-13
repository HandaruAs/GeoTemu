import { booleanPointInPolygon } from '@turf/boolean-point-in-polygon';
import { booleanIntersects } from '@turf/boolean-intersects';
import { lineSplit } from '@turf/line-split';
import { length } from '@turf/length';
import { along } from '@turf/along';
import { area } from '@turf/area';
import { feature, featureCollection, lineString } from '@turf/helpers';

function validCoordinate(p) {
  return Array.isArray(p) && p.length >= 2 && Number.isFinite(p[0]) && Number.isFinite(p[1])
    && Math.abs(p[0]) <= 180 && Math.abs(p[1]) <= 90;
}

function validPolygon(geometry) {
  if (!geometry || !['Polygon', 'MultiPolygon'].includes(geometry.type)) return false;
  const polygons = geometry.type === 'Polygon' ? [geometry.coordinates] : geometry.coordinates;
  return Array.isArray(polygons) && polygons.length > 0 && polygons.every((rings) =>
    Array.isArray(rings) && rings.length > 0 && rings.every((ring) => Array.isArray(ring) && ring.length >= 4
      && ring.every(validCoordinate) && ring[0][0] === ring.at(-1)[0] && ring[0][1] === ring.at(-1)[1]));
}

export function analyzeExposure({ surface, poskos = [], routes = [] }) {
  const geometry = surface?.type === 'Feature' ? surface.geometry : surface;
  if (!validPolygon(geometry)) return { available: false, insideKm: null, segments: featureCollection([]) };
  const polygon = feature(geometry);
  const result = {
    available: true, areaKm2: area(polygon) / 1e6, insideKm: 0, totalKm: 0,
    checkedPoskos: 0, checkedRoutes: 0, skippedPoskos: 0, skippedRoutes: 0,
    poskos: [], routes: [], segments: featureCollection([]),
  };
  const poskoIds = new Set();
  poskos.forEach((posko, index) => {
    const key = posko.id ?? `posko-${index}`;
    if (poskoIds.has(key)) return;
    poskoIds.add(key);
    const coordinate = [posko.lng, posko.lat];
    if (!validCoordinate(coordinate)) { result.skippedPoskos++; return; }
    result.checkedPoskos++;
    if (booleanPointInPolygon(coordinate, polygon)) result.poskos.push(posko);
  });
  const routeIds = new Set();
  routes.forEach((route, index) => {
    const key = route.id ?? `route-${index}`;
    if (routeIds.has(key)) return;
    routeIds.add(key);
    const coordinates = route.geometry?.coordinates;
    if (route.geometry?.type !== 'LineString' || !Array.isArray(coordinates)
      || coordinates.length < 2 || !coordinates.every(validCoordinate)) { result.skippedRoutes++; return; }
    try {
      const line = lineString(coordinates);
      const totalKm = length(line);
      if (!totalKm) { result.skippedRoutes++; return; }
      const touches = booleanIntersects(line, polygon);
      const parts = touches ? lineSplit(line, polygon).features : [];
      const candidates = parts.length ? parts : [line];
      const inside = touches ? candidates.filter((part) =>
        booleanPointInPolygon(along(part, length(part) / 2), polygon)) : [];
      const insideKm = Math.min(totalKm, inside.reduce((sum, part) => sum + length(part), 0));
      result.checkedRoutes++;
      result.totalKm += totalKm;
      result.insideKm += insideKm;
      if (touches) {
        result.routes.push({ ...route, key, insideKm, totalKm, share: insideKm / totalKm, boundaryOnly: insideKm < 1e-7 });
        inside.forEach((part) => result.segments.features.push({ ...part, properties: { routeId: key, name: route.name } }));
      }
    } catch {
      result.skippedRoutes++;
    }
  });
  result.routes.sort((a, b) => b.insideKm - a.insideKm);
  return result;
}
