package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	urlshort "github.com/AlejandroArcoPu/go/gophercises/lesson2"
)

func main() {
	yamlFile := flag.String("yamlFile", "paths.yaml", "Specify a YAML file")
	paths := map[string]string{"/shop": "https://www.amazon.com/", "/social": "https://x.com"}

	flag.Parse()
	yaml, err := os.ReadFile(*yamlFile)
	if err != nil {
		log.Fatalf("Yaml filed can't be opened: %v", err)
	}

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
