package api_test

import (
	"net/http"
	"testing"

	"englea/internal/store"
)

func TestCreateWordWithMultipleSensesAndNotes(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")
	other := mustCreateDeck(t, ts, "Other")

	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/words", store.WordInput{
		Spelling: "  run ",
		Senses: []store.SenseInput{
			{Pos: "v.", Definition: " 跑 "},
			{Pos: "v.", Definition: "经营"},
			{Pos: "n.", Definition: "跑步"},
		},
		Notes: []string{" run fast ", "   ", "及物/不及物均可"},
	})
	expectStatus(t, w, http.StatusCreated)
	resp := decodeJSON[createWordResponse](t, w)
	if resp.Merged {
		t.Fatalf("first create must not be merged")
	}
	word := resp.Word
	if word.Spelling != "run" || word.DeckID != deck.ID {
		t.Fatalf("unexpected word: %+v", word)
	}
	if len(word.Senses) != 3 {
		t.Fatalf("senses len = %d, want 3", len(word.Senses))
	}
	wantSenses := []store.Sense{
		{Pos: "v.", Definition: "跑"},
		{Pos: "v.", Definition: "经营"},
		{Pos: "n.", Definition: "跑步"},
	}
	for i, s := range wantSenses {
		if word.Senses[i] != s {
			t.Fatalf("sense[%d] = %+v, want %+v", i, word.Senses[i], s)
		}
	}
	if len(word.Notes) != 2 || word.Notes[0] != "run fast" || word.Notes[1] != "及物/不及物均可" {
		t.Fatalf("unexpected notes: %+v", word.Notes)
	}
	if word.CustomFieldValues == nil || len(word.CustomFieldValues) != 0 {
		t.Fatalf("expected empty non-nil customFieldValues, got %#v", word.CustomFieldValues)
	}

	// Same spelling in another deck is independent.
	otherWord := mustCreateWord(t, ts, other.ID, store.WordInput{
		Spelling: "RUN", Senses: []store.SenseInput{{Pos: "n.", Definition: "奔跑"}},
	})
	if otherWord.ID == word.ID || otherWord.Spelling != "RUN" {
		t.Fatalf("unexpected other deck word: %+v", otherWord)
	}

	w = ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/words", nil)
	expectStatus(t, w, http.StatusOK)
	page := decodeJSON[store.WordPage](t, w)
	if page.Total != 1 || page.Page != 1 || page.PageSize != 50 || len(page.Items) != 1 {
		t.Fatalf("unexpected page: %+v", page)
	}
	if page.Items[0].ID != word.ID {
		t.Fatalf("unexpected page item: %+v", page.Items[0])
	}
}

func TestCreateWordValidation(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")
	path := "/api/decks/" + itoa(deck.ID) + "/words"

	tests := []struct {
		name string
		in   store.WordInput
		msg  string
	}{
		{
			name: "empty spelling",
			in:   store.WordInput{Spelling: "  ", Senses: []store.SenseInput{{Pos: "n.", Definition: "x"}}},
			msg:  "拼写不能为空",
		},
		{
			name: "no senses",
			in:   store.WordInput{Spelling: "run"},
			msg:  "至少需要一条释义",
		},
		{
			name: "invalid pos",
			in:   store.WordInput{Spelling: "run", Senses: []store.SenseInput{{Pos: "verb", Definition: "跑"}}},
			msg:  "词性无效",
		},
		{
			name: "empty definition",
			in:   store.WordInput{Spelling: "run", Senses: []store.SenseInput{{Pos: "v.", Definition: "   "}}},
			msg:  "释义不能为空",
		},
		{
			name: "duplicate exact sense",
			in: store.WordInput{Spelling: "run", Senses: []store.SenseInput{
				{Pos: "v.", Definition: "跑"},
				{Pos: "v.", Definition: " 跑 "},
			}},
			msg: "不能有重复",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			expectError(t, ts.do(http.MethodPost, path, tc.in), http.StatusBadRequest, tc.msg)
		})
	}

	expectError(t, ts.do(http.MethodPost, "/api/decks/999999/words", store.WordInput{
		Spelling: "x", Senses: []store.SenseInput{{Pos: "n.", Definition: "x"}},
	}), http.StatusNotFound, "词库不存在")

	// Exact duplicates are case-sensitive; a trimmed note is removed if blank.
	word := mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "Run",
		Senses: []store.SenseInput{
			{Pos: "v.", Definition: "To move"},
			{Pos: "v.", Definition: "to move"},
		},
		Notes: []string{" ", "\t"},
	})
	if len(word.Senses) != 2 || len(word.Notes) != 0 {
		t.Fatalf("unexpected word: %+v", word)
	}
}

