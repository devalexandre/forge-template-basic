package handler

import (
	"net/http"

	"forge-basic-template/internal/domain/post"
)

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	status := post.StatusPublished
	posts, total, err := h.Posts.ListPosts(r.Context(), post.Filter{
		Status: &status,
		Limit:  10,
		Offset: 0,
	})
	if err != nil {
		h.serverError(w, r, err)
		return
	}

	data := h.templateData(r)
	data["Posts"] = posts
	data["TotalPosts"] = total
	data["Page"] = 1
	data["HasMore"] = total > 10

	h.Tmpl.RenderPage(w, r, "home.html", data)
}
