package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"englea/internal/api"
	"englea/internal/store"

	"github.com/gin-gonic/gin"
)

type testServer struct {
	t      *testing.T
	router *gin.Engine
	store  *store.Store
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)
	st, err := store.Open(filepath.Join(t.TempDir(), "englea-test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return &testServer{t: t, router: api.NewRouter(st, nil), store: st}
}

func (ts *testServer) do(method, path string, body any) *httptest.ResponseRecorder {
	ts.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			ts.t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	ts.router.ServeHTTP(w, req)
	return w
}

func (ts *testServer) doRaw(method, path, body string) *httptest.ResponseRecorder {
	ts.t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	ts.router.ServeHTTP(w, req)
	return w
}

func decodeJSON[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if len(w.Body.Bytes()) > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode response %q: %v", w.Body.String(), err)
		}
	}
	return out
}

func expectStatus(t *testing.T, w *httptest.ResponseRecorder, status int) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status = %d, want %d, body = %s", w.Code, status, w.Body.String())
	}
}

func expectError(t *testing.T, w *httptest.ResponseRecorder, status int, contains string) {
	t.Helper()
	expectStatus(t, w, status)
	body := decodeJSON[map[string]string](t, w)
	msg, ok := body["error"]
	if !ok || msg == "" {
		t.Fatalf("expected error message, body = %s", w.Body.String())
	}
	if contains != "" && !strings.Contains(msg, contains) {
		t.Fatalf("error %q does not contain %q", msg, contains)
	}
}

func mustCreateDeck(t *testing.T, ts *testServer, name string) store.Deck {
	t.Helper()
	w := ts.do(http.MethodPost, "/api/decks", map[string]any{"name": name})
	expectStatus(t, w, http.StatusCreated)
	return decodeJSON[store.Deck](t, w)
}

type createWordResponse struct {
	Word   store.Word `json:"word"`
	Merged bool       `json:"merged"`
}

func mustCreateWord(t *testing.T, ts *testServer, deckID int64, input store.WordInput) store.Word {
	t.Helper()
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deckID)+"/words", input)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("create word status = %d, body = %s", w.Code, w.Body.String())
	}
	return decodeJSON[createWordResponse](t, w).Word
}

func mustCreateField(t *testing.T, ts *testServer, deckID int64, input store.CreateFieldInput) store.CustomField {
	t.Helper()
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deckID)+"/custom-fields", input)
	expectStatus(t, w, http.StatusCreated)
	return decodeJSON[store.CustomField](t, w)
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func strPtr(s string) *string                         { return &s }
func i64Ptr(v int64) *int64                           { return &v }
func boolPtr(b bool) *bool                            { return &b }
func fieldTypePtr(v store.FieldType) *store.FieldType { return &v }
