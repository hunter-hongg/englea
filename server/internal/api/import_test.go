package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"englea/internal/store"
)

func importBody(format, content string) map[string]any {
	return map[string]any{"format": format, "content": content}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

func listWordSpellings(t *testing.T, ts *testServer, deckID int64) []string {
	t.Helper()
	w := ts.do(http.MethodGet, "/api/decks/"+itoa(deckID)+"/words?pageSize=100", nil)
	expectStatus(t, w, http.StatusOK)
	page := decodeJSON[store.WordPage](t, w)
	out := make([]string, 0, len(page.Items))
	for _, item := range page.Items {
		out = append(out, item.Spelling)
	}
	return out
}

func TestImportJSONCreatesAndMerges(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Target")
	mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "abandon",
		Senses:   []store.SenseInput{{Pos: "v.", Definition: "放弃"}},
	})

	body := store.DeckImport{Words: []store.DeckImportWord{
		{
			Spelling: "abandon",
			Senses:   []store.SenseInput{{Pos: "v.", Definition: "放弃"}, {Pos: "n.", Definition: "放任"}},
		},
		{Spelling: "ability", Senses: []store.SenseInput{{Pos: "n.", Definition: "能力"}}},
	}}
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("json", mustJSON(t, body)))
	expectStatus(t, w, http.StatusOK)
	result := decodeJSON[store.ImportResult](t, w)
	if result.Created != 1 || result.Merged != 1 {
		t.Fatalf("result = %+v", result)
	}

	page := decodeJSON[store.WordPage](t, ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/words", nil))
	if page.Total != 2 {
		t.Fatalf("total = %d", page.Total)
	}
	for _, item := range page.Items {
		if item.Spelling != "abandon" {
			continue
		}
		if len(item.Senses) != 2 {
			t.Fatalf("senses = %+v", item.Senses)
		}
	}
}

func TestImportJSONFillsFieldsAndOptions(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Fields")

	body := store.DeckImport{
		Fields: []store.DeckImportField{{
			Name: "等级", Type: store.FieldTypeMultiSelect,
			Options: []string{"四级", "六级"},
		}},
		Words: []store.DeckImportWord{{
			Spelling: "abandon",
			Senses:   []store.SenseInput{{Pos: "v.", Definition: "放弃"}},
			CustomFieldValues: []store.DeckImportValue{{
				Name: "等级", OptionLabels: []string{"六级"},
			}},
		}},
	}
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("json", mustJSON(t, body)))
	expectStatus(t, w, http.StatusOK)

	fields := decodeJSON[[]store.CustomField](t,
		ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/custom-fields", nil))
	if len(fields) != 1 || fields[0].Type != store.FieldTypeMultiSelect || len(fields[0].Options) != 2 {
		t.Fatalf("fields = %+v", fields)
	}
}

func TestImportJSONReusesExistingFieldAndOptions(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Reuse")
	mustCreateField(t, ts, deck.ID, store.CreateFieldInput{
		Name: "等级", Type: store.FieldTypeSingleSelect,
		Options: []store.FieldOptionInput{{Label: "四级"}},
	})

	body := store.DeckImport{
		Fields: []store.DeckImportField{{
			Name: "等级", Type: store.FieldTypeSingleSelect, Options: []string{"四级", "六级"},
		}},
		Words: []store.DeckImportWord{{
			Spelling: "abandon",
			Senses:   []store.SenseInput{{Pos: "v.", Definition: "放弃"}},
			CustomFieldValues: []store.DeckImportValue{{
				Name: "等级", OptionLabels: []string{"六级"},
			}},
		}},
	}
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("json", mustJSON(t, body)))
	expectStatus(t, w, http.StatusOK)

	fields := decodeJSON[[]store.CustomField](t,
		ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/custom-fields", nil))
	if len(fields) != 1 || len(fields[0].Options) != 2 {
		t.Fatalf("fields = %+v", fields)
	}
}

func TestImportJSONFieldTypeConflict(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Conflict")
	mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "等级", Type: store.FieldTypeText})

	body := store.DeckImport{
		Fields: []store.DeckImportField{{
			Name: "等级", Type: store.FieldTypeMultiSelect, Options: []string{"四级"},
		}},
		Words: []store.DeckImportWord{{Spelling: "a", Senses: []store.SenseInput{{Pos: "n.", Definition: "x"}}}},
	}
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("json", mustJSON(t, body)))
	expectError(t, w, http.StatusBadRequest, "类型不一致")
}

func TestImportJSONRollsBackWholeBatch(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Atomic")

	words := make([]store.DeckImportWord, 0, 3)
	for i := 1; i <= 3; i++ {
		words = append(words, store.DeckImportWord{
			SourceLine: i + 1,
			Spelling:   fmt.Sprintf("word%d", i),
			Senses:     []store.SenseInput{{Pos: "n.", Definition: "def"}},
		})
	}
	words[2].Senses = nil // empty definitions fail validation

	body := store.DeckImport{
		Fields: []store.DeckImportField{{Name: "新字段", Type: store.FieldTypeText}},
		Words:  words,
	}
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("json", mustJSON(t, body)))
	expectError(t, w, http.StatusBadRequest, "第 4 行")

	if got := listWordSpellings(t, ts, deck.ID); len(got) != 0 {
		t.Fatalf("words survived rollback: %v", got)
	}
	fields := decodeJSON[[]store.CustomField](t,
		ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/custom-fields", nil))
	if len(fields) != 0 {
		t.Fatalf("fields survived rollback: %+v", fields)
	}
}

