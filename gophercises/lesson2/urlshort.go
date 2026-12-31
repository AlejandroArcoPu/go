package urlshort

import (
	"encoding/json"
	"net/http"

	"github.com/goccy/go-yaml"
)

func MapHandler(pathsToUrls map[string]string, fallback http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if url, ok := pathsToUrls[r.URL.Path]; ok {
			http.Redirect(w, r, url, http.StatusFound)
			return
		}
		fallback.ServeHTTP(w, r)
	}
}

type pathUrl struct {
	Path string `yaml:"path" json:"path"`
	Url  string `yaml:"url" json:"url"`
}

func parseYaml(data []byte) (pathsToUrls []pathUrl, err error) {
	err = yaml.Unmarshal(data, &pathsToUrls)
	if err != nil {
		return nil, err
	}
	return pathsToUrls, nil
}

func buildMap(pathToUrls []pathUrl) map[string]string {
	if len(pathToUrls) <= 0 {
		return nil
	}
	pathMap := make(map[string]string, len(pathToUrls))
	for _, path := range pathToUrls {
		pathMap[path.Path] = path.Url
	}
	return pathMap
}

func YAMLHandler(data []byte, fallback http.Handler) (http.HandlerFunc, error) {
	parsedYaml, err := parseYaml(data)
	if err != nil {
		return nil, err
	}

	pathMap := buildMap(parsedYaml)
	return MapHandler(pathMap, fallback), nil
}

func parseJson(data []byte) (pathsToUrl []pathUrl, err error) {
	err = json.Unmarshal(data, &pathsToUrl)
	if err != nil {
		return nil, err
	}
	return
}

func JSONHandler(data []byte, fallback http.Handler) (http.HandlerFunc, error) {
	parsedJson, err := parseJson(data)
	if err != nil {
		return nil, err
	}
	pathMap := buildMap(parsedJson)
	return MapHandler(pathMap, fallback), nil
}
