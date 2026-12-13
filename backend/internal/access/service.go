package access

import "context"

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func fieldsErr(f map[string]string) error {
	if len(f) == 0 {
		return nil
	}
	return &ValidationError{Fields: f}
}

// annotate melengkapi status jalur dengan titik terverifikasi yang berada
// dekat geometrinya. Bila titiknya gagal dibaca, error dikembalikan: lebih baik
// gagal daripada menampilkan "belum ada laporan kerusakan" yang belum tentu benar.
func (s *Service) annotate(ctx context.Context, routes ...*Route) error {
	byArea := map[string][]*Route{}
	for _, r := range routes {
		byArea[r.AreaSlug] = append(byArea[r.AreaSlug], r)
	}
	for area, group := range byArea {
		points, err := s.repo.ListVerifiedRoadPoints(ctx, area)
		if err != nil {
			return err
		}
		ApplyRoadPoints(group, points)
	}
	return nil
}

// ---- jalur ----

func (s *Service) ListRoutesPublic(ctx context.Context, areaSlug string) ([]*Route, error) {
	routes, err := s.repo.ListRoutesPublic(ctx, areaSlug)
	if err != nil {
		return nil, err
	}
	if err := s.annotate(ctx, routes...); err != nil {
		return nil, err
	}
	return routes, nil
}

func (s *Service) ListRoutesMine(ctx context.Context, poskoID int64) ([]*Route, error) {
	routes, err := s.repo.ListRoutesByPosko(ctx, poskoID)
	if err != nil {
		return nil, err
	}
	if err := s.annotate(ctx, routes...); err != nil {
		return nil, err
	}
	return routes, nil
}

func (s *Service) CreateRoute(ctx context.Context, poskoID int64, in RouteInput) (*Route, error) {
	d, f := validateRoute(in)
	if err := fieldsErr(f); err != nil {
		return nil, err
	}
	route, err := s.repo.CreateRoute(ctx, poskoID, d)
	if err != nil {
		return nil, err
	}
	if err := s.annotate(ctx, route); err != nil {
		return nil, err
	}
	return route, nil
}

func (s *Service) UpdateRoute(ctx context.Context, poskoID, id int64, in RoutePatch) (*Route, error) {
	p, f := validateRoutePatch(in)
	if err := fieldsErr(f); err != nil {
		return nil, err
	}
	route, err := s.repo.UpdateRoute(ctx, poskoID, id, p)
	if err != nil {
		return nil, err
	}
	if err := s.annotate(ctx, route); err != nil {
		return nil, err
	}
	return route, nil
}

func (s *Service) DeleteRoute(ctx context.Context, poskoID, id int64) error {
	return s.repo.DeleteRoute(ctx, poskoID, id)
}

// ---- lokasi sasaran ----

func (s *Service) ListTargetsPublic(ctx context.Context, areaSlug string) ([]*Target, error) {
	return s.repo.ListTargetsPublic(ctx, areaSlug)
}

func (s *Service) ListTargetsMine(ctx context.Context, poskoID int64) ([]*Target, error) {
	return s.repo.ListTargetsByPosko(ctx, poskoID)
}

func (s *Service) CreateTarget(ctx context.Context, poskoID int64, in TargetInput) (*Target, error) {
	d, f := validateTarget(in)
	if err := fieldsErr(f); err != nil {
		return nil, err
	}
	return s.repo.CreateTarget(ctx, poskoID, d)
}

func (s *Service) UpdateTarget(ctx context.Context, poskoID, id int64, in TargetPatch) (*Target, error) {
	p, f := validateTargetPatch(in)
	if err := fieldsErr(f); err != nil {
		return nil, err
	}
	return s.repo.UpdateTarget(ctx, poskoID, id, p)
}

func (s *Service) DeleteTarget(ctx context.Context, poskoID, id int64) error {
	return s.repo.DeleteTarget(ctx, poskoID, id)
}
