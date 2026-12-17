package api_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"englea/internal/store"
)

func listWordsPath(deckID int64, q, sortKey string, page int) string {
	v := url.Values{}
	if q != "" {
		v.Set("q", q)
	}
	if sortKey != "" {
		v.Set("sort", sortKey)
	}
	if page > 0 {
		v.Set("page", strconv.Itoa(page))
	}
	path := "/api/decks/" + itoa(deckID) + "/words"
	if encoded := v.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return path
}

func listWords(t *testing.T, ts *testServer, deckID int64, q, sortKey string, page int) store.WordPage {
	t.Helper()
	w := ts.do(http.MethodGet, listWordsPath(deckID, q, sortKey, page), nil)
	expectStatus(t, w, http.StatusOK)
	return decodeJSON[store.WordPage](t, w)
}

func TestWordSearchAcrossContentAndDeckIsolation(t *testing.T) {
	ts := newTestServer(t)
	deckA := mustCreateDeck(t, ts, "A")
	deckB := mustCreateDeck(t, ts, "B")

	example := mustCreateField(t, ts, deckA.ID, store.CreateFieldInput{Name: "例句", Type: "text"})
	tone := mustCreateField(t, ts, deckA.ID, store.CreateFieldInput{
		Name: "语气", Type: "single_select", Options: []store.FieldOptionInput{{Label: "正式"}, {Label: "非正式"}},
	})
	formalID := tone.Options[0].ID

	words := []store.WordInput{
		{
			Spelling: "Alpha",
			Senses:   []store.SenseInput{{Pos: "n.", Definition: "首个字母"}},
			Notes:    []string{"用于数值"},
			CustomFieldValues: []store.FieldValueInput{
				{FieldID: example.ID, TextValue: strPtr("The quick brown fox")},
				{FieldID: tone.ID, OptionIDs: []int64{formalID}},
			},
		},
		{
			Spelling: "beta",
			Senses:   []store.SenseInput{{Pos: "adj.", Definition: "第二个"}},
			Notes:    []string{"100% ready"},
			CustomFieldValues: []store.FieldValueInput{
				{FieldID: example.ID, TextValue: strPtr("literal_under")},
			},
		},
		{
			Spelling: "Gamma",
			Senses:   []store.SenseInput{{Pos: "n.", Definition: "伽马"}},
			Notes:    []string{"ALPHA note"},
		},
	}
	for _, in := range words {
		mustCreateWord(t, ts, deckA.ID, in)
	}
	mustCreateWord(t, ts, deckB.ID, store.WordInput{
		Spelling: "alpha",
		Senses:   []store.SenseInput{{Pos: "n.", Definition: "另一个词库"}},
	})

	spellings := func(page store.WordPage) []string {
		out := make([]string, 0, len(page.Items))
		for _, item := range page.Items {
			out = append(out, item.Spelling)
		}
		return out
	}

	// Matches spelling, note, definition, and ignores case; not other decks.
	page := listWords(t, ts, deckA.ID, "alpha", "spelling_asc", 1)
	if page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("alpha search total=%d items=%v", page.Total, spellings(page))
	}
	if got := strings.Join(spellings(page), ","); got != "Alpha,Gamma" {
		t.Fatalf("alpha search results = %s", got)
	}
	pageB := listWords(t, ts, deckB.ID, "alpha", "spelling_asc", 1)
	if pageB.Total != 1 || pageB.Items[0].Spelling != "alpha" {
		t.Fatalf("deck B alpha search = %+v", pageB)
	}

	page = listWords(t, ts, deckA.ID, "quick", "", 1)
	if page.Total != 1 || page.Items[0].Spelling != "Alpha" {
		t.Fatalf("custom text search = %v", spellings(page))
	}
	page = listWords(t, ts, deckA.ID, "正式", "", 1)
	if page.Total != 1 || page.Items[0].Spelling != "Alpha" {
		t.Fatalf("select label search = %v", spellings(page))
	}
	page = listWords(t, ts, deckA.ID, "首", "", 1)
	if page.Total != 1 || page.Items[0].Spelling != "Alpha" {
		t.Fatalf("definition search = %v", spellings(page))
	}

	// LIKE wildcards are matched literally.
	page = listWords(t, ts, deckA.ID, "100%", "", 1)
	if page.Total != 1 || page.Items[0].Spelling != "beta" {
		t.Fatalf("percent search = %v", spellings(page))
	}
	page = listWords(t, ts, deckA.ID, "literal_under", "", 1)
	if page.Total != 1 || page.Items[0].Spelling != "beta" {
		t.Fatalf("underscore search = %v", spellings(page))
	}
	page = listWords(t, ts, deckA.ID, "_", "", 1)
	if page.Total != 1 || page.Items[0].Spelling != "beta" {
		t.Fatalf("literal underscore search = %v", spellings(page))
	}
	page = listWords(t, ts, deckA.ID, "%", "", 1)
	if page.Total != 1 || page.Items[0].Spelling != "beta" {
		t.Fatalf("literal percent search = %v", spellings(page))
	}
	page = listWords(t, ts, deckA.ID, "nomatch-xyz", "", 1)
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatalf("unexpected matches: %+v", page)
	}
	if !strings.Contains(ts.do(http.MethodGet, listWordsPath(deckA.ID, "nomatch-xyz", "", 0), nil).Body.String(), `"items":[]`) {
		t.Fatalf("empty items must serialize as []")
	}
}

