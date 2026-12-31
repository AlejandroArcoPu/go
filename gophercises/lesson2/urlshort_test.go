package urlshort

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

type TestHandler struct {
	calls int
}

func (t *TestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	t.calls++
	fmt.Fprint(w, "Hello, World!")
}

func TestMapHandler(t *testing.T) {
	t.Run("path exist should redirect", func(t *testing.T) {
		paths := map[string]string{"/shop": "https://www.amazon.com/", "/social": "https://x.com"}
		request := httptest.NewRequest("GET", "/shop", nil)
		response := httptest.NewRecorder()
		fallbackHand := TestHandler{}

		MapHandler(paths, &fallbackHand).ServeHTTP(response, request)

		statusCode := response.Code
		location := response.Header().Get("Location")

		assertFallbackCalled(t, fallbackHand.calls, 0)
		assertRedirect(t, statusCode, location, "https://www.amazon.com/")
	})

	t.Run("path doesn't exist fallback will be called", func(t *testing.T) {
		paths := map[string]string{}
		request := httptest.NewRequest("GET", "/fallback", nil)
		response := httptest.NewRecorder()
		fallbackHand := TestHandler{}

		MapHandler(paths, &fallbackHand).ServeHTTP(response, request)

		statusCode := response.Code

		assertFallbackCalled(t, fallbackHand.calls, 1)

		if statusCode != http.StatusOK {
			t.Errorf("got %d, want %d", statusCode, http.StatusOK)
		}

	})

}

func TestYAMLHandler(t *testing.T) {
	t.Run("throw an error when YAML invalid", func(t *testing.T) {
		yaml := `---
foo::1
`

		_, err := YAMLHandler([]byte(yaml), &TestHandler{})

		if err == nil {
			t.Error("expected an error but didn't get one")
		}

	})

	t.Run("redirect when YAML is valid and path found", func(t *testing.T) {
		yaml := `
- path: /shop
  url: "https://www.amazon.com/"
`
		request := httptest.NewRequest("GET", "/shop", nil)
		response := httptest.NewRecorder()
		fallbackHand := TestHandler{}

		handler, err := YAMLHandler([]byte(yaml), &fallbackHand)

		if err != nil {
			t.Fatalf("no error expected but got one")
		}

		handler.ServeHTTP(response, request)

		statusCode := response.Code
		location := response.Header().Get("Location")

		assertFallbackCalled(t, fallbackHand.calls, 0)
		assertRedirect(t, statusCode, location, "https://www.amazon.com/")

	})

	t.Run("call fallback when path not found", func(t *testing.T) {
		yaml := `
- path: /shop
  url: "https://www.amazon.com/"
`
		request := httptest.NewRequest("GET", "/what", nil)
		response := httptest.NewRecorder()
		fallbackHand := TestHandler{}

		handler, err := YAMLHandler([]byte(yaml), &fallbackHand)

		if err != nil {
			t.Fatalf("no error expected but got one")
		}

		handler.ServeHTTP(response, request)

		statusCode := response.Code

		assertFallbackCalled(t, fallbackHand.calls, 1)
		if statusCode != http.StatusOK {
			t.Errorf("got %d, want %d", statusCode, http.StatusOK)
		}
	})

}

func TestJSONHandler(t *testing.T) {
	t.Run("throw an error when JSON invalid", func(t *testing.T) {
		json := `{
	"foo: 1
}
`

		_, err := JSONHandler([]byte(json), &TestHandler{})

		if err == nil {
			t.Error("expected an error but didn't get one")
		}

	})

	t.Run("redirect when JSON is valid and path found", func(t *testing.T) {
		data := `[
	{
		"path": "/shop",
		"url": "https://www.amazon.com/"
	},
	{
		"path": "/social",
		"url": "https://x.com/"
	}
]`
		request := httptest.NewRequest("GET", "/shop", nil)
		response := httptest.NewRecorder()
		fallbackHand := TestHandler{}

		handler, err := JSONHandler([]byte(data), &fallbackHand)

		if err != nil {
			t.Fatalf("no error expected but got one")
		}

		handler.ServeHTTP(response, request)

		statusCode := response.Code
		location := response.Header().Get("Location")

		assertFallbackCalled(t, fallbackHand.calls, 0)
		assertRedirect(t, statusCode, location, "https://www.amazon.com/")

	})

	t.Run("call fallback when path not found", func(t *testing.T) {
		data := `[
	{
		"path": "/shop",
		"url": "https://www.amazon.com/"
	},
	{
		"path": "/social",
		"url": "https://x.com/"
	}
]`
		request := httptest.NewRequest("GET", "/what", nil)
		response := httptest.NewRecorder()
		fallbackHand := TestHandler{}

		handler, err := JSONHandler([]byte(data), &fallbackHand)

		if err != nil {
			t.Fatalf("no error expected but got one")
		}

		handler.ServeHTTP(response, request)

		statusCode := response.Code

		assertFallbackCalled(t, fallbackHand.calls, 1)
		if statusCode != http.StatusOK {
			t.Errorf("got %d, want %d", statusCode, http.StatusOK)
		}
	})

}

func assertRedirect(t testing.TB, statusCode int, location, want string) {
	t.Helper()

	if statusCode != http.StatusFound {
		t.Errorf("got %d, want %d", statusCode, http.StatusFound)
	}

	if location != want {
		t.Errorf("got %s, want %s", location, want)
	}

}

func assertFallbackCalled(t testing.TB, calls, want int) {
	t.Helper()

	if calls != want {
		t.Errorf("fallback calls: got %d, want %d", calls, want)
	}
}
