package api_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"englea/internal/store"
)

func wordExists(t *testing.T, ts *testServer, deckID int64, spelling string) bool {
	t.Helper()
	w := ts.do(http.MethodGet, "/api/decks/"+itoa(deckID)+"/words/exists?spelling="+url.QueryEscape(spelling), nil)
	expectStatus(t, w, http.StatusOK)
	return decodeJSON[struct {
		Exists bool `json:"exists"`
	}](t, w).Exists
}

func TestWordExistsLookup(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "A")
	other := mustCreateDeck(t, ts, "B")
	mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "Run",
		Senses:   []store.SenseInput{{Pos: "v.", Definition: "跑"}},
	})

	if !wordExists(t, ts, deck.ID, "run") || !wordExists(t, ts, deck.ID, "  RUN  ") || !wordExists(t, ts, deck.ID, "Run") {
		t.Fatalf("expected case-insensitive trim match")
	}
	if wordExists(t, ts, deck.ID, "running") || wordExists(t, ts, deck.ID, "") || wordExists(t, ts, deck.ID, "   ") {
		t.Fatalf("unexpected match")
	}
	if wordExists(t, ts, other.ID, "run") {
		t.Fatalf("word must not leak across decks")
	}
	expectError(t, ts.do(http.MethodGet, "/api/decks/999999/words/exists?spelling=run", nil), http.StatusNotFound, "词库不存在")
}

func TestDuplicateSpellingMergesOnAdd(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")
	example := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "例句", Type: "text"})
	extra := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "补充", Type: "textarea"})
	level := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "级别", Type: "text", Required: true})
	freq := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "词频", Type: "number"})

	path := "/api/decks/" + itoa(deck.ID) + "/words"
	existing := mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "Run",
		Senses: []store.SenseInput{
			{Pos: "v.", Definition: "跑"},
			{Pos: "n.", Definition: "跑步"},
		},
		Notes: []string{"note1"},
		CustomFieldValues: []store.FieldValueInput{
			{FieldID: example.ID, TextValue: strPtr("old example")},
			{FieldID: level.ID, TextValue: strPtr("A")},
		},
	})

	// Duplicate spelling (ignoring case/whitespace) merges into the existing word.
	w := ts.do(http.MethodPost, path, store.WordInput{
		Spelling: "  RUN ",
		Senses: []store.SenseInput{
			{Pos: "v.", Definition: "跑"},      // duplicate of existing -> skipped
			{Pos: "v.", Definition: "经营"},    // new -> appended
		},
		Notes: []string{"note2", "  "},
		CustomFieldValues: []store.FieldValueInput{
			{FieldID: example.ID, TextValue: strPtr("new example")}, // already filled -> keep old
			{FieldID: extra.ID, TextValue: strPtr("filled later")},  // empty -> fill
		},
	})
	expectStatus(t, w, http.StatusOK)
	resp := decodeJSON[createWordResponse](t, w)
	if !resp.Merged {
		t.Fatalf("expected merged=true")
	}
	merged := resp.Word
	if merged.ID != existing.ID || merged.Spelling != "Run" {
		t.Fatalf("merge created a different word: %+v", merged)
	}
	if len(merged.Senses) != 3 ||
		merged.Senses[0] != (store.Sense{Pos: "v.", Definition: "跑"}) ||
		merged.Senses[1] != (store.Sense{Pos: "n.", Definition: "跑步"}) ||
		merged.Senses[2] != (store.Sense{Pos: "v.", Definition: "经营"}) {
		t.Fatalf("merged senses = %+v", merged.Senses)
	}
	if strings.Join(merged.Notes, ",") != "note1,note2" {
		t.Fatalf("merged notes = %+v", merged.Notes)
	}
	values := map[int64]store.FieldValue{}
	for _, v := range merged.CustomFieldValues {
		values[v.FieldID] = v
	}
	if v := values[example.ID]; v.TextValue == nil || *v.TextValue != "old example" {
		t.Fatalf("existing custom field should not be overwritten: %+v", v)
	}
	if v := values[extra.ID]; v.TextValue == nil || *v.TextValue != "filled later" {
		t.Fatalf("empty custom field should be filled: %+v", v)
	}
	if v := values[level.ID]; v.TextValue == nil || *v.TextValue != "A" {
		t.Fatalf("existing required field should be preserved on merge: %+v", v)
	}

	// Merging the same sense again does not duplicate it; notes still append.
	w = ts.do(http.MethodPost, path, store.WordInput{
		Spelling: "run",
		Senses:   []store.SenseInput{{Pos: "v.", Definition: "经营"}},
		Notes:    []string{"note3"},
	})
	expectStatus(t, w, http.StatusOK)
	again := decodeJSON[createWordResponse](t, w)
	if !again.Merged || len(again.Word.Senses) != 3 || strings.Join(again.Word.Notes, ",") != "note1,note2,note3" {
		t.Fatalf("second merge unexpected: %+v", again.Word)
	}

	// New spellings on the create path still enforce required fields.
	expectError(t, ts.do(http.MethodPost, path, store.WordInput{
		Spelling: "swim",
		Senses:   []store.SenseInput{{Pos: "v.", Definition: "游泳"}},
	}), http.StatusBadRequest, "级别")
	w = ts.do(http.MethodPost, path, store.WordInput{
		Spelling: "swim",
		Senses:   []store.SenseInput{{Pos: "v.", Definition: "游泳"}},
		CustomFieldValues: []store.FieldValueInput{
			{FieldID: level.ID, TextValue: strPtr("A1")},
		},
	})
	expectStatus(t, w, http.StatusCreated)
	if decodeJSON[createWordResponse](t, w).Merged {
		t.Fatalf("new word must not be reported as merged")
	}

	// Merge still validates formats of submitted values.
	expectError(t, ts.do(http.MethodPost, path, store.WordInput{
		Spelling: "run",
		Senses:   []store.SenseInput{{Pos: "v.", Definition: "跑"}},
		CustomFieldValues: []store.FieldValueInput{
			{FieldID: freq.ID, TextValue: strPtr("abc")},
		},
	}), http.StatusBadRequest, "有效数字")

	// Only one word exists for the spelling and deck listing is consistent.
	page := listWords(t, ts, deck.ID, "", "recent", 1)
	if page.Total != 2 {
		t.Fatalf("total words after merge = %d, want 2", page.Total)
	}
}