func TestWordSorting(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Sort")
	for _, spelling := range []string{"zebra", "apple", "Mango"} {
		mustCreateWord(t, ts, deck.ID, store.WordInput{
			Spelling: spelling,
			Senses:   []store.SenseInput{{Pos: "n.", Definition: "x"}},
		})
	}

	cases := []struct {
		sort string
		want []string
	}{
		{"spelling_asc", []string{"apple", "Mango", "zebra"}},
		{"spelling_desc", []string{"zebra", "Mango", "apple"}},
		{"recent", []string{"Mango", "apple", "zebra"}},
		{"", []string{"Mango", "apple", "zebra"}},
	}
	for _, tc := range cases {
		page := listWords(t, ts, deck.ID, "", tc.sort, 1)
		got := make([]string, 0, len(page.Items))
		for _, item := range page.Items {
			got = append(got, item.Spelling)
		}
		if strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Fatalf("sort %q = %v, want %v", tc.sort, got, tc.want)
		}
	}

	expectError(t, ts.do(http.MethodGet, listWordsPath(deck.ID, "", "bogus", 1), nil), http.StatusBadRequest, "排序方式无效")
	expectError(t, ts.do(http.MethodGet, listWordsPath(deck.ID, "", "", 0)+"?page=0", nil), http.StatusBadRequest, "页码")
	expectError(t, ts.do(http.MethodGet, listWordsPath(deck.ID, "", "", 0)+"?page=abc", nil), http.StatusBadRequest, "页码")
	expectError(t, ts.do(http.MethodGet, "/api/decks/999999/words", nil), http.StatusNotFound, "词库不存在")
}

func TestWordPagination(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Big")
	const total = 51
	for i := 1; i <= total; i++ {
		mustCreateWord(t, ts, deck.ID, store.WordInput{
			Spelling: fmt.Sprintf("word-%02d", i),
			Senses:   []store.SenseInput{{Pos: "n.", Definition: "释义"}},
		})
	}

	page1 := listWords(t, ts, deck.ID, "", "spelling_asc", 1)
	if page1.Total != total || page1.Page != 1 || page1.PageSize != 50 || len(page1.Items) != 50 {
		t.Fatalf("page1 unexpected: total=%d page=%d size=%d len=%d", page1.Total, page1.Page, page1.PageSize, len(page1.Items))
	}
	page2 := listWords(t, ts, deck.ID, "", "spelling_asc", 2)
	if page2.Total != total || page2.Page != 2 || len(page2.Items) != 1 || page2.Items[0].Spelling != "word-51" {
		t.Fatalf("page2 unexpected: %+v", page2)
	}
	page3 := listWords(t, ts, deck.ID, "", "spelling_asc", 3)
	if page3.Total != total || len(page3.Items) != 0 {
		t.Fatalf("page3 should be empty: %+v", page3)
	}

	// Delete the only item on page 2; backend reports page 2 empty with total 50.
	expectStatus(t, ts.do(http.MethodDelete, "/api/words/"+itoa(page2.Items[0].ID), nil), http.StatusNoContent)
	afterDelete := listWords(t, ts, deck.ID, "", "spelling_asc", 2)
	if afterDelete.Total != 50 || len(afterDelete.Items) != 0 {
		t.Fatalf("after delete page2 unexpected: total=%d len=%d", afterDelete.Total, len(afterDelete.Items))
	}

	// Search total reflects only matches.
	found := listWords(t, ts, deck.ID, "word-07", "spelling_asc", 1)
	if found.Total != 1 || len(found.Items) != 1 || found.Items[0].Spelling != "word-07" {
		t.Fatalf("search result unexpected: %+v", found)
	}
}
