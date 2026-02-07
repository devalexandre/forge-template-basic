package handler

import (
	"net/http"

	"forge-basic-template/internal/helpers/config"

	forgecsrf "github.com/devalexandre/forge-http/middleware/csrf"
	forgemw "github.com/devalexandre/forge-http/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (h *Handler) Routes(cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))
	r.Use(h.Session.LoadAndSave)

	r.Use(forgecsrf.New(forgecsrf.Config{
		Key:            []byte(cfg.CSRFKey),
		Secure:         cfg.Env == "production",
		AllowPlainHTTP: cfg.Env != "production",
	}))
	r.Use(forgemw.MethodOverride)

	fileServer := http.FileServer(http.Dir("web/static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	r.Get("/", h.Home)
	r.Get("/posts/{slug}", h.ShowPost)
	r.Get("/archive", h.Archive)
	r.Get("/search", h.Search)

	r.Get("/partials/posts", h.PartialPostList)
	r.Get("/partials/search-results", h.PartialSearchResults)

	r.Post("/posts/{slug}/comments", h.SubmitComment)

	r.Get("/login", h.LoginPage)
	r.Post("/login", h.LoginSubmit)
	r.Post("/logout", h.Logout)

	r.Route("/admin", func(r chi.Router) {
		r.Use(h.RequireAuth)
		r.Get("/", h.AdminDashboard)
		r.Get("/posts/new", h.AdminNewPost)
		r.Post("/posts", h.AdminCreatePost)
		r.Get("/posts/{id}/edit", h.AdminEditPost)
		r.Put("/posts/{id}", h.AdminUpdatePost)
		r.Delete("/posts/{id}", h.AdminDeletePost)
		r.Post("/comments/{id}/approve", h.AdminApproveComment)
		r.Delete("/comments/{id}", h.AdminDeleteComment)
	})

	return r
}
