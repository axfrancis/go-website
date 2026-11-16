package main

import (
	"bytes"
	"encoding/xml"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/axfrancis/go-website/internal/blogen"
)

func TestBlogGenUpToDate(t *testing.T) {
	want, err := blogen.Generate("blog")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("blog_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("blog_gen.go is out of date with blog/*.md; run `go generate`")
	}
}

func TestVisiblePostsHidesDrafts(t *testing.T) {
	all := []Post{{Slug: "a"}, {Slug: "b", Draft: true}}
	if got := visiblePosts(all, false); len(got) != 1 || got[0].Slug != "a" {
		t.Fatalf("drafts hidden: got %+v", got)
	}
	if got := visiblePosts(all, true); len(got) != 2 {
		t.Fatalf("drafts shown: got %+v", got)
	}
}

func TestBlogRoutes(t *testing.T) {
	if len(posts) == 0 {
		t.Skip("no posts")
	}
	mux := http.NewServeMux()
	registerBlog(mux, false)

	first := visiblePosts(posts, false)[0]
	tests := []struct {
		path     string
		status   int
		contains string
	}{
		{"/blog", http.StatusOK, html.EscapeString(first.Title)},
		{"/blog/", http.StatusMovedPermanently, ""},
		{first.Path(), http.StatusOK, "<h1>" + html.EscapeString(first.Title) + "</h1>"},
		{"/blog/no-such-post", http.StatusNotFound, ""},
		{"/blog/rss.xml", http.StatusOK, "<rss version=\"2.0\">"},
		{"/case-studies", http.StatusMovedPermanently, ""},
		{"/case-studies/gst", http.StatusMovedPermanently, ""},
		{"/case-studies/nope", http.StatusNotFound, ""},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", tt.path, nil))
		if rec.Code != tt.status {
			t.Errorf("%s: status %d, want %d", tt.path, rec.Code, tt.status)
		}
		body, _ := io.ReadAll(rec.Body)
		if tt.contains != "" && !strings.Contains(string(body), tt.contains) {
			t.Errorf("%s: body missing %q", tt.path, tt.contains)
		}
	}
}

func TestCaseStudyRedirectsPointAtPosts(t *testing.T) {
	published := map[string]bool{}
	for _, p := range visiblePosts(posts, false) {
		published[p.Slug] = true
	}
	for name, slug := range caseStudyRedirects {
		if !published[slug] {
			t.Errorf("/case-studies/%s redirects to missing post %q", name, slug)
		}
	}
}

func TestRSSFeed(t *testing.T) {
	list := []Post{{
		Slug:        "hello",
		Title:       "Hello & welcome",
		Description: "First post",
		Date:        time.Date(2026, 10, 3, 0, 0, 0, 0, time.UTC),
	}}
	out, err := rssFeed(list)
	if err != nil {
		t.Fatal(err)
	}
	var feed rss
	if err := xml.Unmarshal(out, &feed); err != nil {
		t.Fatalf("feed is not valid XML: %v", err)
	}
	if len(feed.Channel.Items) != 1 {
		t.Fatalf("got %d items, want 1", len(feed.Channel.Items))
	}
	item := feed.Channel.Items[0]
	if item.Title != "Hello & welcome" || item.Link != siteURL+"/blog/hello" {
		t.Errorf("unexpected item %+v", item)
	}
	if item.PubDate != "Sat, 03 Oct 2026 00:00:00 +0000" {
		t.Errorf("pubDate = %q", item.PubDate)
	}
}
