package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type normalizedFieldValue struct {
	text      *string
	optionIDs []int64
}

type normalizedWordInput struct {
	spelling    string
	spellingKey string
	senses      []Sense
	notes       []string
}

func senseKey(pos Pos, definition string) string {
	return string(pos) + "\x00" + definition
}

func normalizeWordInput(input WordInput) (normalizedWordInput, error) {
	spelling := strings.TrimSpace(input.Spelling)
	if spelling == "" {
		return normalizedWordInput{}, BadRequest("拼写不能为空")
	}
	spellingKey := strings.ToLower(spelling)

	if len(input.Senses) == 0 {
		return normalizedWordInput{}, BadRequest("至少需要一条释义")
	}
	senses := make([]Sense, 0, len(input.Senses))
	seen := make(map[string]bool, len(input.Senses))
	for _, s := range input.Senses {
		pos := Pos(strings.TrimSpace(s.Pos))
		definition := strings.TrimSpace(s.Definition)
		if _, ok := PosValues[pos]; !ok {
			return normalizedWordInput{}, BadRequest("词性无效")
		}
		if definition == "" {
			return normalizedWordInput{}, BadRequest("释义不能为空")
		}
		key := senseKey(pos, definition)
		if seen[key] {
			return normalizedWordInput{}, BadRequest("同一单词下不能有重复的词性和释义组合，请合并或删除重复项")
		}
		seen[key] = true
		senses = append(senses, Sense{Pos: pos, Definition: definition})
	}

	notes := make([]string, 0, len(input.Notes))
	for _, n := range input.Notes {
		if trimmed := strings.TrimSpace(n); trimmed != "" {
			notes = append(notes, trimmed)
		}
	}
	return normalizedWordInput{
		spelling:    spelling,
		spellingKey: spellingKey,
		senses:      senses,
		notes:       notes,
	}, nil
}

func validateCustomFieldValues(fields []CustomField, raw []FieldValueInput) (map[int64]normalizedFieldValue, error) {
	fieldsByID := make(map[int64]CustomField, len(fields))
	for _, f := range fields {
		fieldsByID[f.ID] = f
	}
	result := make(map[int64]normalizedFieldValue)
	seenFields := make(map[int64]bool, len(raw))

	for _, rv := range raw {
		f, ok := fieldsByID[rv.FieldID]
		if !ok {
			return nil, BadRequest("自定义字段不存在或不属于当前词库")
		}
		if seenFields[f.ID] {
			return nil, BadRequest("自定义字段重复提交")
		}
		seenFields[f.ID] = true

		if f.Type.IsSelect() {
			if rv.TextValue != nil && strings.TrimSpace(*rv.TextValue) != "" {
				return nil, BadRequest(fmt.Sprintf("字段“%s”为选择字段，不接受文本值", f.Name))
			}
			if len(rv.OptionIDs) == 0 {
				continue
			}
			posByID := make(map[int64]int, len(f.Options))
			for i, o := range f.Options {
				posByID[o.ID] = i
			}
			selected := make(map[int64]bool, len(rv.OptionIDs))
			ids := make([]int64, 0, len(rv.OptionIDs))
			for _, oid := range rv.OptionIDs {
				if _, ok := posByID[oid]; !ok {
					return nil, BadRequest(fmt.Sprintf("字段“%s”的选项无效", f.Name))
				}
				if !selected[oid] {
					selected[oid] = true
					ids = append(ids, oid)
				}
			}
			if f.Type == FieldTypeSingleSelect && len(ids) > 1 {
				return nil, BadRequest(fmt.Sprintf("字段“%s”为单选，只能选择一个选项", f.Name))
			}
			sort.Slice(ids, func(i, j int) bool { return posByID[ids[i]] < posByID[ids[j]] })
			result[f.ID] = normalizedFieldValue{optionIDs: ids}
			continue
		}

		if len(rv.OptionIDs) > 0 {
			return nil, BadRequest(fmt.Sprintf("字段“%s”不支持选项值", f.Name))
		}
		if rv.TextValue == nil {
			continue
		}
		val := strings.TrimSpace(*rv.TextValue)
		if val == "" {
			continue
		}
		switch f.Type {
		case FieldTypeNumber:
			if !validNumber(val) {
				return nil, BadRequest(fmt.Sprintf("字段“%s”必须是有效数字", f.Name))
			}
		case FieldTypeDate:
			if !validDate(val) {
				return nil, BadRequest(fmt.Sprintf("字段“%s”必须是有效日期（yyyy-MM-dd）", f.Name))
			}
		}
		v := val
		result[f.ID] = normalizedFieldValue{text: &v}
	}
	return result, nil
}

