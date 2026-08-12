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
	Title       string
	Description string
}

func home(w http.ResponseWriter, r *http.Request) {
	data := Page{
		Title:       "Anthony Francis | Senior Software Engineer | Melbourne, AU",
		Description: "Senior Software Developer with over a decade of experience architecting, transforming, and maintaining high-availability websites, servers & apps",
	}
	if err := templates.ExecuteTemplate(w, "home", data); err != nil {
		fmt.Printf("home template error: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func posCS(w http.ResponseWriter, r *http.Request) {
	data := Page{
		Title:       "Anthony Francis | Case Study - \"Pollie\" POS Complex GST Logic",
		Description: "Handling an unusual situation where an item is GST-exclusive, but a fee applied to it is GST-inclusive.",
	}
	if err := templates.ExecuteTemplate(w, "gst-cs", data); err != nil {
		fmt.Printf("posCS template error: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func valetCS(w http.ResponseWriter, r *http.Request) {
	data := Page{
		Title:       "Anthony Francis | Case Study - Click & Collect App \"Valet\" Feature",
		Description: "An investigation into how best to reduce customer waiting time when collectiong orders.",
	}
	if err := templates.ExecuteTemplate(w, "valet-cs", data); err != nil {
		fmt.Printf("valetCS template error: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func replatformCS(w http.ResponseWriter, r *http.Request) {
	data := Page{
		Title:       "Anthony Francis | Case Study - Click & Collect App Replatform",
		Description: "A full replatform from a Cordova web-based app, to a React Native solution with AWS back-end.",
	}
	if err := templates.ExecuteTemplate(w, "replatform-cs", data); err != nil {
		fmt.Printf("replatformCS template error: %v\n", err)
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
	http.HandleFunc("/case-studies/gst", posCS)
	http.HandleFunc("/case-studies/valet", valetCS)
	http.HandleFunc("/case-studies/replatform", replatformCS)
	http.HandleFunc("/", home)

	fmt.Println("Listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}
