package tag

func NewTag(name string) *Tag {
	return &Tag{
		Name: name,
		Slug: slugify(name),
	}
}
