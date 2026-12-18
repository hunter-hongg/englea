package api_test

import (
	"net/http"
	"strings"
	"testing"

	"englea/internal/store"
)

func TestBasicCustomFieldDefinitionsAndValidation(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")
	other := mustCreateDeck(t, ts, "Other")
	base := "/api/decks/" + itoa(deck.ID) + "/custom-fields"

	fields := []store.CreateFieldInput{
		{Name: " 例句 ", Type: "text"},
		{Name: "笔记", Type: "textarea", Required: true},
		{Name: "词频", Type: "number"},
		{Name: "首次见到", Type: "date"},
	}
	created := make([]store.CustomField, 0, len(fields))
	for _, in := range fields {
		created = append(created, mustCreateField(t, ts, deck.ID, in))
	}
	if created[0].Name != "例句" || created[0].Position != 0 || created[0].Options == nil || len(created[0].Options) != 0 {
		t.Fatalf("unexpected field[0]: %+v", created[0])
	}
	if !created[1].Required || created[3].Position != 3 {
		t.Fatalf("unexpected fields: %+v", created)
	}

	// Same field name is allowed in another deck.
	otherField := mustCreateField(t, ts, other.ID, store.CreateFieldInput{Name: "例句", Type: "text"})

	badCases := []struct {
		name string
		in   store.CreateFieldInput
		code int
		msg  string
	}{
		{"empty name", store.CreateFieldInput{Name: "  ", Type: "text"}, http.StatusBadRequest, "不能为空"},
		{"reserved name", store.CreateFieldInput{Name: "拼写", Type: "text"}, http.StatusBadRequest, "核心属性"},
		{"reserved name trimmed", store.CreateFieldInput{Name: " 备注 ", Type: "text"}, http.StatusBadRequest, "核心属性"},
		{"duplicate name", store.CreateFieldInput{Name: "例句", Type: "text"}, http.StatusConflict, "已存在"},
		{"invalid type", store.CreateFieldInput{Name: "x", Type: "boolean"}, http.StatusBadRequest, "类型无效"},
		{"options on text", store.CreateFieldInput{Name: "x", Type: "text", Options: []store.FieldOptionInput{{Label: "A"}}}, http.StatusBadRequest, "不支持选项"},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			expectError(t, ts.do(http.MethodPost, base, tc.in), tc.code, tc.msg)
		})
	}

	// Type is immutable; name/required can be updated.
	expectError(t, ts.do(http.MethodPatch, "/api/custom-fields/"+itoa(created[0].ID), store.UpdateFieldInput{
		Type: fieldTypePtr(store.FieldTypeNumber),
	}), http.StatusConflict, "类型不可修改")
	w := ts.do(http.MethodPatch, "/api/custom-fields/"+itoa(created[0].ID), store.UpdateFieldInput{
		Name: strPtr("例句集"), Required: boolPtr(true), Type: fieldTypePtr(store.FieldTypeText),
	})
	expectStatus(t, w, http.StatusOK)
	patched := decodeJSON[store.CustomField](t, w)
	if patched.Name != "例句集" || !patched.Required || patched.Type != "text" {
		t.Fatalf("unexpected patched field: %+v", patched)
	}
	expectError(t, ts.do(http.MethodPatch, "/api/custom-fields/"+itoa(created[0].ID), store.UpdateFieldInput{
		Name: strPtr("笔记"),
	}), http.StatusConflict, "已存在")

	// Reorder fields.
	w = ts.do(http.MethodPut, base+"/order", map[string]any{
		"fieldIds": []int64{created[3].ID, created[0].ID, created[2].ID, created[1].ID},
	})
	expectStatus(t, w, http.StatusOK)
	ordered := decodeJSON[[]store.CustomField](t, w)
	wantOrder := []int64{created[3].ID, created[0].ID, created[2].ID, created[1].ID}
	for i, id := range wantOrder {
		if ordered[i].ID != id || ordered[i].Position != i {
			t.Fatalf("unexpected order at %d: %+v", i, ordered)
		}
	}
	expectError(t, ts.do(http.MethodPut, base+"/order", map[string]any{"fieldIds": []int64{created[0].ID}}), http.StatusBadRequest, "排序列表无效")
	expectError(t, ts.do(http.MethodPut, base+"/order", map[string]any{"fieldIds": []int64{created[0].ID, created[0].ID, created[2].ID, created[1].ID}}), http.StatusBadRequest, "排序列表无效")

	// List fields returns only this deck's fields.
	w = ts.do(http.MethodGet, base, nil)
	expectStatus(t, w, http.StatusOK)
	if got := decodeJSON[[]store.CustomField](t, w); len(got) != 4 {
		t.Fatalf("deck fields len = %d, want 4", len(got))
	}
	w = ts.do(http.MethodGet, "/api/decks/"+itoa(other.ID)+"/custom-fields", nil)
	if got := decodeJSON[[]store.CustomField](t, w); len(got) != 1 || got[0].ID != otherField.ID {
		t.Fatalf("other deck fields = %+v", got)
	}
}

