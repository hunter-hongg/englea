package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type validatedValue struct {
	text      *string
	optionIDs []int64
}

func validateWordInput(input WordInput) (string, string, []Sense, []string, error) {
	spelling := trimText(input.Spelling)
	if spelling == "" {
		return "", "", nil, nil, BadRequest("拼写不能为空")
	}
	spellingKey := strings.ToLower(spelling)

	if len(input.Senses) == 0 {
		return "", "", nil, nil, BadRequest("至少需要一条释义")
	}
	senses := make([]Sense, 0, len(input.Senses))
	seen := make(map[string]bool, len(input.Senses))
	for _, s := range input.Senses {
		pos := trimText(s.Pos)
		definition := trimText(s.Definition)
		if _, ok := PosValues[pos]; !ok {
			return "", "", nil, nil, BadRequest("词性无效")
		}
		if definition == "" {
			return "", "", nil, nil, BadRequest("释义不能为空")
		}
		key := pos + "\x00" + definition
		if seen[key] {
			return "", "", nil, nil, BadRequest("同一单词下不能有重复的词性和释义组合，请合并或删除重复项")
		}
		seen[key] = true
		senses = append(senses, Sense{Pos: pos, Definition: definition})
	}

	notes := make([]string, 0, len(input.Notes))
	for _, n := range input.Notes {
		if trimmed := trimText(n); trimmed != "" {
			notes = append(notes, trimmed)
		}
	}
	return spelling, spellingKey, senses, notes, nil
}

func validateCustomFieldValues(fields []CustomField, raw []FieldValueInput) (map[int64]validatedValue, error) {
	fieldsByID := make(map[int64]CustomField, len(fields))
	for _, f := range fields {
		fieldsByID[f.ID] = f
	}
	result := make(map[int64]validatedValue)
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

		if SelectFieldTypes[f.Type] {
			if rv.TextValue != nil && trimText(*rv.TextValue) != "" {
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
			if f.Type == "single_select" && len(ids) > 1 {
				return nil, BadRequest(fmt.Sprintf("字段“%s”为单选，只能选择一个选项", f.Name))
			}
			sort.Slice(ids, func(i, j int) bool { return posByID[ids[i]] < posByID[ids[j]] })
			result[f.ID] = validatedValue{optionIDs: ids}
			continue
		}

		if len(rv.OptionIDs) > 0 {
			return nil, BadRequest(fmt.Sprintf("字段“%s”不支持选项值", f.Name))
		}
		if rv.TextValue == nil {
			continue
		}
		val := trimText(*rv.TextValue)
		if val == "" {
			continue
		}
		switch f.Type {
		case "number":
			if !validNumber(val) {
				return nil, BadRequest(fmt.Sprintf("字段“%s”必须是有效数字", f.Name))
			}
		case "date":
			if !validDate(val) {
				return nil, BadRequest(fmt.Sprintf("字段“%s”必须是有效日期（yyyy-MM-dd）", f.Name))
			}
		}
		v := val
		result[f.ID] = validatedValue{text: &v}
	}
	return result, nil
}

