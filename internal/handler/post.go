package handler

import (
	"errors"
	"net/http"

	"forge-basic-template/internal/domain/post"
	apperrors "forge-basic-template/internal/helpers/errors"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) ShowPost(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	p, err := h.Posts.GetPostBySlug(r.Context(), slug)
	if errors.Is(err, apperrors.ErrNotFound) {
		h.notFound(w, r)
		return
	}
	if err != nil {
		h.serverError(w, r, err)
		return
	}

	comments, err := h.Comments.ApprovedComments(r.Context(), p.ID)
	if err != nil {
		h.serverError(w, r, err)
		return
	}

	data := h.templateData(r)
	data["Post"] = p
	data["Comments"] = comments
	data["PostSlug"] = p.Slug

	h.Tmpl.RenderPage(w, r, "post.html", data)
}

func (h *Handler) Archive(w http.ResponseWriter, r *http.Request) {
	status := post.StatusPublished
	filter := post.Filter{
		Status: &status,
		Limit:  100,
		Offset: 0,
	}

	tagSlug := r.URL.Query().Get("tag")
	if tagSlug != "" {
		filter.TagSlug = &tagSlug
	}

	posts, total, err := h.Posts.ListPosts(r.Context(), filter)
	if err != nil {
		h.serverError(w, r, err)
		return
	}

	tags, _ := h.Tags.ListTags(r.Context())

	data := h.templateData(r)
	data["Posts"] = posts
	data["TotalPosts"] = total
	data["Tags"] = tags
	data["SelectedTag"] = tagSlug

	h.Tmpl.RenderPage(w, r, "archive.html", data)
}