func TestBasicCustomFieldValuesOnWords(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")
	other := mustCreateDeck(t, ts, "Other")
	otherField := mustCreateField(t, ts, other.ID, store.CreateFieldInput{Name: "其他", Type: "text"})

	example := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "例句", Type: "text"})
	note := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "笔记", Type: "textarea"})
	freq := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "词频", Type: "number"})
	firstSeen := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "首次见到", Type: "date"})
	level := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "等级", Type: "text", Required: true})

	wordPath := "/api/decks/" + itoa(deck.ID) + "/words"
	baseInput := func() store.WordInput {
		return store.WordInput{
			Spelling: "serendipity",
			Senses:   []store.SenseInput{{Pos: "n.", Definition: "意外发现珍奇事物的本领"}},
		}
	}

	// Required field missing.
	in := baseInput()
	in.CustomFieldValues = []store.FieldValueInput{{FieldID: example.ID, TextValue: strPtr("例句")}}
	expectError(t, ts.do(http.MethodPost, wordPath, in), http.StatusBadRequest, "等级")

	// Invalid values.
	invalidCases := []struct {
		name  string
		value string
		field int64
		msg   string
	}{
		{"number not numeric", "abc", freq.ID, "有效数字"},
		{"number underscores", "1_000", freq.ID, "有效数字"},
		{"number hex float", "0x1p2", freq.ID, "有效数字"},
		{"number NaN", "NaN", freq.ID, "有效数字"},
		{"number Inf", "Inf", freq.ID, "有效数字"},
		{"date invalid", "2026-02-30", firstSeen.ID, "有效日期"},
		{"date loose format", "2026-2-3", firstSeen.ID, "有效日期"},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			in := baseInput()
			in.CustomFieldValues = []store.FieldValueInput{
				{FieldID: level.ID, TextValue: strPtr("A")},
				{FieldID: tc.field, TextValue: strPtr(tc.value)},
			}
			expectError(t, ts.do(http.MethodPost, wordPath, in), http.StatusBadRequest, tc.msg)
		})
	}

	// Unknown field or field from another deck.
	in = baseInput()
	in.CustomFieldValues = []store.FieldValueInput{
		{FieldID: level.ID, TextValue: strPtr("A")},
		{FieldID: otherField.ID, TextValue: strPtr("x")},
	}
	expectError(t, ts.do(http.MethodPost, wordPath, in), http.StatusBadRequest, "不属于当前词库")
	in = baseInput()
	in.CustomFieldValues = []store.FieldValueInput{
		{FieldID: level.ID, TextValue: strPtr("A")},
		{FieldID: 999999, TextValue: strPtr("x")},
	}
	expectError(t, ts.do(http.MethodPost, wordPath, in), http.StatusBadRequest, "不属于当前词库")

	// Valid values are trimmed and returned.
	in = baseInput()
	in.CustomFieldValues = []store.FieldValueInput{
		{FieldID: example.ID, TextValue: strPtr("  a happy accident  ")},
		{FieldID: note.ID, TextValue: strPtr("   ")},
		{FieldID: freq.ID, TextValue: strPtr(" -3.5 ")},
		{FieldID: firstSeen.ID, TextValue: strPtr("2026-12-17")},
		{FieldID: level.ID, TextValue: strPtr(" B2 ")},
	}
	w := ts.do(http.MethodPost, wordPath, in)
	expectStatus(t, w, http.StatusCreated)
	word := decodeJSON[createWordResponse](t, w).Word
	if len(word.CustomFieldValues) != 4 {
		t.Fatalf("custom values len = %d, want 4: %+v", len(word.CustomFieldValues), word.CustomFieldValues)
	}
	byField := map[int64]store.FieldValue{}
	for _, v := range word.CustomFieldValues {
		byField[v.FieldID] = v
	}
	if byField[example.ID].TextValue == nil || *byField[example.ID].TextValue != "a happy accident" {
		t.Fatalf("text value not trimmed: %+v", byField[example.ID])
	}
	if byField[freq.ID].TextValue == nil || *byField[freq.ID].TextValue != "-3.5" {
		t.Fatalf("number value unexpected: %+v", byField[freq.ID])
	}
	if byField[firstSeen.ID].TextValue == nil || *byField[firstSeen.ID].TextValue != "2026-12-17" {
		t.Fatalf("date value unexpected: %+v", byField[firstSeen.ID])
	}
	if _, ok := byField[note.ID]; ok {
		t.Fatalf("blank optional textarea should not be stored")
	}

	// Deleting a field removes its values from words.
	w = ts.do(http.MethodDelete, "/api/custom-fields/"+itoa(example.ID), nil)
	expectStatus(t, w, http.StatusNoContent)
	expectError(t, ts.do(http.MethodDelete, "/api/custom-fields/"+itoa(example.ID), nil), http.StatusNotFound, "自定义字段不存在")

	w = ts.do(http.MethodGet, "/api/words/"+itoa(word.ID), nil)
	expectStatus(t, w, http.StatusOK)
	after := decodeJSON[store.Word](t, w)
	if len(after.CustomFieldValues) != 3 {
		t.Fatalf("values len after field delete = %d, want 3: %+v", len(after.CustomFieldValues), after.CustomFieldValues)
	}
	for _, v := range after.CustomFieldValues {
		if v.FieldID == example.ID {
			t.Fatalf("deleted field value still present")
		}
	}
}

