package handler

import (
	"net/http"

	"forge-basic-template/internal/domain/post"
)

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")

	data := h.templateData(r)
	data["Query"] = q

	if q != "" {
		status := post.StatusPublished
		posts, total, err := h.Posts.ListPosts(r.Context(), post.Filter{
			Status: &status,
			Search: &q,
			Limit:  20,
		})
		if err != nil {
			h.serverError(w, r, err)
			return
		}
		data["Posts"] = posts
		data["TotalPosts"] = total
	}

	h.Tmpl.RenderPage(w, r, "archive.html", data)
}