func enforceRequiredFields(fields []CustomField, values map[int64]normalizedFieldValue) error {
	for _, f := range fields {
		if !f.Required {
			continue
		}
		if _, ok := values[f.ID]; !ok {
			return BadRequest(fmt.Sprintf("自定义字段“%s”为必填", f.Name))
		}
	}
	return nil
}

func insertSenses(ctx context.Context, q dbtx, wordID int64, startPos int, senses []Sense) error {
	for i, s := range senses {
		if _, err := q.ExecContext(ctx, `
			INSERT INTO senses (word_id, pos, definition, position) VALUES (?, ?, ?, ?)`,
			wordID, s.Pos, s.Definition, startPos+i); err != nil {
			return err
		}
	}
	return nil
}

func insertNotes(ctx context.Context, q dbtx, wordID int64, startPos int, notes []string) error {
	for i, n := range notes {
		if _, err := q.ExecContext(ctx, `
			INSERT INTO notes (word_id, content, position) VALUES (?, ?, ?)`,
			wordID, n, startPos+i); err != nil {
			return err
		}
	}
	return nil
}

func insertFieldValue(ctx context.Context, q dbtx, wordID, fieldID int64, val normalizedFieldValue) error {
	if val.text != nil {
		if _, err := q.ExecContext(ctx, `
			INSERT INTO word_field_values (word_id, field_id, text_value) VALUES (?, ?, ?)`,
			wordID, fieldID, *val.text); err != nil {
			return err
		}
	}
	for _, oid := range val.optionIDs {
		if _, err := q.ExecContext(ctx, `
			INSERT INTO word_field_values (word_id, field_id, option_id) VALUES (?, ?, ?)`,
			wordID, fieldID, oid); err != nil {
			return err
		}
	}
	return nil
}

func insertFieldValues(ctx context.Context, q dbtx, wordID int64, values map[int64]normalizedFieldValue) error {
	for fieldID, val := range values {
		if err := insertFieldValue(ctx, q, wordID, fieldID, val); err != nil {
			return err
		}
	}
	return nil
}

