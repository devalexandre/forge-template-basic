package comment

func NewComment(postID int64, authorName, email, content string) *Comment {
	return &Comment{
		PostID:     postID,
		AuthorName: authorName,
		Email:      email,
		Content:    content,
		Approved:   false,
	}
}