func TestRequiredFieldAddedLaterDoesNotRetroactivelyInvalidate(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")
	word := mustCreateWord(t, ts, deck.ID, store.WordInput{
		Spelling: "legacy",
		Senses:   []store.SenseInput{{Pos: "n.", Definition: "旧词"}},
	})
	level := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{Name: "等级", Type: "text", Required: true})

	// Existing word remains readable and listed.
	w := ts.do(http.MethodGet, "/api/decks/"+itoa(deck.ID)+"/words", nil)
	expectStatus(t, w, http.StatusOK)
	page := decodeJSON[store.WordPage](t, w)
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("existing word should still be listed: %+v", page)
	}

	// Saving the word now enforces the required field.
	update := store.WordInput{
		Spelling: "legacy",
		Senses:   []store.SenseInput{{Pos: "n.", Definition: "旧词"}},
	}
	expectError(t, ts.do(http.MethodPatch, "/api/words/"+itoa(word.ID), update), http.StatusBadRequest, "等级")

	update.CustomFieldValues = []store.FieldValueInput{{FieldID: level.ID, TextValue: strPtr("C1")}}
	w = ts.do(http.MethodPatch, "/api/words/"+itoa(word.ID), update)
	expectStatus(t, w, http.StatusOK)
	saved := decodeJSON[store.Word](t, w)
	if len(saved.CustomFieldValues) != 1 || saved.CustomFieldValues[0].TextValue == nil || *saved.CustomFieldValues[0].TextValue != "C1" {
		t.Fatalf("unexpected saved values: %+v", saved.CustomFieldValues)
	}

	// Once saved, dropping the required value is rejected again.
	expectError(t, ts.do(http.MethodPatch, "/api/words/"+itoa(word.ID), store.WordInput{
		Spelling: "legacy",
		Senses:   []store.SenseInput{{Pos: "n.", Definition: "旧词"}},
	}), http.StatusBadRequest, "等级")
}

