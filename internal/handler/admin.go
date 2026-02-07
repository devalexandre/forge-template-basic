package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"forge-basic-template/internal/domain/post"
	"forge-basic-template/internal/domain/tag"
	apperrors "forge-basic-template/internal/helpers/errors"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	posts, total, err := h.Posts.ListPosts(r.Context(), post.Filter{
		Limit:  50,
		Offset: 0,
	})
	if err != nil {
		h.serverError(w, r, err)
		return
	}

	pendingComments, _ := h.Comments.PendingComments(r.Context())

	data := h.templateData(r)
	data["Posts"] = posts
	data["TotalPosts"] = total
	data["PendingComments"] = pendingComments

	h.Tmpl.RenderPage(w, r, "admin/dashboard.html", data)
}

func (h *Handler) AdminNewPost(w http.ResponseWriter, r *http.Request) {
	data := h.templateData(r)
	h.Tmpl.RenderPage(w, r, "admin/post-form.html", data)
}

func (h *Handler) AdminCreatePost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.serverError(w, r, err)
		return
	}

	u := UserFromContext(r.Context())
	input := post.CreateInput{
		Title:    r.FormValue("title"),
		Content:  r.FormValue("content"),
		Excerpt:  r.FormValue("excerpt"),
		Status:   r.FormValue("status"),
		AuthorID: u.ID,
		Tags:     splitTags(r.FormValue("tags")),
	}

	p, err := h.Posts.CreatePost(r.Context(), input)
	if err != nil {
		data := h.templateData(r)
		data["Error"] = err.Error()
		data["Input"] = input
		h.Tmpl.RenderPage(w, r, "admin/post-form.html", data)
		return
	}

	h.Session.Put(r.Context(), "flash", "Post created successfully")
	http.Redirect(w, r, fmt.Sprintf("/admin/posts/%d/edit", p.ID), http.StatusSeeOther)
}

func (h *Handler) AdminEditPost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.notFound(w, r)
		return
	}

	p, err := h.Posts.GetPostByID(r.Context(), id)
	if errors.Is(err, apperrors.ErrNotFound) {
		h.notFound(w, r)
		return
	}
	if err != nil {
		h.serverError(w, r, err)
		return
	}

	data := h.templateData(r)
	data["Post"] = p
	data["TagsStr"] = joinTagNames(p.Tags)

	h.Tmpl.RenderPage(w, r, "admin/post-form.html", data)
}

func (h *Handler) AdminUpdatePost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.notFound(w, r)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.serverError(w, r, err)
		return
	}

	input := post.UpdateInput{
		Title:   r.FormValue("title"),
		Content: r.FormValue("content"),
		Excerpt: r.FormValue("excerpt"),
		Status:  r.FormValue("status"),
		Tags:    splitTags(r.FormValue("tags")),
	}

	_, err = h.Posts.UpdatePost(r.Context(), id, input)
	if err != nil {
		p, _ := h.Posts.GetPostByID(r.Context(), id)
		data := h.templateData(r)
		data["Error"] = err.Error()
		data["Post"] = p
		h.Tmpl.RenderPage(w, r, "admin/post-form.html", data)
		return
	}

	h.Session.Put(r.Context(), "flash", "Post updated successfully")
	http.Redirect(w, r, fmt.Sprintf("/admin/posts/%d/edit", id), http.StatusSeeOther)
}

func (h *Handler) AdminDeletePost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.notFound(w, r)
		return
	}

	if err := h.Posts.DeletePost(r.Context(), id); err != nil {
		h.serverError(w, r, err)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		w.WriteHeader(http.StatusOK)
		return
	}

	h.Session.Put(r.Context(), "flash", "Post deleted")
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *Handler) AdminApproveComment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.notFound(w, r)
		return
	}

	if err := h.Comments.ApproveComment(r.Context(), id); err != nil {
		h.serverError(w, r, err)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		w.Write([]byte(`<span class="text-green-600 text-sm">Approved</span>`))
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *Handler) AdminDeleteComment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.notFound(w, r)
		return
	}

	if err := h.Comments.DeleteComment(r.Context(), id); err != nil {
		h.serverError(w, r, err)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func splitTags(s string) []string {
	parts := strings.Split(s, ",")
	var tags []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			tags = append(tags, p)
		}
	}
	return tags
}

func joinTagNames(tags []tag.Tag) string {
	names := make([]string, len(tags))
	for i, t := range tags {
		names[i] = t.Name
	}
	return strings.Join(names, ", ")
}