func TestEditWordAndConflictRules(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")
	first := mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "run", Senses: []store.SenseInput{{Pos: "v.", Definition: "跑"}}, Notes: []string{"old"},
	})
	second := mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "walk", Senses: []store.SenseInput{{Pos: "v.", Definition: "走"}},
	})

	// Normal edit: replaces senses/notes and updates spelling.
	w := ts.do(http.MethodPatch, "/api/words/"+itoa(first.ID), store.WordInput{
		Spelling: " sprint ",
		Senses: []store.SenseInput{
			{Pos: "n.", Definition: "短跑"},
			{Pos: "v.", Definition: "冲刺"},
		},
		Notes: []string{"note 1", "note 2"},
	})
	expectStatus(t, w, http.StatusOK)
	updated := decodeJSON[store.Word](t, w)
	if updated.Spelling != "sprint" || len(updated.Senses) != 2 || updated.Senses[0].Pos != "n." || len(updated.Notes) != 2 {
		t.Fatalf("unexpected updated word: %+v", updated)
	}

	// Changing spelling to another word's spelling is rejected and leaves data untouched.
	expectError(t, ts.do(http.MethodPatch, "/api/words/"+itoa(first.ID), store.WordInput{
		Spelling: " WALK ",
		Senses:   []store.SenseInput{{Pos: "v.", Definition: "冲刺"}},
	}), http.StatusConflict, "已存在相同拼写")

	w = ts.do(http.MethodGet, "/api/words/"+itoa(first.ID), nil)
	expectStatus(t, w, http.StatusOK)
	unchanged := decodeJSON[store.Word](t, w)
	if unchanged.Spelling != "sprint" || len(unchanged.Senses) != 2 {
		t.Fatalf("word changed after failed update: %+v", unchanged)
	}

	// Duplicate senses on edit are rejected.
	expectError(t, ts.do(http.MethodPatch, "/api/words/"+itoa(first.ID), store.WordInput{
		Spelling: "sprint",
		Senses: []store.SenseInput{
			{Pos: "n.", Definition: "短跑"},
			{Pos: "n.", Definition: "短跑"},
		},
	}), http.StatusBadRequest, "不能有重复")

	// Changing the case of its own spelling is allowed.
	w = ts.do(http.MethodPatch, "/api/words/"+itoa(first.ID), store.WordInput{
		Spelling: "Sprint",
		Senses:   []store.SenseInput{{Pos: "v.", Definition: "冲刺"}},
	})
	expectStatus(t, w, http.StatusOK)
	if decodeJSON[store.Word](t, w).Spelling != "Sprint" {
		t.Fatalf("case change failed")
	}

	expectError(t, ts.do(http.MethodGet, "/api/words/999999", nil), http.StatusNotFound, "单词不存在")
	expectError(t, ts.do(http.MethodPatch, "/api/words/999999", store.WordInput{
		Spelling: "x", Senses: []store.SenseInput{{Pos: "n.", Definition: "x"}},
	}), http.StatusNotFound, "单词不存在")

	// Delete removes the word; word count updates.
	w = ts.do(http.MethodDelete, "/api/words/"+itoa(second.ID), nil)
	expectStatus(t, w, http.StatusNoContent)
	expectError(t, ts.do(http.MethodGet, "/api/words/"+itoa(second.ID), nil), http.StatusNotFound, "单词不存在")
	expectError(t, ts.do(http.MethodDelete, "/api/words/"+itoa(second.ID), nil), http.StatusNotFound, "单词不存在")

	w = ts.do(http.MethodGet, "/api/decks", nil)
	decks := decodeJSON[[]store.Deck](t, w)
	if len(decks) != 1 || decks[0].WordCount != 1 {
		t.Fatalf("unexpected decks after word delete: %+v", decks)
	}

	w = ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/words", nil)
	page := decodeJSON[store.WordPage](t, w)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != first.ID {
		t.Fatalf("unexpected remaining words: %+v", page)
	}
}
