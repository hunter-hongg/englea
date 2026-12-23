package api_test

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"

	"englea/internal/api"
	"englea/internal/store"

	"github.com/gin-gonic/gin"
)

func newServerWithStatic(t *testing.T, static fs.FS) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	st, err := store.Open(filepath.Join(t.TempDir(), "englea-static.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return api.NewRouter(st, static)
}

func get(router *gin.Engine, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestSPAFallbackServesIndex(t *testing.T) {
	index := "<html>englea</html>"
	static := fstest.MapFS{
		"index.html":  {Data: []byte(index)},
		"assets/a.js": {Data: []byte("console.log(1)")},
	}
	router := newServerWithStatic(t, static)

	// Existing asset is served as-is.
	w := get(router, "/assets/a.js")
	if w.Code != http.StatusOK || w.Body.String() != "console.log(1)" {
		t.Fatalf("asset response = %d %q", w.Code, w.Body.String())
	}

	// Unknown non-API path falls back to the SPA entry page.
	for _, path := range []string{"/", "/decks/42", "/deep/unknown/route"} {
		w = get(router, path)
		if w.Code != http.StatusOK || w.Body.String() != index {
			t.Fatalf("fallback %q = %d %q", path, w.Code, w.Body.String())
		}
	}

	// Unknown API path never falls back.
	w = get(router, "/api/nope")
	if w.Code != http.StatusNotFound || w.Body.String() == index {
		t.Fatalf("api 404 = %d %q", w.Code, w.Body.String())
	}
}

func TestMissingFrontendBuildReports503(t *testing.T) {
	// Production always passes a non-nil embedded FS; an unbuilt frontend shows up
	// as that FS having no index.html.
	router := newServerWithStatic(t, fstest.MapFS{})

	w := get(router, "/")
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", w.Code)
	}
}
