package access

import (
	"context"
	"sort"
	"time"
)

// poskoArea memetakan posko_id tes ke slug wilayahnya.
var poskoArea = map[int64]string{1: "raung", 2: "semeru"}

type fakeRepo struct {
	nextID  int64
	routes  map[int64]*Route
	targets map[int64]*Target
	// points = laporan jalan terverifikasi per slug wilayah.
	points map[string][]RoadPoint
	// pointsErr, bila diisi, membuat ListVerifiedRoadPoints gagal.
	pointsErr error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{nextID: 100, routes: map[int64]*Route{}, targets: map[int64]*Target{},
		points: map[string][]RoadPoint{}}
}

func (f *fakeRepo) ListVerifiedRoadPoints(_ context.Context, area string) ([]RoadPoint, error) {
	if f.pointsErr != nil {
		return nil, f.pointsErr
	}
	if area != "" {
		return append([]RoadPoint(nil), f.points[area]...), nil
	}
	var all []RoadPoint
	for _, pts := range f.points {
		all = append(all, pts...)
	}
	return all, nil
}

func (f *fakeRepo) id() int64 { f.nextID++; return f.nextID }

func sortedRoutes(m map[int64]*Route, keep func(*Route) bool) []*Route {
	out := []*Route{}
	for _, r := range m {
		if keep(r) {
			c := *r
			out = append(out, &c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func sortedTargets(m map[int64]*Target, keep func(*Target) bool) []*Target {
	out := []*Target{}
	for _, t := range m {
		if keep(t) {
			c := *t
			out = append(out, &c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (f *fakeRepo) ListRoutesPublic(_ context.Context, area string) ([]*Route, error) {
	return sortedRoutes(f.routes, func(r *Route) bool { return area == "" || r.AreaSlug == area }), nil
}

func (f *fakeRepo) ListRoutesByPosko(_ context.Context, poskoID int64) ([]*Route, error) {
	return sortedRoutes(f.routes, func(r *Route) bool { return r.PoskoID == poskoID }), nil
}

func (f *fakeRepo) CreateRoute(_ context.Context, poskoID int64, d RouteData) (*Route, error) {
	r := &Route{ID: f.id(), PoskoID: poskoID, AreaSlug: poskoArea[poskoID], Name: d.Name,
		Description: d.Description, Kind: d.Kind, Geometry: d.Geometry, UpdatedAt: time.Now()}
	f.routes[r.ID] = r
	c := *r
	return &c, nil
}

func (f *fakeRepo) UpdateRoute(_ context.Context, poskoID, id int64, p RoutePatch) (*Route, error) {
	r, ok := f.routes[id]
	if !ok || r.PoskoID != poskoID {
		return nil, ErrNotFound
	}
	if p.Name != nil {
		r.Name = *p.Name
	}
	if p.Description != nil {
		r.Description = *p.Description
	}
	if p.Kind != nil {
		r.Kind = *p.Kind
	}
	if p.Geometry != nil {
		r.Geometry = p.Geometry
	}
	r.UpdatedAt = time.Now()
	c := *r
	return &c, nil
}

func (f *fakeRepo) DeleteRoute(_ context.Context, poskoID, id int64) error {
	r, ok := f.routes[id]
	if !ok || r.PoskoID != poskoID {
		return ErrNotFound
	}
	delete(f.routes, id)
	return nil
}

func (f *fakeRepo) ListTargetsPublic(_ context.Context, area string) ([]*Target, error) {
	return sortedTargets(f.targets, func(t *Target) bool { return area == "" || t.AreaSlug == area }), nil
}

func (f *fakeRepo) ListTargetsByPosko(_ context.Context, poskoID int64) ([]*Target, error) {
	return sortedTargets(f.targets, func(t *Target) bool { return t.PoskoID == poskoID }), nil
}

func (f *fakeRepo) CreateTarget(_ context.Context, poskoID int64, d TargetData) (*Target, error) {
	t := &Target{ID: f.id(), PoskoID: poskoID, AreaSlug: poskoArea[poskoID], Name: d.Name,
		Notes: d.Notes, Lat: d.Lat, Lng: d.Lng, UpdatedAt: time.Now()}
	f.targets[t.ID] = t
	c := *t
	return &c, nil
}

func (f *fakeRepo) UpdateTarget(_ context.Context, poskoID, id int64, p TargetPatch) (*Target, error) {
	t, ok := f.targets[id]
	if !ok || t.PoskoID != poskoID {
		return nil, ErrNotFound
	}
	if p.Name != nil {
		t.Name = *p.Name
	}
	if p.Notes != nil {
		t.Notes = *p.Notes
	}
	if p.Lat != nil && p.Lng != nil {
		t.Lat, t.Lng = *p.Lat, *p.Lng
	}
	t.UpdatedAt = time.Now()
	c := *t
	return &c, nil
}

func (f *fakeRepo) DeleteTarget(_ context.Context, poskoID, id int64) error {
	t, ok := f.targets[id]
	if !ok || t.PoskoID != poskoID {
		return ErrNotFound
	}
	delete(f.targets, id)
	return nil
}
