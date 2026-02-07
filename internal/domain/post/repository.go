package post

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/devalexandre/forge-db/core"
	"github.com/devalexandre/forge-db/database"
	apperrors "forge-basic-template/internal/helpers/errors"

	"github.com/vingarcia/ksql"
)

type PostRepository struct {
	core.IRepository
}

func NewRepository(db database.IDatabase) IRepository {
	return &PostRepository{
		IRepository: core.NewRepository("posts", db),
	}
}

func (r *PostRepository) FindByID(ctx context.Context, id int64) (*Post, error) {
	var p Post
	err := r.QueryOne(ctx, &p, "FROM posts WHERE id = $1", id)
	if errors.Is(err, ksql.ErrRecordNotFound) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostRepository) FindBySlug(ctx context.Context, slug string) (*Post, error) {
	var p Post
	err := r.QueryOne(ctx, &p, "FROM posts WHERE slug = $1", slug)
	if errors.Is(err, ksql.ErrRecordNotFound) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostRepository) FindAll(ctx context.Context, filter Filter) ([]Post, int, error) {
	where, args := buildWhere(filter)

	var count struct {
		N int `ksql:"n"`
	}
	if err := r.QueryOne(ctx, &count, "SELECT COUNT(*) as n FROM posts "+where, args...); err != nil {
		return nil, 0, err
	}

	argIdx := len(args)
	query := fmt.Sprintf("FROM posts %s ORDER BY COALESCE(published_at, created_at) DESC LIMIT $%d OFFSET $%d",
		where, argIdx+1, argIdx+2)
	args = append(args, filter.Limit, filter.Offset)

	var posts []Post
	if err := r.Query(ctx, &posts, query, args...); err != nil {
		return nil, 0, err
	}

	return posts, count.N, nil
}

func (r *PostRepository) Create(ctx context.Context, p *Post) error {
	return r.Insert(ctx, p)
}

func (r *PostRepository) Update(ctx context.Context, p *Post) error {
	return r.Patch(ctx, p)
}

func (r *PostRepository) Delete(ctx context.Context, id int64) error {
	return r.IRepository.Delete(ctx, id)
}

func (r *PostRepository) AttachTags(ctx context.Context, postID int64, tagIDs []int64) error {
	for _, tagID := range tagIDs {
		_, err := r.Exec(ctx, "INSERT INTO post_tags (post_id, tag_id) VALUES ($1, $2)", postID, tagID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PostRepository) DetachAllTags(ctx context.Context, postID int64) error {
	_, err := r.Exec(ctx, "DELETE FROM post_tags WHERE post_id = $1", postID)
	return err
}

func buildWhere(filter Filter) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	if filter.Search != nil && *filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(title ILIKE $%d OR content ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+*filter.Search+"%")
		argIdx++
	}

	if filter.TagSlug != nil && *filter.TagSlug != "" {
		conditions = append(conditions, fmt.Sprintf(
			"id IN (SELECT post_id FROM post_tags pt JOIN tags t ON t.id = pt.tag_id WHERE t.slug = $%d)", argIdx))
		args = append(args, *filter.TagSlug)
		argIdx++
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	return where, args
}
