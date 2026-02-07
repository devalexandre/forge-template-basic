package handler

import (
	"errors"
	"net/http"

	apperrors "forge-basic-template/internal/helpers/errors"
)

func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	data := h.templateData(r)
	h.Tmpl.RenderPage(w, r, "login.html", data)
}

func (h *Handler) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.serverError(w, r, err)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	_, err := h.Auth.Login(r.Context(), email, password)
	if errors.Is(err, apperrors.ErrUnauthorized) {
		data := h.templateData(r)
		data["Error"] = "Invalid email or password"
		data["Email"] = email
		h.Tmpl.RenderPage(w, r, "login.html", data)
		return
	}
	if err != nil {
		h.serverError(w, r, err)
		return
	}

	h.Session.Put(r.Context(), "flash", "Welcome back!")
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	h.Auth.Logout(r.Context())
	h.Session.Put(r.Context(), "flash", "You have been logged out")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
