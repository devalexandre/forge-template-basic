package post

import "time"

func NewPost(title, content, excerpt, status string, authorID int64) *Post {
	p := &Post{
		Title:    title,
		Slug:     slugify(title),
		Content:  content,
		Excerpt:  excerpt,
		Status:   status,
		AuthorID: authorID,
	}

	if p.Status == "" {
		p.Status = StatusDraft
	}
	if p.Status == StatusPublished {
		now := time.Now()
		p.PublishedAt = &now
	}

	return p
}
