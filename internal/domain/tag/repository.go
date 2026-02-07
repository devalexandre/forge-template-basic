package tag

import (
	"context"
	"errors"
	"strings"

	"github.com/devalexandre/forge-db/core"
	"github.com/devalexandre/forge-db/database"
	apperrors "forge-basic-template/internal/helpers/errors"

	"github.com/vingarcia/ksql"
)

type TagRepository struct {
	core.IRepository
}

func NewRepository(db database.IDatabase) IRepository {
	return &TagRepository{
		IRepository: core.NewRepository("tags", db),
	}
}

func (r *TagRepository) FindByID(ctx context.Context, id int64) (*Tag, error) {
	var t Tag
	err := r.QueryOne(ctx, &t, "FROM tags WHERE id = $1", id)
	if errors.Is(err, ksql.ErrRecordNotFound) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TagRepository) FindBySlug(ctx context.Context, slug string) (*Tag, error) {
	var t Tag
	err := r.QueryOne(ctx, &t, "FROM tags WHERE slug = $1", slug)
	if errors.Is(err, ksql.ErrRecordNotFound) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TagRepository) FindAll(ctx context.Context) ([]Tag, error) {
	var tags []Tag
	err := r.Query(ctx, &tags, "FROM tags ORDER BY name")
	if err != nil {
		return nil, err
	}
	return tags, nil
}

func (r *TagRepository) FindByPostID(ctx context.Context, postID int64) ([]Tag, error) {
	var tags []Tag
	err := r.Query(ctx, &tags,
		"SELECT t.id, t.name, t.slug FROM tags t JOIN post_tags pt ON pt.tag_id = t.id WHERE pt.post_id = $1 ORDER BY t.name",
		postID)
	if err != nil {
		return nil, err
	}
	return tags, nil
}

func (r *TagRepository) Create(ctx context.Context, t *Tag) error {
	return r.Insert(ctx, t)
}

func (r *TagRepository) FindOrCreateByName(ctx context.Context, name string) (*Tag, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apperrors.ErrInvalidInput
	}

	slug := slugify(name)

	var t Tag
	err := r.QueryOne(ctx, &t, "FROM tags WHERE slug = $1", slug)
	if err == nil {
		return &t, nil
	}
	if !errors.Is(err, ksql.ErrRecordNotFound) {
		return nil, err
	}

	t = Tag{Name: name, Slug: slug}
	if err := r.Insert(ctx, &t); err != nil {
		return nil, err
	}
	return &t, nil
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
