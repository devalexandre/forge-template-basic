package handler

import (
	"context"
	"log/slog"
	"net/http"

	"forge-basic-template/internal/domain/comment"
	"forge-basic-template/internal/domain/post"
	"forge-basic-template/internal/domain/tag"
	"forge-basic-template/internal/domain/user"

	"github.com/alexedwards/scs/v2"
	forgetemplate "github.com/devalexandre/forge-template"
)

type Handler struct {
	Posts    post.IService
	Auth     user.IService
	Comments comment.IService
	Tags     tag.IService
	Session  *scs.SessionManager
	Tmpl     *forgetemplate.Engine
}

func New(posts post.IService, auth user.IService, comments comment.IService,
	tags tag.IService, session *scs.SessionManager, tmpl *forgetemplate.Engine) *Handler {
	return &Handler{
		Posts:    posts,
		Auth:     auth,
		Comments: comments,
		Tags:     tags,
		Session:  session,
		Tmpl:     tmpl,
	}
}

type contextKey string

const contextKeyUser contextKey = "user"

func UserFromContext(ctx context.Context) *user.User {
	u, _ := ctx.Value(contextKeyUser).(*user.User)
	return u
}

func (h *Handler) templateData(r *http.Request) map[string]any {
	data := map[string]any{}

	if flash := h.Session.PopString(r.Context(), "flash"); flash != "" {
		data["Flash"] = flash
	}

	u := UserFromContext(r.Context())
	if u == nil {
		u, _ = h.Auth.CurrentUser(r.Context())
	}
	if u != nil {
		data["User"] = u
	}

	return data
}

func (h *Handler) serverError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("server error", "error", err, "path", r.URL.Path)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	h.Tmpl.RenderPage(w, r, "errors/500.html", h.templateData(r))
}

func (h *Handler) notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	h.Tmpl.RenderPage(w, r, "errors/404.html", h.templateData(r))
}
