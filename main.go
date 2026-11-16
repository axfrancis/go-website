package main

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"os"

	"github.com/axfrancis/go-resume"
)

//go:embed templates static/fonts/*.woff2
var assets embed.FS

var templates = template.Must(template.ParseFS(assets, "templates/*.html", "templates/pages/*.html"))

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

	home := homeData{
		Page: Page{
			Title:       "Anthony Francis | Senior Software Engineer | Melbourne, AU",
			Description: "Senior Software Developer with over a decade of experience architecting, transforming, and maintaining high-availability websites, servers & apps",
			Template:    "home",
			Path:        "/",
		},
		CaseStudies: caseStudies(visiblePosts(posts, showDrafts)),
	}

	http.Handle("/static/",
		http.FileServer(http.FS(assets)),
	)

	http.HandleFunc("/resume", resume.Resume)

	registerBlog(http.DefaultServeMux, showDrafts)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		render(w, home.Page.Template, home)
	})

	fmt.Println("Listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}
