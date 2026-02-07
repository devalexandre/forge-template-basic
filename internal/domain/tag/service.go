package tag

import "context"

type Service struct {
	repo IRepository
}

func NewService(repo IRepository) IService {
	return &Service{repo: repo}
}

func (s *Service) ListTags(ctx context.Context) ([]Tag, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) GetTag(ctx context.Context, slug string) (*Tag, error) {
	return s.repo.FindBySlug(ctx, slug)
}
