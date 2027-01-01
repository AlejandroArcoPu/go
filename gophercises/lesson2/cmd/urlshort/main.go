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
	yamlFile := flag.String("yaml", "", "Specify a YAML file")
	jsonFile := flag.String("json", "", "Specify a JSON file")
	paths := map[string]string{"/shop": "https://www.amazon.com/", "/social": "https://x.com"}
	flag.Parse()

	mux := initMux()
	handler := urlshort.MapHandler(paths, mux)

	if *yamlFile != "" {
		yaml, err := os.ReadFile(*yamlFile)
		if err != nil {
			log.Fatalf("YAML filed can't be opened: %v", err)
		}
		handler, err = urlshort.YAMLHandler(yaml, handler)
		if err != nil {
			log.Fatalf("YAMLHandler has an error: %v", err)
		}
	}

	if *jsonFile != "" {
		data, err := os.ReadFile(*jsonFile)
		if err != nil {
			log.Fatalf("JSON filed can't be opened: %v", err)
		}
		handler, err = urlshort.JSONHandler(data, handler)
		if err != nil {
			log.Fatalf("JSONHandler has an error: %v", err)
		}
	}

	log.Fatal(http.ListenAndServe(":8080", handler))
}

func initMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", hello)
	return mux
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello, World!")
}
