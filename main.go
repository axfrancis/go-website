package main

import (
	"bytes"
	"embed"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/axfrancis/go-resume"
)

//go:embed templates static/fonts/*.woff2
var assets embed.FS

// footerPostCount is how many of the latest posts the footer links to.
const footerPostCount = 3

// footerPosts are the latest posts, linked from every page's footer. newMux
// sets it before the server starts.
var footerPosts []Post

var templates = template.Must(template.New("").Funcs(template.FuncMap{
	"footerPosts": func() []Post { return footerPosts },
}).ParseFS(assets, "templates/*.html", "templates/pages/*.html"))

// siteURL is the public origin, used for canonical and Open Graph URLs.
const siteURL = "https://axf.id.au"

type Page struct {
	Title       string
	Description string
	Template    string
	Path        string
}

// URL is the page's absolute public URL.
func (p Page) URL() string {
	return siteURL + p.Path
}

type homeData struct {
	Page        Page
	CaseStudies []Post
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	// SHOW_DRAFTS=1 shows draft posts; leave it unset in production.
	showDrafts := os.Getenv("SHOW_DRAFTS") == "1"

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           newMux(showDrafts),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		// Generous enough for /resume, which builds a PDF per request.
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	slog.Info("listening", "addr", srv.Addr, "drafts", showDrafts)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

// newMux builds all of the site's routes.
func newMux(showDrafts bool) *http.ServeMux {
	mux := http.NewServeMux()

	home := homeData{
		Page: Page{
			Title:       "Anthony Francis | Senior Software Engineer | Melbourne, AU",
			Description: "Senior Software Developer with over a decade of experience architecting, transforming, and maintaining high-availability websites, servers & apps",
			Template:    "home",
			Path:        "/",
		},
		CaseStudies: caseStudies(visiblePosts(posts, showDrafts)),
	}
	footerPosts = latestPosts(visiblePosts(posts, showDrafts), footerPostCount)

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		render(w, http.StatusOK, home.Page.Template, home)
	})
	mux.Handle("GET /static/", staticHandler())
	mux.HandleFunc("GET /resume", resume.Resume)
	registerBlog(mux, showDrafts)

	// Anything not matched above.
	mux.HandleFunc("/", notFound)

	return mux
}

// staticHandler serves the embedded static files with a week-long cache and
// no directory listings.
func staticHandler() http.Handler {
	files := http.FileServer(http.FS(assets))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			notFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=604800")
		files.ServeHTTP(w, r)
	})
}

func notFound(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusNotFound, "not-found", Page{
		Title:       "Anthony Francis | Not found",
		Description: "This page doesn't exist.",
		Template:    "not-found",
		Path:        r.URL.Path,
	})
}

// render executes a template into a buffer first, so a template error gives
// a clean 500 page instead of half a page.
func render(w http.ResponseWriter, status int, name string, data any) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		slog.Error("template error", "template", name, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}