func TestSelectFieldsOptionsAndCascade(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")
	base := "/api/decks/" + itoa(deck.ID) + "/custom-fields"

	// Creation rules for select fields.
	expectError(t, ts.do(http.MethodPost, base, store.CreateFieldInput{Name: "时态", Type: "single_select"}), http.StatusBadRequest, "至少需要一个选项")
	expectError(t, ts.do(http.MethodPost, base, store.CreateFieldInput{
		Name: "时态", Type: "single_select", Options: []store.FieldOptionInput{{Label: " "}},
	}), http.StatusBadRequest, "选项名称不能为空")
	expectError(t, ts.do(http.MethodPost, base, store.CreateFieldInput{
		Name: "时态", Type: "single_select", Options: []store.FieldOptionInput{{Label: "现在"}, {Label: " 现在 "}},
	}), http.StatusConflict, "选项名称不能重复")

	tense := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{
		Name: "时态", Type: "single_select", Required: true,
		Options: []store.FieldOptionInput{{Label: "现在"}, {Label: "过去"}},
	})
	scene := mustCreateField(t, ts, deck.ID, store.CreateFieldInput{
		Name: "场景", Type: "multi_select",
		Options: []store.FieldOptionInput{{Label: "学术"}, {Label: "口语"}, {Label: "商务"}},
	})
	if len(tense.Options) != 2 || tense.Options[0].Label != "现在" || tense.Options[1].Label != "过去" {
		t.Fatalf("unexpected tense options: %+v", tense.Options)
	}
	pastID := tense.Options[1].ID
	academicID, speakingID, businessID := scene.Options[0].ID, scene.Options[1].ID, scene.Options[2].ID

	wordPath := "/api/decks/" + itoa(deck.ID) + "/words"
	newWord := func(values []store.FieldValueInput) store.WordInput {
		return store.WordInput{
			Spelling: "analyze", Senses: []store.SenseInput{{Pos: "v.", Definition: "分析"}},
			CustomFieldValues: values,
		}
	}

	// Validation failures.
	expectError(t, ts.do(http.MethodPost, wordPath, newWord(nil)), http.StatusBadRequest, "时态")
	expectError(t, ts.do(http.MethodPost, wordPath, newWord([]store.FieldValueInput{
		{FieldID: tense.ID, OptionIDs: []int64{pastID, tense.Options[0].ID}},
	})), http.StatusBadRequest, "单选")
	expectError(t, ts.do(http.MethodPost, wordPath, newWord([]store.FieldValueInput{
		{FieldID: tense.ID, OptionIDs: []int64{999999}},
	})), http.StatusBadRequest, "选项无效")
	expectError(t, ts.do(http.MethodPost, wordPath, newWord([]store.FieldValueInput{
		{FieldID: tense.ID, OptionIDs: []int64{pastID}},
		{FieldID: scene.ID, OptionIDs: []int64{businessID, academicID, 555555}},
	})), http.StatusBadRequest, "选项无效")
	expectError(t, ts.do(http.MethodPost, wordPath, newWord([]store.FieldValueInput{
		{FieldID: tense.ID, OptionIDs: []int64{pastID}},
		{FieldID: scene.ID, OptionIDs: []int64{tense.Options[0].ID}},
	})), http.StatusBadRequest, "选项无效")
	expectError(t, ts.do(http.MethodPost, wordPath, newWord([]store.FieldValueInput{
		{FieldID: tense.ID, TextValue: strPtr("现在"), OptionIDs: []int64{pastID}},
	})), http.StatusBadRequest, "不接受文本值")

	// Multi-select values are de-duplicated and ordered by option position.
	w := ts.do(http.MethodPost, wordPath, newWord([]store.FieldValueInput{
		{FieldID: tense.ID, OptionIDs: []int64{pastID}},
		{FieldID: scene.ID, OptionIDs: []int64{businessID, academicID, businessID}},
	}))
	expectStatus(t, w, http.StatusCreated)
	word := decodeJSON[createWordResponse](t, w).Word
	valuesByField := map[int64]store.FieldValue{}
	for _, v := range word.CustomFieldValues {
		valuesByField[v.FieldID] = v
	}
	if got := valuesByField[tense.ID].OptionIDs; len(got) != 1 || got[0] != pastID {
		t.Fatalf("single select = %v, want [%d]", got, pastID)
	}
	if got := valuesByField[scene.ID].OptionIDs; len(got) != 2 || got[0] != academicID || got[1] != businessID {
		t.Fatalf("multi select = %v, want [%d %d]", got, academicID, businessID)
	}
	if valuesByField[scene.ID].TextValue != nil {
		t.Fatalf("select field should not have a text value")
	}

	// Swap option labels: IDs and selected values must be preserved, and
	// unique label constraints must not block the swap.
	w = ts.do(http.MethodPatch, "/api/custom-fields/"+itoa(scene.ID), store.UpdateFieldInput{
		Options: &[]store.FieldOptionInput{
			{ID: i64Ptr(academicID), Label: "口语"},
			{ID: i64Ptr(speakingID), Label: "学术"},
			{ID: i64Ptr(businessID), Label: "商务"},
		},
	})
	expectStatus(t, w, http.StatusOK)
	swapped := decodeJSON[store.CustomField](t, w)
	if swapped.Options[0].ID != academicID || swapped.Options[0].Label != "口语" {
		t.Fatalf("option swap failed: %+v", swapped.Options)
	}
	if swapped.Options[1].ID != speakingID || swapped.Options[1].Label != "学术" {
		t.Fatalf("option swap failed: %+v", swapped.Options)
	}
	w = ts.do(http.MethodGet, "/api/words/"+itoa(word.ID), nil)
	afterSwap := decodeJSON[store.Word](t, w)
	for _, v := range afterSwap.CustomFieldValues {
		if v.FieldID == scene.ID && (len(v.OptionIDs) != 2 || v.OptionIDs[0] != academicID || v.OptionIDs[1] != businessID) {
			t.Fatalf("option swap changed word values: %+v", v)
		}
	}

	// Remove an in-use option (academicID) and add a new option.
	w = ts.do(http.MethodPatch, "/api/custom-fields/"+itoa(scene.ID), store.UpdateFieldInput{
		Options: &[]store.FieldOptionInput{
			{ID: i64Ptr(businessID), Label: "商务"},
			{Label: "写作"},
		},
	})
	expectStatus(t, w, http.StatusOK)
	reordered := decodeJSON[store.CustomField](t, w)
	if len(reordered.Options) != 2 || reordered.Options[0].ID != businessID || reordered.Options[1].Label != "写作" {
		t.Fatalf("unexpected updated options: %+v", reordered.Options)
	}
	w = ts.do(http.MethodGet, "/api/words/"+itoa(word.ID), nil)
	afterRemove := decodeJSON[store.Word](t, w)
	for _, v := range afterRemove.CustomFieldValues {
		if v.FieldID == scene.ID {
			if len(v.OptionIDs) != 1 || v.OptionIDs[0] != businessID {
				t.Fatalf("removed/reordered option values = %v, want [%d]", v.OptionIDs, businessID)
			}
		}
	}

	// Single-select option removal clears the field value completely.
	w = ts.do(http.MethodPatch, "/api/custom-fields/"+itoa(tense.ID), store.UpdateFieldInput{
		Options: &[]store.FieldOptionInput{{ID: i64Ptr(tense.Options[0].ID), Label: "现在"}},
	})
	expectStatus(t, w, http.StatusOK)
	w = ts.do(http.MethodGet, "/api/words/"+itoa(word.ID), nil)
	afterSingleRemove := decodeJSON[store.Word](t, w)
	for _, v := range afterSingleRemove.CustomFieldValues {
		if v.FieldID == tense.ID {
			t.Fatalf("single select value should be cleared, got %+v", v)
		}
	}
	// The required single-select field is now missing on the word; saving fails.
	expectError(t, ts.do(http.MethodPatch, "/api/words/"+itoa(word.ID), store.WordInput{
		Spelling: "analyze", Senses: []store.SenseInput{{Pos: "v.", Definition: "分析"}},
	}), http.StatusBadRequest, "时态")

	// Removing all options, duplicate labels and foreign option IDs are rejected.
	expectError(t, ts.do(http.MethodPatch, "/api/custom-fields/"+itoa(scene.ID), store.UpdateFieldInput{
		Options: &[]store.FieldOptionInput{},
	}), http.StatusBadRequest, "至少需要一个选项")
	expectError(t, ts.do(http.MethodPatch, "/api/custom-fields/"+itoa(scene.ID), store.UpdateFieldInput{
		Options: &[]store.FieldOptionInput{{ID: i64Ptr(businessID), Label: "商务"}, {ID: i64Ptr(academicID), Label: " 商务 "}},
	}), http.StatusConflict, "选项名称不能重复")
	expectError(t, ts.do(http.MethodPatch, "/api/custom-fields/"+itoa(scene.ID), store.UpdateFieldInput{
		Options: &[]store.FieldOptionInput{{ID: i64Ptr(tense.Options[0].ID), Label: "别的字段选项"}},
	}), http.StatusBadRequest, "选项不存在或不属于该字段")
	expectError(t, ts.do(http.MethodPatch, "/api/custom-fields/"+itoa(scene.ID), store.UpdateFieldInput{
		Options: &[]store.FieldOptionInput{{Label: "x"}, {Label: "x"}},
	}), http.StatusConflict, "选项名称不能重复")

	// Deleting the field clears all its values.
	w = ts.do(http.MethodDelete, "/api/custom-fields/"+itoa(scene.ID), nil)
	expectStatus(t, w, http.StatusNoContent)
	w = ts.do(http.MethodGet, "/api/words/"+itoa(word.ID), nil)
	afterDelete := decodeJSON[store.Word](t, w)
	for _, v := range afterDelete.CustomFieldValues {
		if v.FieldID == scene.ID {
			t.Fatalf("deleted select field values still present: %+v", v)
		}
	}
}

func TestFieldErrorsUseChineseMessages(t *testing.T) {
	ts := newTestServer(t)
	deck := mustCreateDeck(t, ts, "Core")
	base := "/api/decks/" + itoa(deck.ID) + "/custom-fields"

	expectError(t, ts.do(http.MethodGet, "/api/decks/999999/custom-fields", nil), http.StatusNotFound, "词库不存在")
	expectError(t, ts.do(http.MethodPost, "/api/decks/999999/custom-fields", store.CreateFieldInput{Name: "x", Type: "text"}), http.StatusNotFound, "词库不存在")
	expectError(t, ts.do(http.MethodPatch, "/api/custom-fields/999999", store.UpdateFieldInput{Name: strPtr("x")}), http.StatusNotFound, "自定义字段不存在")

	w := ts.do(http.MethodPost, base, store.CreateFieldInput{Name: "bad", Type: "bogus"})
	if !strings.Contains(w.Body.String(), `"error"`) {
		t.Fatalf("expected JSON error, got %s", w.Body.String())
	}
}
