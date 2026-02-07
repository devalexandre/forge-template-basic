package post

import (
	"context"
	"time"

	"forge-basic-template/internal/domain/tag"
	"forge-basic-template/internal/domain/user"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
)

type Post struct {
	ID          int64      `ksql:"id"`
	Title       string     `ksql:"title"`
	Slug        string     `ksql:"slug"`
	Content     string     `ksql:"content"`
	Excerpt     string     `ksql:"excerpt"`
	Status      string     `ksql:"status"`
	AuthorID    int64      `ksql:"author_id"`
	PublishedAt *time.Time `ksql:"published_at"`
	CreatedAt   time.Time  `ksql:"created_at,timeNowUTC/skipUpdates"`
	UpdatedAt   time.Time  `ksql:"updated_at,timeNowUTC"`

	Author *user.User
	Tags   []tag.Tag
}

type Filter struct {
	Status  *string
	TagSlug *string
	Search  *string
	Limit   int
	Offset  int
}

type CreateInput struct {
	Title    string
	Content  string
	Excerpt  string
	Status   string
	AuthorID int64
	Tags     []string
}

type UpdateInput struct {
	Title   string
	Content string
	Excerpt string
	Status  string
	Tags    []string
}

type IRepository interface {
	FindByID(ctx context.Context, id int64) (*Post, error)
	FindBySlug(ctx context.Context, slug string) (*Post, error)
	FindAll(ctx context.Context, filter Filter) ([]Post, int, error)
	Create(ctx context.Context, post *Post) error
	Update(ctx context.Context, post *Post) error
	Delete(ctx context.Context, id int64) error
	AttachTags(ctx context.Context, postID int64, tagIDs []int64) error
	DetachAllTags(ctx context.Context, postID int64) error
}

type IService interface {
	CreatePost(ctx context.Context, input CreateInput) (*Post, error)
	UpdatePost(ctx context.Context, id int64, input UpdateInput) (*Post, error)
	GetPostBySlug(ctx context.Context, slug string) (*Post, error)
	GetPostByID(ctx context.Context, id int64) (*Post, error)
	ListPosts(ctx context.Context, filter Filter) ([]Post, int, error)
	DeletePost(ctx context.Context, id int64) error
}

