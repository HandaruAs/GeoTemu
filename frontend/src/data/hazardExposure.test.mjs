import test from 'node:test';
import assert from 'node:assert/strict';
import { analyzeExposure } from './hazardExposure.js';

const ring = [[0,0],[.01,0],[.01,.01],[0,.01],[0,0]];
const surface = { type: 'Polygon', coordinates: [ring] };
const route = { id: 1, name: 'Jalur uji', geometry: { type: 'LineString', coordinates: [[-.005,.005],[.015,.005]] } };

test('clips a crossing route even when both endpoints are outside', () => {
  const result = analyzeExposure({ surface, routes: [route], poskos: [{id:1,nama:'Dalam',lat:.005,lng:.005},{id:2,lat:.02,lng:.02}] });
  assert.equal(result.poskos.length, 1);
  assert.equal(result.routes.length, 1);
  assert.ok(Math.abs(result.routes[0].insideKm - 1.112) < .005);
  assert.ok(Math.abs(result.routes[0].share - .5) < .001);
  assert.ok(result.segments.features.length > 0);
});

test('excludes holes and includes boundary points', () => {
  const hole = [[.002,.002],[.008,.002],[.008,.008],[.002,.008],[.002,.002]];
  const result = analyzeExposure({ surface: {type:'Polygon',coordinates:[ring,hole]}, routes:[route], poskos:[{id:1,lat:.005,lng:.005},{id:2,lat:0,lng:0}] });
  assert.equal(result.poskos.length,1);
  assert.equal(result.poskos[0].id,2);
  assert.ok(Math.abs(result.routes[0].share - .2) < .001);
});

test('reports missing geometry as unavailable, not zero exposure', () => {
  const result = analyzeExposure({ surface:null, routes:[route] });
  assert.equal(result.available,false);
  assert.equal(result.insideKm,null);
});

test('invalid routes and coordinates do not silently count as outside', () => {
  const result = analyzeExposure({ surface, routes:[{id:1,geometry:{type:'LineString',coordinates:[[0,0],[999,0]]}}],poskos:[{id:1,lat:null,lng:null}] });
  assert.equal(result.skippedRoutes,1);
  assert.equal(result.skippedPoskos,1);
  assert.equal(result.checkedRoutes,0);
});

test('supports disjoint multipolygons without joining them', () => {
  const second = ring.map(([x,y])=>[x+.02,y]);
  const r = {...route,geometry:{type:'LineString',coordinates:[[-.005,.005],[.035,.005]]}};
  const result = analyzeExposure({surface:{type:'MultiPolygon',coordinates:[[ring],[second]]},routes:[r]});
  assert.ok(Math.abs(result.routes[0].share - .5) < .001);
});

test('a route touching only a corner is listed with zero exposed length', () => {
  const tangent = {id:3,geometry:{type:'LineString',coordinates:[[-.01,.01],[.01,-.01]]}};
  const result = analyzeExposure({surface,routes:[tangent]});
  assert.equal(result.routes.length,1);
  assert.equal(result.routes[0].boundaryOnly,true);
  assert.equal(result.insideKm,0);
});

test('fully contained routes have 100 percent exposure and duplicate IDs count once', () => {
  const inside = {id:4,geometry:{type:'LineString',coordinates:[[.003,.005],[.007,.005]]}};
  const result = analyzeExposure({surface,routes:[inside,inside],poskos:[{id:1,lat:.005,lng:.005},{id:1,lat:.005,lng:.005}]});
  assert.equal(result.checkedRoutes,1);
  assert.equal(result.poskos.length,1);
  assert.equal(result.routes[0].share,1);
});

test('empty datasets and disjoint routes remain distinct from invalid geometry', () => {
  const outside = {id:5,geometry:{type:'LineString',coordinates:[[.02,.02],[.03,.02]]}};
  const result = analyzeExposure({surface,routes:[outside]});
  assert.equal(result.available,true);
  assert.equal(result.checkedRoutes,1);
  assert.equal(result.routes.length,0);
  assert.equal(result.insideKm,0);
  assert.equal(analyzeExposure({surface:{type:'Polygon',coordinates:[[[0,0],[1,0],[1,1]]]}}).available,false);
});