func enforceRequiredFields(fields []CustomField, values map[int64]validatedValue) error {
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

func insertFieldValue(ctx context.Context, q dbtx, wordID, fieldID int64, val validatedValue) error {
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

func insertFieldValues(ctx context.Context, q dbtx, wordID int64, values map[int64]validatedValue) error {
	for fieldID, val := range values {
		if err := insertFieldValue(ctx, q, wordID, fieldID, val); err != nil {
			return err
		}
	}
	return nil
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

	w.Senses = make([]Sense, 0)
	senseRows, err := q.QueryContext(ctx, `
		SELECT pos, definition FROM senses WHERE word_id = ? ORDER BY position, id`, id)
	if err != nil {
		return Word{}, err
	}
	for senseRows.Next() {
		var s Sense
		if err := senseRows.Scan(&s.Pos, &s.Definition); err != nil {
			senseRows.Close()
			return Word{}, err
		}
		w.Senses = append(w.Senses, s)
	}
	if err := senseRows.Err(); err != nil {
		senseRows.Close()
		return Word{}, err
	}
	senseRows.Close()

	w.Notes = make([]string, 0)
	noteRows, err := q.QueryContext(ctx, `
		SELECT content FROM notes WHERE word_id = ? ORDER BY position, id`, id)
	if err != nil {
		return Word{}, err
	}
	for noteRows.Next() {
		var n string
		if err := noteRows.Scan(&n); err != nil {
			noteRows.Close()
			return Word{}, err
		}
		w.Notes = append(w.Notes, n)
	}
	if err := noteRows.Err(); err != nil {
		noteRows.Close()
		return Word{}, err
	}
	noteRows.Close()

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
	indexByField := make(map[int64]int)
	for valueRows.Next() {
		var fieldID int64
		var textValue sql.NullString
		var optionID sql.NullInt64
		if err := valueRows.Scan(&fieldID, &textValue, &optionID); err != nil {
			valueRows.Close()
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
		valueRows.Close()
		return Word{}, err
	}
	valueRows.Close()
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
		return WordPage{}, BadRequest("页码必须大于等于 1")
	}

	where := "w.deck_id = ?"
	baseArgs := []any{deckID}
	if term := trimText(query); term != "" {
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

	spelling, spellingKey, senses, notes, err := validateWordInput(input)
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

	var existingID int64
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM words WHERE deck_id = ? AND spelling_key = ?`, deckID, spellingKey).Scan(&existingID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if err := enforceRequiredFields(fields, values); err != nil {
			return Word{}, false, err
		}
		now := nowString()
		res, err := tx.ExecContext(ctx, `
			INSERT INTO words (deck_id, spelling, spelling_key, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)`, deckID, spelling, spellingKey, now, now)
		if err != nil {
			return Word{}, false, err
		}
		wordID, err := res.LastInsertId()
		if err != nil {
			return Word{}, false, err
		}
		if err := insertSenses(ctx, tx, wordID, 0, senses); err != nil {
			return Word{}, false, err
		}
		if err := insertNotes(ctx, tx, wordID, 0, notes); err != nil {
			return Word{}, false, err
		}
		if err := insertFieldValues(ctx, tx, wordID, values); err != nil {
			return Word{}, false, err
		}
		if err := tx.Commit(); err != nil {
			return Word{}, false, err
		}
		w, err := hydrateWord(ctx, s.db, wordID)
		return w, false, err
	case err != nil:
		return Word{}, false, err
	}

	// Merge into the existing word: append new senses, notes and only fill
	// empty custom field values. Existing content is never overwritten.
	existingSenseKeys := make(map[string]bool)
	rows, err := tx.QueryContext(ctx, `SELECT pos, definition FROM senses WHERE word_id = ?`, existingID)
	if err != nil {
		return Word{}, false, err
	}
	for rows.Next() {
		var pos, def string
		if err := rows.Scan(&pos, &def); err != nil {
			rows.Close()
			return Word{}, false, err
		}
		existingSenseKeys[pos+"\x00"+def] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return Word{}, false, err
	}
	rows.Close()

	var nextSensePos int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(position) + 1, 0) FROM senses WHERE word_id = ?`, existingID).Scan(&nextSensePos); err != nil {
		return Word{}, false, err
	}
	for _, sn := range senses {
		key := sn.Pos + "\x00" + sn.Definition
		if existingSenseKeys[key] {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO senses (word_id, pos, definition, position) VALUES (?, ?, ?, ?)`,
			existingID, sn.Pos, sn.Definition, nextSensePos); err != nil {
			return Word{}, false, err
		}
		nextSensePos++
		existingSenseKeys[key] = true
	}

	var nextNotePos int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(position) + 1, 0) FROM notes WHERE word_id = ?`, existingID).Scan(&nextNotePos); err != nil {
		return Word{}, false, err
	}
	for _, note := range notes {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO notes (word_id, content, position) VALUES (?, ?, ?)`,
			existingID, note, nextNotePos); err != nil {
			return Word{}, false, err
		}
		nextNotePos++
	}

	filledFields := make(map[int64]bool)
	valueRows, err := tx.QueryContext(ctx, `SELECT DISTINCT field_id FROM word_field_values WHERE word_id = ?`, existingID)
	if err != nil {
		return Word{}, false, err
	}
	for valueRows.Next() {
		var fieldID int64
		if err := valueRows.Scan(&fieldID); err != nil {
			valueRows.Close()
			return Word{}, false, err
		}
		filledFields[fieldID] = true
	}
	if err := valueRows.Err(); err != nil {
		valueRows.Close()
		return Word{}, false, err
	}
	valueRows.Close()
	for fieldID, val := range values {
		if filledFields[fieldID] {
			continue
		}
		if err := insertFieldValue(ctx, tx, existingID, fieldID, val); err != nil {
			return Word{}, false, err
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE words SET updated_at = ? WHERE id = ?`, nowString(), existingID); err != nil {
		return Word{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Word{}, false, err
	}
	w, err := hydrateWord(ctx, s.db, existingID)
	return w, true, err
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

	spelling, spellingKey, senses, notes, err := validateWordInput(input)
	if err != nil {
		return Word{}, err
	}

	var otherID int64
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM words WHERE deck_id = ? AND spelling_key = ? AND id <> ?`,
		deckID, spellingKey, id).Scan(&otherID)
	if err == nil {
		return Word{}, Conflict("该词库已存在相同拼写的单词")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Word{}, err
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
		spelling, spellingKey, nowString(), id); err != nil {
		return Word{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM senses WHERE word_id = ?`, id); err != nil {
		return Word{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM notes WHERE word_id = ?`, id); err != nil {
		return Word{}, err
	}
	if err := insertSenses(ctx, tx, id, 0, senses); err != nil {
		return Word{}, err
	}
	if err := insertNotes(ctx, tx, id, 0, notes); err != nil {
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
	var one int
	err = s.db.QueryRowContext(ctx, `
		SELECT 1 FROM words WHERE deck_id = ? AND spelling_key = ? LIMIT 1`, deckID, key).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
