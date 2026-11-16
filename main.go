package main

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"os"

	// "strings"

	"github.com/axfrancis/go-resume"
)

//go:embed templates/* static/*
var assets embed.FS

var templates = template.Must(template.ParseFS(assets, "templates/*.html", "templates/pages/*.html"))

type Page struct {
	Title       string
	Description string
	Template    string
}

type PublishDate struct {
	Year  int
	Month int
	Day   int
}

type BlogPost struct {
	Page      Page
	Published PublishDate
}

type BlogPosts struct {
	Page  Page
	Posts []BlogPost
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
		},
		"gst": {
			Title:       "Anthony Francis | Case Study - \"Pollie\" POS Complex GST Logic",
			Description: "Handling an unusual situation where an item is GST-exclusive, but a fee applied to it is GST-inclusive.",
			Template:    "gst-cs",
		},
		"valet": {
			Title:       "Anthony Francis | Case Study - Click & Collect App \"Valet\" Feature",
			Description: "An investigation into how best to reduce customer waiting time when collectiong orders.",
			Template:    "valet-cs",
		},
		"replatform": {
			Title:       "Anthony Francis | Case Study - Click & Collect App Replatform",
			Description: "A full replatform from a Cordova web-based app, to a React Native solution with AWS back-end.",
			Template:    "replatform-cs",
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

	http.HandleFunc("/blog/", func(w http.ResponseWriter, r *http.Request) {
		// path := strings.TrimPrefix(r.URL.Path, "/blog/")
		page := BlogPosts{
			Page: Page{
				Title:       "Blog",
				Description: "Blog",
				Template:    "blog",
			},
			Posts: []BlogPost{
				{
					Page: Page{
						Title:       "Post 1",
						Description: "Post 1",
						Template:    "gst-cs",
					},
					Published: PublishDate{
						Year:  2026,
						Month: 10,
						Day:   3,
					},
				},
			},
		}

		if err := templates.ExecuteTemplate(w, page.Page.Template, page); err != nil {
			fmt.Printf("%s template error: %v\n", page.Page.Template, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	http.HandleFunc("/", pageHandler(pages["home"]))

	fmt.Println("Listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}