func TestMergeToleratesMissingRequiredFieldOnExistingWord(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")
	word := mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "legacy",
		Senses:   []store.SenseInput{{Pos: "n.", Definition: "旧词"}},
		Notes:    []string{"n1"},
	})
	// Required field added after the word existed; the word has no value for it.
	level := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "等级", Type: "text", Required: true})

	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/words", store.WordInput{
		Spelling: "LEGACY",
		Senses:   []store.SenseInput{{Pos: "n.", Definition: "旧词"}, {Pos: "adj.", Definition: "遗留的"}},
		Notes:    []string{"n2"},
	})
	expectStatus(t, w, http.StatusOK)
	resp := decodeJSON[createWordResponse](t, w)
	if !resp.Merged || resp.Word.ID != word.ID || len(resp.Word.Senses) != 2 || strings.Join(resp.Word.Notes, ",") != "n1,n2" {
		t.Fatalf("unexpected merge result: %+v", resp)
	}
	if len(resp.Word.CustomFieldValues) != 0 {
		t.Fatalf("no custom field value should appear: %+v", resp.Word.CustomFieldValues)
	}

	// Supplying the missing required field during merge does fill it.
	w = ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/words", store.WordInput{
		Spelling: "legacy",
		Senses:   []store.SenseInput{{Pos: "n.", Definition: "旧词"}},
		CustomFieldValues: []store.FieldValueInput{
			{FieldID: level.ID, TextValue: strPtr("B1")},
		},
	})
	expectStatus(t, w, http.StatusOK)
	filled := decodeJSON[createWordResponse](t, w).Word
	if len(filled.CustomFieldValues) != 1 || filled.CustomFieldValues[0].TextValue == nil || *filled.CustomFieldValues[0].TextValue != "B1" {
		t.Fatalf("missing required field should be filled during merge: %+v", filled.CustomFieldValues)
	}

	// Editing the word still enforces required fields.
	expectError(t, ts.do(http.MethodPatch, "/api/words/"+itoa(word.ID), store.WordInput{
		Spelling: "legacy",
		Senses:   []store.SenseInput{{Pos: "n.", Definition: "旧词"}},
	}), http.StatusBadRequest, "等级")
}
