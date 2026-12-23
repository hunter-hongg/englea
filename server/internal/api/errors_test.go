package api_test

import (
	"net/http"
	"testing"
)

func TestMalformedRequestBodiesAreRejected(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")

	paths := []string{
		"/api/decks",
		"/api/decks/" + itoa(deck.ID) + "/custom-fields",
		"/api/decks/" + itoa(deck.ID) + "/words",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			expectError(t, ts.doRaw(http.MethodPost, path, "{not json"), http.StatusBadRequest, "请求格式无效")
			expectError(t, ts.doRaw(http.MethodPost, path, ""), http.StatusBadRequest, "请求格式无效")
		})
	}
}

func TestInvalidPathIDsAreRejected(t *testing.T) {
	ts := newTestServer(t)

	cases := []struct{ method, path string }{
		{http.MethodPatch, "/api/decks/abc"},
		{http.MethodDelete, "/api/decks/0"},
		{http.MethodGet, "/api/decks/-1/custom-fields"},
		{http.MethodGet, "/api/decks/abc/words"},
		{http.MethodGet, "/api/words/abc"},
		{http.MethodDelete, "/api/words/0"},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			expectError(t, ts.do(tc.method, tc.path, nil), http.StatusBadRequest, "无效的 ID")
		})
	}
}
