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

func pageHandler(page Page) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := templates.ExecuteTemplate(w, page.Template, page); err != nil {
			fmt.Printf("%s template error: %v\n", page.Template, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	pages := map[string]Page{
		"home": {
			Title:       "Anthony Francis | Senior Software Engineer | Melbourne, AU",
			Description: "Senior Software Developer with over a decade of experience architecting, transforming, and maintaining high-availability websites, servers & apps",
			Template:    "home",
			Path:        "/",
		},
		"gst": {
			Title:       "Anthony Francis | Case Study - \"Pollie\" POS Complex GST Logic",
			Description: "Handling an unusual situation where an item is GST-exclusive, but a fee applied to it is GST-inclusive.",
			Template:    "gst-cs",
			Path:        "/case-studies/gst",
		},
		"valet": {
			Title:       "Anthony Francis | Case Study - Click & Collect App \"Valet\" Feature",
			Description: "An investigation into how best to reduce customer waiting time when collectiong orders.",
			Template:    "valet-cs",
			Path:        "/case-studies/valet",
		},
		"replatform": {
			Title:       "Anthony Francis | Case Study - Click & Collect App Replatform",
			Description: "A full replatform from a Cordova web-based app, to a React Native solution with AWS back-end.",
			Template:    "replatform-cs",
			Path:        "/case-studies/replatform",
		},
	}

	http.Handle("/static/",
		http.FileServer(http.FS(assets)),
	)

	http.HandleFunc("/resume", resume.Resume)

	http.HandleFunc("/case-studies", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/#case-studies", http.StatusMovedPermanently)
	})
	http.HandleFunc("/case-studies/gst", pageHandler(pages["gst"]))
	http.HandleFunc("/case-studies/valet", pageHandler(pages["valet"]))
	http.HandleFunc("/case-studies/replatform", pageHandler(pages["replatform"]))

	// SHOW_DRAFTS=1 shows draft posts; leave it unset in production.
	registerBlog(http.DefaultServeMux, os.Getenv("SHOW_DRAFTS") == "1")

	http.HandleFunc("/", pageHandler(pages["home"]))

	fmt.Println("Listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}
