package api_test

import (
	"encoding/csv"
	"net/http"
	"strings"
	"testing"

	"englea/internal/store"
)

func TestExportJSONUsesLabelsNotIDs(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "CET4")
	field := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{
		Name: "等级", Type: store.FieldTypeMultiSelect,
		Options: []store.FieldOptionInput{{Label: "四级"}, {Label: "六级"}},
	})
	six := field.Options[1].ID
	mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "abandon",
		Senses:   []store.SenseInput{{Pos: "v.", Definition: "放弃"}},
		CustomFieldValues: []store.FieldValueInput{
			{FieldID: field.ID, OptionIDs: []int64{six}},
		},
	})

	w := ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/export?format=json", nil)
	expectStatus(t, w, http.StatusOK)
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content-type = %q", ct)
	}
	cd := w.Header().Get("Content-Disposition")
	if !strings.HasPrefix(cd, "attachment;") || !strings.Contains(cd, "filename*=UTF-8''") {
		t.Fatalf("content-disposition = %q", cd)
	}

	export := decodeJSON[store.DeckExport](t, w)
	if export.Name != "CET4" || len(export.Fields) != 1 || len(export.Words) != 1 {
		t.Fatalf("unexpected export: %+v", export)
	}
	if got := export.Fields[0].Options; len(got) != 2 || got[0] != "四级" || got[1] != "六级" {
		t.Fatalf("options = %v", got)
	}
	values := export.Words[0].CustomFieldValues
	if len(values) != 1 || values[0].Name != "等级" || len(values[0].OptionLabels) != 1 || values[0].OptionLabels[0] != "六级" {
		t.Fatalf("field values = %+v", values)
	}
}

func TestExportEmptyDeck(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Empty")
	w := ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/export", nil)
	expectStatus(t, w, http.StatusOK)
	export := decodeJSON[store.DeckExport](t, w)
	if len(export.Words) != 0 {
		t.Fatalf("words = %+v", export.Words)
	}
}

func TestExportMissingDeck(t *testing.T) {
	ts := newTestServer(t)
	w := ts.do(http.MethodGet, "/api/decks/999/export", nil)
	expectError(t, w, http.StatusNotFound, "词库不存在")
}

func TestExportInvalidFormat(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Deck")
	w := ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/export?format=xml", nil)
	expectError(t, w, http.StatusBadRequest, "导出格式无效")
}

func TestExportCSVExpandsSensesAndNotes(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "CSV")
	mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "abandon",
		Senses: []store.SenseInput{
			{Pos: "v.", Definition: "放弃，离开"},
			{Pos: "n.", Definition: "放任"},
		},
		Notes: []string{`备注含"引号"`, "第二条"},
	})

	w := ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/export?format=csv", nil)
	expectStatus(t, w, http.StatusOK)
	rows, err := csv.NewReader(strings.NewReader(w.Body.String())).ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v", err)
	}
	if got := len(rows); got != 5 {
		t.Fatalf("rows = %d, want 5 (header + 2 senses × 2 notes)", got)
	}
	if want := []string{"拼写", "词性", "释义", "备注"}; strings.Join(rows[0], ",") != strings.Join(want, ",") {
		t.Fatalf("header = %v", rows[0])
	}
	if rows[1][2] != "放弃，离开" || rows[1][3] != `备注含"引号"` {
		t.Fatalf("row 1 = %v", rows[1])
	}
	if rows[2][2] != "放弃，离开" || rows[2][3] != "第二条" {
		t.Fatalf("row 2 = %v", rows[2])
	}
	if rows[3][2] != "放任" {
		t.Fatalf("row 3 = %v", rows[3])
	}
	for _, r := range rows[1:] {
		if r[0] != "abandon" {
			t.Fatalf("spelling not repeated: %v", r)
		}
	}
}

func TestExportCSVJoinsMultiSelectLabels(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Multi")
	field := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{
		Name: "来源", Type: store.FieldTypeMultiSelect,
		Options: []store.FieldOptionInput{{Label: "教材"}, {Label: "真题"}},
	})
	mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "abandon",
		Senses:   []store.SenseInput{{Pos: "v.", Definition: "放弃"}},
		CustomFieldValues: []store.FieldValueInput{{
			FieldID:   field.ID,
			OptionIDs: []int64{field.Options[0].ID, field.Options[1].ID},
		}},
	})

	w := ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/export?format=csv", nil)
	expectStatus(t, w, http.StatusOK)
	rows, err := csv.NewReader(strings.NewReader(w.Body.String())).ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v", err)
	}
	if rows[0][4] != "来源" {
		t.Fatalf("header = %v", rows[0])
	}
	if rows[1][4] != "教材、真题" {
		t.Fatalf("value = %q", rows[1][4])
	}
}
