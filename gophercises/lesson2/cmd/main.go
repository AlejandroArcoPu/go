package main

import (
	"fmt"
	"log"
	"net/http"

	urlshort "github.com/AlejandroArcoPu/go/gophercises/lesson2"
)

func main() {
	paths := map[string]string{"/shop": "https://www.amazon.com/", "/social": "https://x.com"}
	yaml := `
- path: /insta
  url: "https://instagram.com"

- path: /what
  url: "https://whatsapp.com"	
`
	mux := initMux()
	mapHandler := urlshort.MapHandler(paths, mux)
	yamlHandler, err := urlshort.YAMLHandler([]byte(yaml), mapHandler)
	if err != nil {
		log.Fatalf("Yaml Handler has an error: %v", err)
	}

	log.Fatal(http.ListenAndServe(":8080", yamlHandler))
}

func initMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", hello)
	return mux
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello, World!")
}
