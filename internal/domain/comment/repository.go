package comment

import (
	"context"
	"errors"

	"github.com/devalexandre/forge-db/core"
	"github.com/devalexandre/forge-db/database"
	apperrors "forge-basic-template/internal/helpers/errors"

	"github.com/vingarcia/ksql"
)

type CommentRepository struct {
	core.IRepository
}

func NewRepository(db database.IDatabase) IRepository {
	return &CommentRepository{
		IRepository: core.NewRepository("comments", db),
	}
}

func (r *CommentRepository) FindByPostID(ctx context.Context, postID int64, approvedOnly bool) ([]Comment, error) {
	var comments []Comment
	var err error

	if approvedOnly {
		err = r.Query(ctx, &comments,
			"FROM comments WHERE post_id = $1 AND approved = true ORDER BY created_at ASC", postID)
	} else {
		err = r.Query(ctx, &comments,
			"FROM comments WHERE post_id = $1 ORDER BY created_at ASC", postID)
	}
	if err != nil {
		return nil, err
	}
	return comments, nil
}

func (r *CommentRepository) FindAllPending(ctx context.Context) ([]Comment, error) {
	var comments []Comment
	err := r.Query(ctx, &comments,
		"FROM comments WHERE approved = false ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	return comments, nil
}

func (r *CommentRepository) Create(ctx context.Context, c *Comment) error {
	return r.Insert(ctx, c)
}

func (r *CommentRepository) Approve(ctx context.Context, id int64) error {
	type patchApprove struct {
		ID       int64 `ksql:"id"`
		Approved bool  `ksql:"approved"`
	}
	err := r.Patch(ctx, patchApprove{ID: id, Approved: true})
	if errors.Is(err, ksql.ErrRecordNotFound) {
		return apperrors.ErrNotFound
	}
	return err
}

func (r *CommentRepository) Delete(ctx context.Context, id int64) error {
	err := r.IRepository.Delete(ctx, id)
	if errors.Is(err, ksql.ErrRecordNotFound) {
		return apperrors.ErrNotFound
	}
	return err
}
