package comment

import (
	"context"

	"forge-basic-template/internal/domain/post"
	apperrors "forge-basic-template/internal/helpers/errors"
)

type Service struct {
	repo     IRepository
	postRepo post.IRepository
}

func NewService(repo IRepository, postRepo post.IRepository) IService {
	return &Service{repo: repo, postRepo: postRepo}
}

func (s *Service) SubmitComment(ctx context.Context, postID int64, authorName, email, content string) (*Comment, error) {
	if authorName == "" || email == "" || content == "" {
		return nil, apperrors.ErrInvalidInput
	}

	if _, err := s.postRepo.FindByID(ctx, postID); err != nil {
		return nil, err
	}

	c := &Comment{
		PostID:     postID,
		AuthorName: authorName,
		Email:      email,
		Content:    content,
		Approved:   false,
	}

	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}

	return c, nil
}

func (s *Service) ApprovedComments(ctx context.Context, postID int64) ([]Comment, error) {
	return s.repo.FindByPostID(ctx, postID, true)
}

func (s *Service) AllComments(ctx context.Context, postID int64) ([]Comment, error) {
	return s.repo.FindByPostID(ctx, postID, false)
}

func (s *Service) PendingComments(ctx context.Context) ([]Comment, error) {
	return s.repo.FindAllPending(ctx)
}

func (s *Service) ApproveComment(ctx context.Context, id int64) error {
	return s.repo.Approve(ctx, id)
}

func (s *Service) DeleteComment(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
