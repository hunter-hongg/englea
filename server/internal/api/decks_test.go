package api_test

import (
	"net/http"
	"strings"
	"testing"

	"englea/internal/store"
)

func TestDeckListCreateAndOrdering(t *testing.T) {
	ts := newTestServer(t)

	w := ts.do(http.MethodGet, "/api/decks", nil)
	expectStatus(t, w, http.StatusOK)
	if got := strings.TrimSpace(w.Body.String()); got != "[]" {
		t.Fatalf("empty deck list body = %q, want []", got)
	}

	first := mustCreateDeck(t, ts, "  四级词汇  ")
	if first.ID == 0 || first.Name != "四级词汇" || first.WordCount != 0 || first.CreatedAt == "" {
		t.Fatalf("unexpected created deck: %+v", first)
	}
	second := mustCreateDeck(t, ts, "CELPIP")

	w = ts.do(http.MethodGet, "/api/decks", nil)
	expectStatus(t, w, http.StatusOK)
	decks := decodeJSON[[]store.Deck](t, w)
	if len(decks) != 2 {
		t.Fatalf("len(decks) = %d, want 2", len(decks))
	}
	if decks[0].ID != second.ID || decks[1].ID != first.ID {
		t.Fatalf("decks not ordered newest first: %+v", decks)
	}
}

func TestDeckNameValidationAndRename(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Deck A")
	other := mustCreateDeck(t, ts, "Deck B")

	expectError(t, ts.do(http.MethodPost, "/api/decks", map[string]any{"name": "   "}), http.StatusBadRequest, "不能为空")
	expectError(t, ts.do(http.MethodPost, "/api/decks", map[string]any{"name": "deck a"}), http.StatusConflict, "已存在")
	expectError(t, ts.do(http.MethodPost, "/api/decks", map[string]any{"name": "DECK A"}), http.StatusConflict, "已存在")

	w := ts.do(http.MethodPatch, "/api/decks/"+itoa(deck.ID), map[string]any{"name": "Deck A Renamed"})
	expectStatus(t, w, http.StatusOK)
	renamed := decodeJSON[store.Deck](t, w)
	if renamed.Name != "Deck A Renamed" || renamed.CreatedAt != deck.CreatedAt {
		t.Fatalf("unexpected renamed deck: %+v", renamed)
	}

	expectError(t, ts.do(http.MethodPatch, "/api/decks/"+itoa(deck.ID), map[string]any{"name": "  "}), http.StatusBadRequest, "不能为空")
	expectError(t, ts.do(http.MethodPatch, "/api/decks/"+itoa(deck.ID), map[string]any{"name": "deck b"}), http.StatusConflict, "已存在")
	expectStatus(t, ts.do(http.MethodPatch, "/api/decks/"+itoa(deck.ID), map[string]any{"name": "Deck A"}), http.StatusOK)

	// Renaming to its own name ignoring case is allowed.
	w = ts.do(http.MethodPatch, "/api/decks/"+itoa(other.ID), map[string]any{"name": "deck b"})
	expectStatus(t, w, http.StatusOK)

	expectError(t, ts.do(http.MethodPatch, "/api/decks/999999", map[string]any{"name": "nope"}), http.StatusNotFound, "词库不存在")
	expectError(t, ts.do(http.MethodPatch, "/api/decks/abc", map[string]any{"name": "nope"}), http.StatusBadRequest, "无效")
}

func TestDeckDeleteCascadesAndIsolates(t *testing.T) {
	ts := newTestServer(t)
	keep := mustCreateDeck(t, ts, "Keep")
	drop := mustCreateDeck(t, ts, "Drop")

	wordKeep := mustCreateWord(t, ts, keep.ID, store.WordInput{
		Spelling: "keep", Senses: []store.SenseInput{{Pos: "v.", Definition: "保持"}},
	})
	wordDrop := mustCreateWord(t, ts, drop.ID, store.WordInput{
		Spelling: "drop", Senses: []store.SenseInput{{Pos: "v.", Definition: "丢弃"}},
	})
	fieldDrop := mustCreateField(t, ts, drop.ID, store.CreateFieldInput{Name: "例句", Type: "text"})

	w := ts.do(http.MethodDelete, "/api/decks/"+itoa(drop.ID), nil)
	expectStatus(t, w, http.StatusNoContent)

	expectError(t, ts.do(http.MethodGet, "/api/words/"+itoa(wordDrop.ID), nil), http.StatusNotFound, "单词不存在")
	expectError(t, ts.do(http.MethodGet, "/api/decks/"+itoa(drop.ID)+"/custom-fields", nil), http.StatusNotFound, "词库不存在")
	expectError(t, ts.do(http.MethodDelete, "/api/custom-fields/"+itoa(fieldDrop.ID), nil), http.StatusNotFound, "自定义字段不存在")

	w = ts.do(http.MethodGet, "/api/words/"+itoa(wordKeep.ID), nil)
	expectStatus(t, w, http.StatusOK)

	w = ts.do(http.MethodGet, "/api/decks", nil)
	decks := decodeJSON[[]store.Deck](t, w)
	if len(decks) != 1 || decks[0].ID != keep.ID || decks[0].WordCount != 1 {
		t.Fatalf("unexpected decks after delete: %+v", decks)
	}

	expectError(t, ts.do(http.MethodDelete, "/api/decks/"+itoa(drop.ID), nil), http.StatusNotFound, "词库不存在")
}

func TestUnknownAPIRouteReturnsJSON(t *testing.T) {
	ts := newTestServer(t)
	expectError(t, ts.do(http.MethodGet, "/api/nope", nil), http.StatusNotFound, "接口不存在")
}
