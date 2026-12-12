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

// ---- jalur ----

func (s *Service) ListRoutesPublic(ctx context.Context, areaSlug string) ([]*Route, error) {
	return s.repo.ListRoutesPublic(ctx, areaSlug)
}

func (s *Service) ListRoutesMine(ctx context.Context, poskoID int64) ([]*Route, error) {
	return s.repo.ListRoutesByPosko(ctx, poskoID)
}

func (s *Service) CreateRoute(ctx context.Context, poskoID int64, in RouteInput) (*Route, error) {
	d, f := validateRoute(in)
	if err := fieldsErr(f); err != nil {
		return nil, err
	}
	return s.repo.CreateRoute(ctx, poskoID, d)
}

func (s *Service) UpdateRoute(ctx context.Context, poskoID, id int64, in RoutePatch) (*Route, error) {
	p, f := validateRoutePatch(in)
	if err := fieldsErr(f); err != nil {
		return nil, err
	}
	return s.repo.UpdateRoute(ctx, poskoID, id, p)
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
