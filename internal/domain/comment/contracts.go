package comment

import (
	"context"
	"time"
)

type Comment struct {
	ID         int64     `ksql:"id"`
	PostID     int64     `ksql:"post_id"`
	AuthorName string    `ksql:"author_name"`
	Email      string    `ksql:"email"`
	Content    string    `ksql:"content"`
	Approved   bool      `ksql:"approved"`
	CreatedAt  time.Time `ksql:"created_at,timeNowUTC/skipUpdates"`
}

type IRepository interface {
	FindByPostID(ctx context.Context, postID int64, approvedOnly bool) ([]Comment, error)
	FindAllPending(ctx context.Context) ([]Comment, error)
	Create(ctx context.Context, comment *Comment) error
	Approve(ctx context.Context, id int64) error
	Delete(ctx context.Context, id int64) error
}

type IService interface {
	SubmitComment(ctx context.Context, postID int64, authorName, email, content string) (*Comment, error)
	ApprovedComments(ctx context.Context, postID int64) ([]Comment, error)
	AllComments(ctx context.Context, postID int64) ([]Comment, error)
	PendingComments(ctx context.Context) ([]Comment, error)
	ApproveComment(ctx context.Context, id int64) error
	DeleteComment(ctx context.Context, id int64) error
}

