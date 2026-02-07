package tag

import "context"

type Tag struct {
	ID   int64  `ksql:"id"`
	Name string `ksql:"name"`
	Slug string `ksql:"slug"`
}

type IRepository interface {
	FindByID(ctx context.Context, id int64) (*Tag, error)
	FindBySlug(ctx context.Context, slug string) (*Tag, error)
	FindAll(ctx context.Context) ([]Tag, error)
	FindByPostID(ctx context.Context, postID int64) ([]Tag, error)
	Create(ctx context.Context, tag *Tag) error
	FindOrCreateByName(ctx context.Context, name string) (*Tag, error)
}

type IService interface {
	ListTags(ctx context.Context) ([]Tag, error)
	GetTag(ctx context.Context, slug string) (*Tag, error)
}

