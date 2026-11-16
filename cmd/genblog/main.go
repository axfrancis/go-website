// Command genblog writes blog_gen.go from the Markdown posts in blog/.
// Run it from the module root, usually via `go generate`.
package main

import (
	"log"
	"os"

	"github.com/axfrancis/go-website/internal/blogen"
)

func main() {
	src, err := blogen.Generate("blog")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("blog_gen.go", src, 0o644); err != nil {
		log.Fatal(err)
	}
}