func loadSenses(ctx context.Context, q dbtx, wordID int64) ([]Sense, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT pos, definition FROM senses WHERE word_id = ? ORDER BY position, id`, wordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	senses := make([]Sense, 0)
	for rows.Next() {
		var pos, definition string
		if err := rows.Scan(&pos, &definition); err != nil {
			return nil, err
		}
		senses = append(senses, Sense{Pos: Pos(pos), Definition: definition})
	}
	return senses, rows.Err()
}

func loadNotes(ctx context.Context, q dbtx, wordID int64) ([]string, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT content FROM notes WHERE word_id = ? ORDER BY position, id`, wordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	notes := make([]string, 0)
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

func hydrateWord(ctx context.Context, q dbtx, id int64) (Word, error) {
	var w Word
	err := q.QueryRowContext(ctx, `
		SELECT id, deck_id, spelling, created_at, updated_at FROM words WHERE id = ?`, id).
		Scan(&w.ID, &w.DeckID, &w.Spelling, &w.CreatedAt, &w.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Word{}, NotFound("单词不存在")
	}
	if err != nil {
		return Word{}, err
	}

	w.Senses, err = loadSenses(ctx, q, id)
	if err != nil {
		return Word{}, err
	}
	w.Notes, err = loadNotes(ctx, q, id)
	if err != nil {
		return Word{}, err
	}

	w.CustomFieldValues = make([]FieldValue, 0)
	valueRows, err := q.QueryContext(ctx, `
		SELECT v.field_id, v.text_value, v.option_id
		FROM word_field_values v
		JOIN custom_fields f ON f.id = v.field_id
		LEFT JOIN custom_field_options o ON o.id = v.option_id
		WHERE v.word_id = ?
		ORDER BY f.position, f.id, o.position, o.id`, id)
	if err != nil {
		return Word{}, err
	}
	defer valueRows.Close()
	indexByField := make(map[int64]int)
	for valueRows.Next() {
		var fieldID int64
		var textValue sql.NullString
		var optionID sql.NullInt64
		if err := valueRows.Scan(&fieldID, &textValue, &optionID); err != nil {
			return Word{}, err
		}
		if !textValue.Valid && !optionID.Valid {
			continue
		}
		idx, ok := indexByField[fieldID]
		if !ok {
			idx = len(w.CustomFieldValues)
			indexByField[fieldID] = idx
			w.CustomFieldValues = append(w.CustomFieldValues, FieldValue{FieldID: fieldID})
		}
		if textValue.Valid {
			v := textValue.String
			w.CustomFieldValues[idx].TextValue = &v
		}
		if optionID.Valid {
			w.CustomFieldValues[idx].OptionIDs = append(w.CustomFieldValues[idx].OptionIDs, optionID.Int64)
		}
	}
	if err := valueRows.Err(); err != nil {
		return Word{}, err
	}
	return w, nil
}

func (s *Store) GetWord(ctx context.Context, id int64) (Word, error) {
	return hydrateWord(ctx, s.db, id)
}

func (s *Store) ListWords(ctx context.Context, deckID int64, query, sortKey string, page int) (WordPage, error) {
	exists, err := deckExists(ctx, s.db, deckID)
	if err != nil {
		return WordPage{}, err
	}
	if !exists {
		return WordPage{}, NotFound("词库不存在")
	}

	if sortKey == "" {
		sortKey = "recent"
	}
	var orderBy string
	switch sortKey {
	case "spelling_asc":
		orderBy = "lower(w.spelling) ASC, w.id ASC"
	case "spelling_desc":
		orderBy = "lower(w.spelling) DESC, w.id DESC"
	case "recent":
		orderBy = "w.created_at DESC, w.id DESC"
	default:
		return WordPage{}, BadRequest("排序方式无效")
	}
	if page < 1 {
		return WordPage{}, BadRequest(InvalidPageMessage)
	}

	where := "w.deck_id = ?"
	baseArgs := []any{deckID}
	if term := strings.TrimSpace(query); term != "" {
		pattern := "%" + escapeLike(strings.ToLower(term)) + "%"
		conds := []string{
			`lower(w.spelling) LIKE ? ESCAPE '\'`,
			`EXISTS (SELECT 1 FROM senses s WHERE s.word_id = w.id AND lower(s.definition) LIKE ? ESCAPE '\')`,
			`EXISTS (SELECT 1 FROM notes n WHERE n.word_id = w.id AND lower(n.content) LIKE ? ESCAPE '\')`,
			`EXISTS (SELECT 1 FROM word_field_values v WHERE v.word_id = w.id AND v.text_value IS NOT NULL AND lower(v.text_value) LIKE ? ESCAPE '\')`,
			`EXISTS (SELECT 1 FROM word_field_values v JOIN custom_field_options o ON o.id = v.option_id WHERE v.word_id = w.id AND lower(o.label) LIKE ? ESCAPE '\')`,
		}
		where += " AND (" + strings.Join(conds, " OR ") + ")"
		for range conds {
			baseArgs = append(baseArgs, pattern)
		}
	}

	var total int
	countSQL := "SELECT COUNT(*) FROM words w WHERE " + where
	if err := s.db.QueryRowContext(ctx, countSQL, baseArgs...).Scan(&total); err != nil {
		return WordPage{}, err
	}

	listSQL := "SELECT w.id FROM words w WHERE " + where + " ORDER BY " + orderBy + " LIMIT ? OFFSET ?"
	args := make([]any, 0, len(baseArgs)+2)
	args = append(args, baseArgs...)
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.QueryContext(ctx, listSQL, args...)
	if err != nil {
		return WordPage{}, err
	}
	ids := make([]int64, 0, pageSize)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return WordPage{}, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return WordPage{}, err
	}
	rows.Close()

	items := make([]Word, 0, len(ids))
	for _, id := range ids {
		w, err := hydrateWord(ctx, s.db, id)
		if err != nil {
			return WordPage{}, err
		}
		items = append(items, w)
	}
	return WordPage{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *Store) CreateOrMergeWord(ctx context.Context, deckID int64, input WordInput) (Word, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Word{}, false, err
	}
	defer tx.Rollback()

	exists, err := deckExists(ctx, tx, deckID)
	if err != nil {
		return Word{}, false, err
	}
	if !exists {
		return Word{}, false, NotFound("词库不存在")
	}

	normalized, err := normalizeWordInput(input)
	if err != nil {
		return Word{}, false, err
	}
	fields, err := loadFields(ctx, tx, deckID)
	if err != nil {
		return Word{}, false, err
	}
	values, err := validateCustomFieldValues(fields, input.CustomFieldValues)
	if err != nil {
		return Word{}, false, err
	}

	wordID, merged, err := upsertWordTx(ctx, tx, deckID, fields, normalized, values)
	if err != nil {
		return Word{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Word{}, false, err
	}
	w, err := hydrateWord(ctx, s.db, wordID)
	return w, merged, err
}

// upsertWordTx applies the create-or-merge semantics inside an existing
// transaction, so single writes and batch imports share one code path.
func upsertWordTx(ctx context.Context, tx *sql.Tx, deckID int64, fields []CustomField, normalized normalizedWordInput, values map[int64]normalizedFieldValue) (int64, bool, error) {
	var existingID int64
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM words WHERE deck_id = ? AND spelling_key = ?`, deckID, normalized.spellingKey).Scan(&existingID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if err := enforceRequiredFields(fields, values); err != nil {
			return 0, false, err
		}
		now := nowString()
		res, err := tx.ExecContext(ctx, `
			INSERT INTO words (deck_id, spelling, spelling_key, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)`, deckID, normalized.spelling, normalized.spellingKey, now, now)
		if err != nil {
			return 0, false, err
		}
		wordID, err := res.LastInsertId()
		if err != nil {
			return 0, false, err
		}
		if err := insertSenses(ctx, tx, wordID, 0, normalized.senses); err != nil {
			return 0, false, err
		}
		if err := insertNotes(ctx, tx, wordID, 0, normalized.notes); err != nil {
			return 0, false, err
		}
		if err := insertFieldValues(ctx, tx, wordID, values); err != nil {
			return 0, false, err
		}
		return wordID, false, nil
	case err != nil:
		return 0, false, err
	}

	// Merge into the existing word: append new senses, notes and only fill
	// empty custom field values. Existing content is never overwritten.
	existingSenses, err := loadSenses(ctx, tx, existingID)
	if err != nil {
		return 0, false, err
	}
	existingSenseKeys := make(map[string]bool, len(existingSenses))
	for _, s := range existingSenses {
		existingSenseKeys[senseKey(s.Pos, s.Definition)] = true
	}

	var nextSensePos int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(position) + 1, 0) FROM senses WHERE word_id = ?`, existingID).Scan(&nextSensePos); err != nil {
		return 0, false, err
	}
	for _, sn := range normalized.senses {
		key := senseKey(sn.Pos, sn.Definition)
		if existingSenseKeys[key] {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO senses (word_id, pos, definition, position) VALUES (?, ?, ?, ?)`,
			existingID, sn.Pos, sn.Definition, nextSensePos); err != nil {
			return 0, false, err
		}
		nextSensePos++
		existingSenseKeys[key] = true
	}

	var nextNotePos int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(position) + 1, 0) FROM notes WHERE word_id = ?`, existingID).Scan(&nextNotePos); err != nil {
		return 0, false, err
	}
	for _, note := range normalized.notes {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO notes (word_id, content, position) VALUES (?, ?, ?)`,
			existingID, note, nextNotePos); err != nil {
			return 0, false, err
		}
		nextNotePos++
	}

	filledFields := make(map[int64]bool)
	valueRows, err := tx.QueryContext(ctx, `SELECT DISTINCT field_id FROM word_field_values WHERE word_id = ?`, existingID)
	if err != nil {
		return 0, false, err
	}
	for valueRows.Next() {
		var fieldID int64
		if err := valueRows.Scan(&fieldID); err != nil {
			valueRows.Close()
			return 0, false, err
		}
		filledFields[fieldID] = true
	}
	if err := valueRows.Err(); err != nil {
		valueRows.Close()
		return 0, false, err
	}
	valueRows.Close()
	for fieldID, val := range values {
		if filledFields[fieldID] {
			continue
		}
		if err := insertFieldValue(ctx, tx, existingID, fieldID, val); err != nil {
			return 0, false, err
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE words SET updated_at = ? WHERE id = ?`, nowString(), existingID); err != nil {
		return 0, false, err
	}
	return existingID, true, nil
}

func (s *Store) UpdateWord(ctx context.Context, id int64, input WordInput) (Word, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Word{}, err
	}
	defer tx.Rollback()

	var deckID int64
	err = tx.QueryRowContext(ctx, `SELECT deck_id FROM words WHERE id = ?`, id).Scan(&deckID)
	if errors.Is(err, sql.ErrNoRows) {
		return Word{}, NotFound("单词不存在")
	}
	if err != nil {
		return Word{}, err
	}

	normalized, err := normalizeWordInput(input)
	if err != nil {
		return Word{}, err
	}

	conflict, err := existsQuery(ctx, tx, `
		SELECT 1 FROM words WHERE deck_id = ? AND spelling_key = ? AND id <> ?`,
		deckID, normalized.spellingKey, id)
	if err != nil {
		return Word{}, err
	}
	if conflict {
		return Word{}, Conflict("该词库已存在相同拼写的单词")
	}

	fields, err := loadFields(ctx, tx, deckID)
	if err != nil {
		return Word{}, err
	}
	values, err := validateCustomFieldValues(fields, input.CustomFieldValues)
	if err != nil {
		return Word{}, err
	}
	if err := enforceRequiredFields(fields, values); err != nil {
		return Word{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE words SET spelling = ?, spelling_key = ?, updated_at = ? WHERE id = ?`,
		normalized.spelling, normalized.spellingKey, nowString(), id); err != nil {
		return Word{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM senses WHERE word_id = ?`, id); err != nil {
		return Word{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM notes WHERE word_id = ?`, id); err != nil {
		return Word{}, err
	}
	if err := insertSenses(ctx, tx, id, 0, normalized.senses); err != nil {
		return Word{}, err
	}
	if err := insertNotes(ctx, tx, id, 0, normalized.notes); err != nil {
		return Word{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM word_field_values WHERE word_id = ?`, id); err != nil {
		return Word{}, err
	}
	if err := insertFieldValues(ctx, tx, id, values); err != nil {
		return Word{}, err
	}
	if err := tx.Commit(); err != nil {
		return Word{}, err
	}
	return hydrateWord(ctx, s.db, id)
}

func (s *Store) DeleteWord(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM words WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return NotFound("单词不存在")
	}
	return nil
}

func (s *Store) WordExists(ctx context.Context, deckID int64, spelling string) (bool, error) {
	exists, err := deckExists(ctx, s.db, deckID)
	if err != nil {
		return false, err
	}
	if !exists {
		return false, NotFound("词库不存在")
	}
	key := normalizeKey(spelling)
	if key == "" {
		return false, nil
	}
	return existsQuery(ctx, s.db, `
		SELECT 1 FROM words WHERE deck_id = ? AND spelling_key = ? LIMIT 1`, deckID, key)
}
