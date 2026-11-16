package main

//go:generate go run ./cmd/genblog

import (
	"encoding/xml"
	"html/template"
	"log/slog"
	"net/http"
	"time"
)

// Post is one blog post. The list of posts lives in blog_gen.go, which is
// generated from blog/*.md by `go generate`.
type Post struct {
	Slug        string
	Title       string
	Description string
	Date        time.Time
	Draft       bool
	CaseStudy   bool
	Where       string
	When        string
	HTML        template.HTML
}

func (p Post) Path() string { return "/blog/" + p.Slug }

// Published is the post date as shown on the site.
func (p Post) Published() string { return p.Date.Format(time.DateOnly) }

func (p Post) Page() Page {
	return Page{
		Title:       "Anthony Francis | " + p.Title,
		Description: p.Description,
		Template:    "post",
		Path:        p.Path(),
	}
}

type blogListData struct {
	Page  Page
	Posts []Post
}

type postData struct {
	Page Page
	Post Post
}

// visiblePosts returns posts in display order, leaving out drafts unless
// showDrafts is set.
func visiblePosts(all []Post, showDrafts bool) []Post {
	visible := make([]Post, 0, len(all))
	for _, p := range all {
		if p.Draft && !showDrafts {
			continue
		}
		visible = append(visible, p)
	}
	return visible
}

// caseStudies returns the posts marked caseStudy, in display order.
func caseStudies(list []Post) []Post {
	var out []Post
	for _, p := range list {
		if p.CaseStudy {
			out = append(out, p)
		}
	}
	return out
}

// caseStudyRedirects maps the old /case-studies/{name} URLs to post slugs.
var caseStudyRedirects = map[string]string{
	"gst":        "pollie-pos-gst-logic",
	"valet":      "click-and-collect-valet",
	"replatform": "click-and-collect-replatform",
}

func registerBlog(mux *http.ServeMux, showDrafts bool) {
	mux.HandleFunc("/case-studies", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/#case-studies", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /case-studies/{name}", func(w http.ResponseWriter, r *http.Request) {
		slug, ok := caseStudyRedirects[r.PathValue("name")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/blog/"+slug, http.StatusMovedPermanently)
	})

	list := visiblePosts(posts, showDrafts)
	bySlug := make(map[string]Post, len(list))
	for _, p := range list {
		bySlug[p.Slug] = p
	}

	listPage := blogListData{
		Page: Page{
			Title:       "Anthony Francis | Blog",
			Description: "Writing by Anthony Francis, a senior software developer in Melbourne, AU.",
			Template:    "blog-list",
			Path:        "/blog",
		},
		Posts: list,
	}

	mux.HandleFunc("GET /blog", func(w http.ResponseWriter, r *http.Request) {
		render(w, listPage.Page.Template, listPage)
	})
	mux.HandleFunc("GET /blog/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/blog", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /blog/{slug}", func(w http.ResponseWriter, r *http.Request) {
		p, ok := bySlug[r.PathValue("slug")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		render(w, "post", postData{Page: p.Page(), Post: p})
	})

	feed, err := rssFeed(list)
	if err != nil {
		panic(err)
	}
	mux.HandleFunc("GET /blog/rss.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
		w.Write(feed)
	})
}

func render(w http.ResponseWriter, name string, data any) {
	if err := templates.ExecuteTemplate(w, name, data); err != nil {
		slog.Error("template error", "template", name, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

type rss struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string  `xml:"title"`
	Link        string  `xml:"link"`
	GUID        rssGUID `xml:"guid"`
	PubDate     string  `xml:"pubDate"`
	Description string  `xml:"description"`
}

type rssGUID struct {
	IsPermaLink bool   `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

// rssFeed builds the RSS 2.0 feed for the given posts. It is built once at
// startup since posts are compiled in.
func rssFeed(list []Post) ([]byte, error) {
	feed := rss{
		Version: "2.0",
		Channel: rssChannel{
			Title:       "Anthony Francis",
			Link:        siteURL + "/blog",
			Description: "Writing by Anthony Francis, a senior software developer in Melbourne, AU.",
			Language:    "en-au",
		},
	}
	for _, p := range list {
		link := siteURL + p.Path()
		feed.Channel.Items = append(feed.Channel.Items, rssItem{
			Title:       p.Title,
			Link:        link,
			GUID:        rssGUID{IsPermaLink: true, Value: link},
			PubDate:     p.Date.Format(time.RFC1123Z),
			Description: p.Description,
		})
	}
	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), out...), nil
}