func TestImportCSVMapsHeaderAndContinuesSpelling(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "CSV")

	content := "拼写,词性,释义,备注\nabandon,v.,放弃,初记\n,n.,放任,\nability,n.,能力,\n"
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("csv", content))
	expectStatus(t, w, http.StatusOK)
	result := decodeJSON[store.ImportResult](t, w)
	if result.Created != 2 || result.Merged != 0 {
		t.Fatalf("result = %+v", result)
	}

	page := decodeJSON[store.WordPage](t, ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/words?pageSize=100", nil))
	for _, item := range page.Items {
		if item.Spelling != "abandon" {
			continue
		}
		if len(item.Senses) != 2 || len(item.Notes) != 1 || item.Notes[0] != "初记" {
			t.Fatalf("abandon = %+v", item)
		}
	}
}

func TestImportCSVMultiSelectCellSplitsOnDelimiter(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "MultiCSV")
	mustCreateField(t, ts, deck.ID, store.CreateFieldInput{
		Name: "来源", Type: store.FieldTypeMultiSelect,
		Options: []store.FieldOptionInput{{Label: "教材"}, {Label: "真题"}},
	})

	content := "拼写,词性,释义,备注,来源\nabandon,v.,放弃,,教材、真题\n"
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("csv", content))
	expectStatus(t, w, http.StatusOK)

	page := decodeJSON[store.WordPage](t, ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/words", nil))
	if len(page.Items) != 1 || len(page.Items[0].CustomFieldValues) != 1 {
		t.Fatalf("word = %+v", page.Items)
	}
	if got := page.Items[0].CustomFieldValues[0].OptionIDs; len(got) != 2 {
		t.Fatalf("option ids = %v", got)
	}
}

func TestImportCSVCreatesUnknownColumnAsTextField(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Unknown")

	content := "拼写,词性,释义,章节\nabandon,v.,放弃,第一章\n"
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("csv", content))
	expectStatus(t, w, http.StatusOK)

	fields := decodeJSON[[]store.CustomField](t,
		ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/custom-fields", nil))
	if len(fields) != 1 || fields[0].Name != "章节" || fields[0].Type != store.FieldTypeText {
		t.Fatalf("fields = %+v", fields)
	}
	page := decodeJSON[store.WordPage](t, ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/words", nil))
	values := page.Items[0].CustomFieldValues
	if len(values) != 1 || values[0].TextValue == nil || *values[0].TextValue != "第一章" {
		t.Fatalf("values = %+v", values)
	}
}

func TestImportCSVMissingRequiredColumn(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Missing")
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("csv", "拼写,词性\nabandon,v.\n"))
	expectError(t, w, http.StatusBadRequest, "释义")
}

func TestImportCSVReportsLineNumber(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Lines")
	content := "拼写,词性,释义\nabandon,v.,放弃\nability,n.,\n"
	w := ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("csv", content))
	expectError(t, w, http.StatusBadRequest, "第 3 行")
	if got := listWordSpellings(t, ts, deck.ID); len(got) != 0 {
		t.Fatalf("words survived rollback: %v", got)
	}
}

func TestImportEmptyContentAndBadFormat(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Empty")
	path := "/api/decks/" + itoa(deck.ID) + "/import"

	expectError(t, ts.do(http.MethodPost, path, importBody("json", "  ")), http.StatusBadRequest, "文件为空")
	expectError(t, ts.do(http.MethodPost, path, importBody("xml", "x")), http.StatusBadRequest, "导入格式无效")
	expectError(t, ts.do(http.MethodPost, path, importBody("json", `{"words":[]}`)), http.StatusBadRequest, "文件为空")
}

func TestImportMissingDeck(t *testing.T) {
	ts := newTestServer(t)
	body := store.DeckImport{Words: []store.DeckImportWord{{
		Spelling: "a", Senses: []store.SenseInput{{Pos: "n.", Definition: "x"}},
	}}}
	w := ts.do(http.MethodPost, "/api/decks/999/import", importBody("json", mustJSON(t, body)))
	expectError(t, w, http.StatusNotFound, "词库不存在")
}

func TestImportThenSearchHitsImportedWord(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Search")
	body := store.DeckImport{Words: []store.DeckImportWord{{
		Spelling: "abandon", Senses: []store.SenseInput{{Pos: "v.", Definition: "放弃"}},
	}}}
	expectStatus(t, ts.do(http.MethodPost, "/api/decks/"+itoa(deck.ID)+"/import", importBody("json", mustJSON(t, body))), http.StatusOK)

	page := decodeJSON[store.WordPage](t, ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/words?q=放弃", nil))
	if page.Total != 1 || page.Items[0].Spelling != "abandon" {
		t.Fatalf("search result = %+v", page)
	}
}
