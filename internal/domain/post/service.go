package post

import (
	"context"
	"strings"
	"time"

	"forge-basic-template/internal/domain/tag"
	apperrors "forge-basic-template/internal/helpers/errors"
)

type Service struct {
	repo    IRepository
	tagRepo tag.IRepository
}

func NewService(repo IRepository, tagRepo tag.IRepository) IService {
	return &Service{repo: repo, tagRepo: tagRepo}
}

func (s *Service) CreatePost(ctx context.Context, input CreateInput) (*Post, error) {
	if input.Title == "" || input.Content == "" {
		return nil, apperrors.ErrInvalidInput
	}

	p := &Post{
		Title:    input.Title,
		Slug:     slugify(input.Title),
		Content:  input.Content,
		Excerpt:  input.Excerpt,
		Status:   input.Status,
		AuthorID: input.AuthorID,
	}

	if p.Status == "" {
		p.Status = StatusDraft
	}
	if p.Status == StatusPublished {
		now := time.Now()
		p.PublishedAt = &now
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}

	if err := s.attachTags(ctx, p.ID, input.Tags); err != nil {
		return nil, err
	}

	return p, nil
}

func (s *Service) UpdatePost(ctx context.Context, id int64, input UpdateInput) (*Post, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	p.Title = input.Title
	p.Slug = slugify(input.Title)
	p.Content = input.Content
	p.Excerpt = input.Excerpt

	if input.Status == StatusPublished && p.Status != StatusPublished {
		now := time.Now()
		p.PublishedAt = &now
	}
	p.Status = input.Status

	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}

	if err := s.repo.DetachAllTags(ctx, p.ID); err != nil {
		return nil, err
	}
	if err := s.attachTags(ctx, p.ID, input.Tags); err != nil {
		return nil, err
	}

	return p, nil
}

func (s *Service) GetPostBySlug(ctx context.Context, slug string) (*Post, error) {
	p, err := s.repo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	tags, _ := s.tagRepo.FindByPostID(ctx, p.ID)
	p.Tags = tags
	return p, nil
}

func (s *Service) GetPostByID(ctx context.Context, id int64) (*Post, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	tags, _ := s.tagRepo.FindByPostID(ctx, p.ID)
	p.Tags = tags
	return p, nil
}

func (s *Service) ListPosts(ctx context.Context, filter Filter) ([]Post, int, error) {
	posts, total, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	for i := range posts {
		tags, _ := s.tagRepo.FindByPostID(ctx, posts[i].ID)
		posts[i].Tags = tags
	}
	return posts, total, nil
}

func (s *Service) DeletePost(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) attachTags(ctx context.Context, postID int64, tagNames []string) error {
	var tagIDs []int64
	for _, name := range tagNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		t, err := s.tagRepo.FindOrCreateByName(ctx, name)
		if err != nil {
			return err
		}
		tagIDs = append(tagIDs, t.ID)
	}
	if len(tagIDs) > 0 {
		return s.repo.AttachTags(ctx, postID, tagIDs)
	}
	return nil
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	var result strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
		}
	}
	return result.String()
}
