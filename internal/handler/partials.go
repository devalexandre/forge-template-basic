package handler

import (
	"net/http"
	"strconv"

	"forge-basic-template/internal/domain/post"
)

func (h *Handler) PartialPostList(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit := 10
	offset := (page - 1) * limit

	status := post.StatusPublished
	posts, total, err := h.Posts.ListPosts(r.Context(), post.Filter{
		Status: &status,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		h.serverError(w, r, err)
		return
	}

	data := map[string]any{
		"Posts":   posts,
		"Page":    page,
		"HasMore": offset+limit < total,
	}

	h.Tmpl.RenderPartial(w, r, "post-list.html", data)
}

func (h *Handler) PartialSearchResults(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if len(q) < 2 {
		w.Write([]byte(""))
		return
	}

	status := post.StatusPublished
	posts, _, err := h.Posts.ListPosts(r.Context(), post.Filter{
		Status: &status,
		Search: &q,
		Limit:  10,
	})
	if err != nil {
		h.serverError(w, r, err)
		return
	}

	data := map[string]any{
		"Posts": posts,
		"Query": q,
	}

	h.Tmpl.RenderPartial(w, r, "search-results.html", data)
}
