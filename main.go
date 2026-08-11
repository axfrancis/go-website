package main

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"os"

	"github.com/axfrancis/go-resume"
)

//go:embed templates/* static/*
var assets embed.FS

var templates = template.Must(template.ParseFS(assets, "templates/*"))

type Page struct {
	Title string
}

func home(w http.ResponseWriter, r *http.Request) {
	data := Page{
		Title: "Anthony Francis | Senior Software Engineer | Melbourne, AU",
	}
	if err := templates.ExecuteTemplate(w, "home", data); err != nil {
		fmt.Printf("template error: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	http.Handle("/static/",
		http.FileServer(http.FS(assets)),
	)
	http.HandleFunc("/resume", resume.Resume)
	http.HandleFunc("/case-studies", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/#case-studies", http.StatusMovedPermanently)
	})
	http.HandleFunc("/", home)

	fmt.Println("Listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}
