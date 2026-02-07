package handler

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) SubmitComment(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	post, err := h.Posts.GetPostBySlug(r.Context(), slug)
	if err != nil {
		h.notFound(w, r)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.serverError(w, r, err)
		return
	}

	authorName := r.FormValue("author_name")
	email := r.FormValue("email")
	content := r.FormValue("content")

	comment, err := h.Comments.SubmitComment(r.Context(), post.ID, authorName, email, content)
	if err != nil {
		if r.Header.Get("HX-Request") == "true" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`<p class="text-red-600 text-sm">Please fill in all fields.</p>`))
			return
		}
		h.Session.Put(r.Context(), "flash", "Error submitting comment")
		http.Redirect(w, r, fmt.Sprintf("/posts/%s", slug), http.StatusSeeOther)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		// Return a success message (comment pending moderation)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<div class="bg-green-50 border border-green-200 text-green-700 px-4 py-3 rounded-md mt-4">
			<p class="font-medium">Thank you, %s!</p>
			<p class="text-sm">Your comment is pending moderation.</p>
		</div>`, comment.AuthorName)
		return
	}

	h.Session.Put(r.Context(), "flash", "Comment submitted and pending moderation")
	http.Redirect(w, r, fmt.Sprintf("/posts/%s", slug), http.StatusSeeOther)
}
