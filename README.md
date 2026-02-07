# forge-basic

Template de blog pronto para producao com Go, seguindo Domain-Driven Design. Server-side rendering com HTMX, Tailwind CSS, PostgreSQL, tema light/dark (Dracula).

Usa os pacotes do ecossistema **forge**:

- [forge-db](https://github.com/devalexandre/forge-db) — Camada de banco de dados (abstrai ksql)
- [forge-http](https://github.com/devalexandre/forge-http) — Middleware HTTP (CSRF, JWT, MethodOverride)
- [forge-template](https://github.com/devalexandre/forge-template) — Template engine com FuncMap e BeforeRender hook

## Stack

| Camada | Tecnologia |
|--------|-----------|
| HTTP | `net/http` + [chi](https://github.com/go-chi/chi) |
| Templates | [forge-template](https://github.com/devalexandre/forge-template) (layouts, partials, pages) |
| Interatividade | [HTMX 2.0](https://htmx.org) + `hx-boost` |
| Estilizacao | [Tailwind CSS 3](https://tailwindcss.com) com tema Dracula |
| Banco de Dados | PostgreSQL 16 + [forge-db](https://github.com/devalexandre/forge-db) (ksql + kpgx5) |
| Migracoes | [golang-migrate](https://github.com/golang-migrate/migrate) |
| CSRF | [forge-http](https://github.com/devalexandre/forge-http) (gorilla/csrf) |
| Autenticacao | Sessions via [scs](https://github.com/alexedwards/scs) + pgxstore |
| Hot Reload | [air](https://github.com/air-verse/air) + Tailwind `--watch --poll` |
| Infra | Docker + Docker Compose |

## Quick Start

```bash
# Development com hot reload (Docker)
make dev
```

Acesse [http://localhost:8080](http://localhost:8080).

### Credenciais Admin

| Campo | Valor |
|-------|-------|
| Email | `admin@blog.local` |
| Senha | `changeme` |

### Development Local (sem Docker)

```bash
# 1. PostgreSQL rodando em localhost:5432 (user/pass/db: blog/blog/blog)

# 2. Copie o .env
cp .env.example .env

# 3. Instale dependencias
go mod download

# 4. Build Tailwind CSS
make tailwind-build

# 5. Rode com hot reload
make dev-local
```

## Estrutura do Projeto

```
forge-basic/
├── cmd/server/main.go              # Entrypoint — conecta todas as camadas
├── internal/
│   ├── domain/                     # Logica de negocio (DDD)
│   │   ├── user/                   # Entidade User
│   │   ├── post/                   # Entidade Post
│   │   ├── tag/                    # Entidade Tag
│   │   └── comment/                # Entidade Comment
│   ├── handler/                    # Camada HTTP
│   │   ├── handler.go              # Struct Handler (injecao de dependencias)
│   │   ├── routes.go               # Router chi + middleware stack
│   │   ├── middleware.go           # RequireAuth guard
│   │   ├── home.go                 # GET /
│   │   ├── post.go                 # GET /posts/{slug}, /archive
│   │   ├── search.go              # GET /search
│   │   ├── auth.go                 # GET/POST /login, POST /logout
│   │   ├── admin.go                # CRUD admin handlers
│   │   ├── comment.go              # POST /posts/{slug}/comments
│   │   └── partials.go             # Endpoints HTMX (post-list, search-results)
│   └── helpers/
│       ├── config/config.go        # Configuracao via env vars
│       └── errors/errors.go        # Sentinelas de erro do dominio
├── migrations/                     # SQL migrations (up/down)
├── web/
│   ├── templates/                  # Templates HTML
│   │   ├── layouts/base.html       # Layout base com hx-boost + tema
│   │   ├── partials/               # Fragmentos reutilizaveis
│   │   ├── components/             # Componentes UI
│   │   └── pages/                  # Paginas (home, post, login, admin/*, errors/*)
│   ├── static/
│   │   ├── css/
│   │   │   ├── input.css           # Source Tailwind + .prose com CSS vars
│   │   │   └── output.css          # CSS compilado (gerado pelo Tailwind)
│   │   └── js/
│   │       ├── htmx.min.js         # HTMX library
│   │       └── theme.js            # Toggle dark/light + localStorage
│   └── tailwind.config.js          # Tailwind config (darkMode + Dracula)
├── docker/
│   ├── Dockerfile                  # Producao (multi-stage)
│   ├── Dockerfile.dev              # Dev com Air
│   └── Dockerfile.tailwind         # Tailwind watcher
├── docker-compose.yml              # Producao
├── docker-compose.dev.yml          # Dev (app + tailwind + db)
├── .air.toml                       # Config Air (watches .go + .html)
├── .env.example                    # Variaveis de ambiente
├── Makefile                        # Comandos de desenvolvimento
└── go.mod
```

## Domain-Driven Design

Cada dominio segue a mesma estrutura de 4 arquivos:

```
internal/domain/post/
├── contracts.go        # Entity + IRepository + IService (interfaces)
├── repository.go       # Implementacao do repositorio (embeds core.IRepository)
├── service.go          # Logica de negocio
└── factory.go          # Criacao de entidades com validacao
```

### Heranca de Repositorio (forge-db)

Repositorios usam heranca via embedding do `core.IRepository`:

```go
type PostRepository struct {
    core.IRepository
}

func NewRepository(db database.IDatabase) IRepository {
    return &PostRepository{
        IRepository: core.NewRepository("posts", db),
    }
}

func (r *PostRepository) FindBySlug(ctx context.Context, slug string) (*Post, error) {
    var p Post
    err := r.QueryOne(ctx, &p, "FROM posts WHERE slug = $1 AND status = 'published'", slug)
    return &p, err
}
```

## Templates

Usa [forge-template](https://github.com/devalexandre/forge-template) com a seguinte convencao:

```
web/templates/
├── layouts/
│   └── base.html           # {{define "base"}} — estrutura HTML, <head>, footer
├── partials/
│   ├── nav.html             # {{define "nav"}} — navegacao + toggle tema
│   ├── flash.html           # {{define "flash"}} — mensagens flash
│   ├── post-card.html       # {{define "post-card"}} — card de post
│   ├── post-list.html       # {{define "post-list"}} — lista com infinite scroll
│   ├── comment-list.html    # {{define "comment-list"}} + {{define "comment-item"}}
│   ├── comment-form.html    # {{define "comment-form"}} — formulario HTMX
│   ├── search-results.html  # {{define "search-results"}} — dropdown de busca
│   └── pagination.html      # {{define "pagination"}} — botao load more
├── components/
│   └── head.html            # {{block "head"}} — extras no <head>
└── pages/
    ├── home.html            # {{define "content"}} — pagina inicial
    ├── post.html            # Detalhe do post + comentarios
    ├── archive.html         # Arquivo com filtro por tag
    ├── login.html           # Formulario de login
    ├── admin/
    │   ├── dashboard.html   # Tabela de posts + comentarios pendentes
    │   └── post-form.html   # Formulario de criar/editar post
    └── errors/
        ├── 404.html         # Pagina nao encontrada
        └── 500.html         # Erro interno
```

### Inicializacao

```go
// cmd/server/main.go
tmpl, _ := forgetemplate.New(forgetemplate.Config{
    Dir: "web/templates",
    BeforeRender: func(r *http.Request, data map[string]any) {
        forgecsrf.InjectTemplateData(r, data)  // injeta CSRFField e CSRFToken
    },
})
```

### Renderizacao

```go
// Pages — renderiza dentro do layout "base"
h.Tmpl.RenderPage(w, r, "home.html", data)
h.Tmpl.RenderPage(w, r, "admin/dashboard.html", data)

// Partials — renderiza standalone (respostas HTMX)
h.Tmpl.RenderPartial(w, r, "post-list.html", data)
h.Tmpl.RenderPartial(w, r, "search-results.html", data)
```

### FuncMap Default

| Funcao | Descricao |
|--------|-----------|
| `formatDate` | `*time.Time` → "Jan 02, 2006" |
| `formatDateTime` | `time.Time` → "Jan 02, 2006 15:04" |
| `truncate` | Trunca string com "..." |
| `safeHTML` | Retorna HTML sem escape |
| `currentYear` | Ano atual |
| `add` | Soma inteiros |
| `seq` | Gera sequencia [1..n] |
| `eq` | Compara strings |

## Tema Light/Dark (Dracula)

O blog suporta tema light (padrao) e dark com paleta [Dracula](https://draculatheme.com/).

- Toggle no nav (icone lua/sol)
- Persiste no `localStorage`
- Respeita `prefers-color-scheme` do sistema
- Sem flash of wrong theme (script bloqueante no `<head>`)
- HTMX partials herdam o tema automaticamente

### Tailwind Config

```js
// web/tailwind.config.js
module.exports = {
  darkMode: 'class',    // classe "dark" no <html>
  theme: {
    extend: {
      colors: {
        dracula: {
          bg: '#282a36', current: '#44475a', fg: '#f8f8f2',
          comment: '#6272a4', purple: '#bd93f9', pink: '#ff79c6',
          green: '#50fa7b', red: '#ff5555', yellow: '#f1fa8c',
          cyan: '#8be9fd', orange: '#ffb86c',
        },
      },
    },
  },
}
```

### CSS Custom Properties (.prose)

O conteudo dos posts usa `.prose` com CSS vars que trocam automaticamente:

```css
:root { --prose-body: theme('colors.gray.800'); --prose-link: theme('colors.blue.600'); }
.dark  { --prose-body: #f8f8f2; --prose-link: #bd93f9; }
```

## Rotas

### Publicas

| Metodo | Path | Descricao |
|--------|------|-----------|
| `GET` | `/` | Home — ultimos posts com infinite scroll |
| `GET` | `/posts/{slug}` | Detalhe do post com comentarios |
| `GET` | `/archive` | Arquivo com filtro por tag |
| `GET` | `/search` | Pagina de busca |
| `POST` | `/posts/{slug}/comments` | Enviar comentario (HTMX) |

### HTMX Partials

| Metodo | Path | Descricao |
|--------|------|-----------|
| `GET` | `/partials/posts?page=N` | Load more posts (infinite scroll) |
| `GET` | `/partials/search-results?q=X` | Dropdown de busca em tempo real |

### Auth

| Metodo | Path | Descricao |
|--------|------|-----------|
| `GET` | `/login` | Pagina de login |
| `POST` | `/login` | Autenticar |
| `POST` | `/logout` | Encerrar sessao |

### Admin (requer auth)

| Metodo | Path | Descricao |
|--------|------|-----------|
| `GET` | `/admin` | Dashboard — posts + comentarios pendentes |
| `GET` | `/admin/posts/new` | Formulario novo post |
| `POST` | `/admin/posts` | Criar post |
| `GET` | `/admin/posts/{id}/edit` | Formulario editar post |
| `PUT` | `/admin/posts/{id}` | Atualizar post |
| `DELETE` | `/admin/posts/{id}` | Deletar post |
| `POST` | `/admin/comments/{id}/approve` | Aprovar comentario |
| `DELETE` | `/admin/comments/{id}` | Deletar comentario |

## Padroes HTMX

**Busca em tempo real:**
```html
<input hx-get="/partials/search-results"
       hx-trigger="input changed delay:300ms"
       hx-target="#search-results">
```

**Infinite scroll:**
```html
<div hx-get="/partials/posts?page=2"
     hx-trigger="revealed"
     hx-swap="outerHTML">
```

**Comentario inline:**
```html
<form hx-post="/posts/{slug}/comments"
      hx-target="#comment-feedback"
      hx-swap="innerHTML">
```

**Delete com confirmacao:**
```html
<button hx-delete="/admin/posts/{id}"
        hx-target="#post-row-{id}"
        hx-swap="outerHTML"
        hx-confirm="Tem certeza?">
```

## Middleware Stack

```go
r.Use(middleware.RequestID)
r.Use(middleware.RealIP)
r.Use(middleware.Logger)
r.Use(middleware.Recoverer)
r.Use(middleware.Compress(5))
r.Use(session.LoadAndSave)
r.Use(forgecsrf.New(forgecsrf.Config{...}))   // forge-http CSRF
r.Use(forgemw.MethodOverride)                  // forge-http PUT/DELETE via _method
```

## Makefile

```bash
make dev              # Docker dev com hot reload
make dev-local        # Dev local com air
make docker-up        # Docker producao
make docker-down      # Parar containers
make migrate-up       # Executar migracoes
make migrate-down     # Reverter ultima migracao
make migrate-create   # Criar nova migracao
make tailwind         # Watch Tailwind CSS
make tailwind-build   # Build CSS minificado
make clean            # Limpar tmp/ e volumes dev
```

## Variaveis de Ambiente

| Variavel | Padrao | Descricao |
|----------|--------|-----------|
| `PORT` | `8080` | Porta do servidor |
| `DATABASE_URL` | `postgres://blog:blog@localhost:5432/blog?sslmode=disable` | PostgreSQL |
| `CSRF_KEY` | `32-byte-long-auth-key-goes-here!` | Chave CSRF (32 bytes) |
| `APP_ENV` | `development` | `development` ou `production` |

## Licenca

MIT
