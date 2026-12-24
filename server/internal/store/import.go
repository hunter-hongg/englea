package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// DeckImport mirrors DeckExport so a file can move between decks: field values
// are expressed with field names and option labels, never database IDs.
type DeckImport struct {
	Fields []DeckImportField `json:"fields"`
	Words  []DeckImportWord  `json:"words"`
}

type DeckImportField struct {
	Name string `json:"name"`
	// Type is empty for CSV columns, which carry no type information.
	Type     FieldType `json:"type"`
	Required bool      `json:"required"`
	Options  []string  `json:"options"`
}

type DeckImportValue struct {
	Name         string   `json:"name"`
	Text         *string  `json:"text"`
	OptionLabels []string `json:"optionLabels"`
}

type DeckImportWord struct {
	SourceLine        int               `json:"sourceLine"`
	Spelling          string            `json:"spelling"`
	Senses            []SenseInput      `json:"senses"`
	Notes             []string          `json:"notes"`
	CustomFieldValues []DeckImportValue `json:"customFieldValues"`
}

type ImportResult struct {
	Created int `json:"created"`
	Merged  int `json:"merged"`
}

// withLine prefixes a user-facing error with the failing source line so the
// import can point at the offending row.
func withLine(line int, err error) error {
	if line <= 0 {
		return err
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return &AppError{Status: appErr.Status, Message: fmt.Sprintf("第 %d 行：%s", line, appErr.Message)}
	}
	return err
}

func (s *Store) ImportDeck(ctx context.Context, deckID int64, input DeckImport) (ImportResult, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ImportResult{}, err
	}
	defer tx.Rollback()

	exists, err := deckExists(ctx, tx, deckID)
	if err != nil {
		return ImportResult{}, err
	}
	if !exists {
		return ImportResult{}, NotFound("词库不存在")
	}
	if len(input.Words) == 0 {
		return ImportResult{}, BadRequest("文件为空")
	}

	fields, err := alignImportFields(ctx, tx, deckID, input.Fields)
	if err != nil {
		return ImportResult{}, err
	}

	fieldByKey := make(map[string]CustomField, len(fields))
	optionIDs := make(map[int64]map[string]int64, len(fields))
	for _, f := range fields {
		fieldByKey[normalizeKey(f.Name)] = f
		ids := make(map[string]int64, len(f.Options))
		for _, o := range f.Options {
			ids[normalizeKey(o.Label)] = o.ID
		}
		optionIDs[f.ID] = ids
	}

	var result ImportResult
	for _, w := range input.Words {
		values, err := translateImportValues(w, fieldByKey, optionIDs)
		if err != nil {
			return ImportResult{}, withLine(w.SourceLine, err)
		}
		wordInput := WordInput{
			Spelling:          w.Spelling,
			Senses:            w.Senses,
			Notes:             w.Notes,
			CustomFieldValues: values,
		}
		normalized, err := normalizeWordInput(wordInput)
		if err != nil {
			return ImportResult{}, withLine(w.SourceLine, err)
		}
		normalizedValues, err := validateCustomFieldValues(fields, values)
		if err != nil {
			return ImportResult{}, withLine(w.SourceLine, err)
		}
		_, merged, err := upsertWordTx(ctx, tx, deckID, fields, normalized, normalizedValues)
		if err != nil {
			return ImportResult{}, withLine(w.SourceLine, err)
		}
		if merged {
			result.Merged++
		} else {
			result.Created++
		}
	}

	if err := tx.Commit(); err != nil {
		return ImportResult{}, err
	}
	return result, nil
}

// alignImportFields reuses the deck's existing fields by name, creates the ones
// the file declares but the deck lacks, and adds missing options. Everything
// runs inside the import transaction so a later failure rolls it back too.
func alignImportFields(ctx context.Context, tx *sql.Tx, deckID int64, importFields []DeckImportField) ([]CustomField, error) {
	fields, err := loadFields(ctx, tx, deckID)
	if err != nil {
		return nil, err
	}
	indexByKey := make(map[string]int, len(fields))
	for i, f := range fields {
		indexByKey[normalizeKey(f.Name)] = i
	}

	for _, imp := range importFields {
		name, nameKey, err := validateFieldName(imp.Name)
		if err != nil {
			return nil, err
		}
		fieldType := imp.Type
		if fieldType != "" {
			if err := validateFieldType(fieldType); err != nil {
				return nil, err
			}
		}
		if idx, ok := indexByKey[nameKey]; ok {
			existing := fields[idx]
			if fieldType == "" {
				fieldType = existing.Type
			} else if fieldType != existing.Type {
				return nil, BadRequest(fmt.Sprintf("字段“%s”类型不一致", existing.Name))
			}
		} else if fieldType == "" {
			fieldType = FieldTypeText
		}
		labels := make([]string, 0, len(imp.Options))
		switch {
		case fieldType.IsSelect() && len(imp.Options) > 0:
			if labels, _, err = parseOptionLabels(toOptionInputs(imp.Options)); err != nil {
				return nil, err
			}
		case fieldType.IsSelect():
			if _, ok := indexByKey[nameKey]; !ok {
				return nil, BadRequest(fmt.Sprintf("字段“%s”至少需要一个选项", name))
			}
		case len(imp.Options) > 0:
			return nil, BadRequest(fmt.Sprintf("字段“%s”不支持选项", name))
		}

		if idx, ok := indexByKey[nameKey]; ok {
			if err := addMissingOptions(ctx, tx, fields[idx], labels); err != nil {
				return nil, err
			}
			continue
		}

		var pos int
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), -1) + 1 FROM custom_fields WHERE deck_id = ?`, deckID).Scan(&pos); err != nil {
			return nil, err
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO custom_fields (deck_id, name, name_key, type, required, position)
			VALUES (?, ?, ?, ?, ?, ?)`,
			deckID, name, nameKey, fieldType, boolToInt(imp.Required), pos)
		if err != nil {
			return nil, err
		}
		fieldID, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		for i, label := range labels {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO custom_field_options (field_id, label, label_key, position)
				VALUES (?, ?, ?, ?)`, fieldID, label, normalizeKey(label), i); err != nil {
				return nil, err
			}
		}
		// Track the field so a file declaring it twice adds options, not a duplicate.
		options := make([]FieldOption, 0, len(labels))
		for _, label := range labels {
			options = append(options, FieldOption{Label: label})
		}
		indexByKey[nameKey] = len(fields)
		fields = append(fields, CustomField{
			ID: fieldID, DeckID: deckID, Name: name, Type: fieldType,
			Required: imp.Required, Position: pos, Options: options,
		})
	}

	return loadFields(ctx, tx, deckID)
}

func toOptionInputs(labels []string) []FieldOptionInput {
	out := make([]FieldOptionInput, 0, len(labels))
	for _, l := range labels {
		out = append(out, FieldOptionInput{Label: l})
	}
	return out
}

func addMissingOptions(ctx context.Context, tx *sql.Tx, field CustomField, labels []string) error {
	existing := make(map[string]bool, len(field.Options))
	nextPos := 0
	for _, o := range field.Options {
		existing[normalizeKey(o.Label)] = true
		nextPos++
	}
	for _, label := range labels {
		key := normalizeKey(label)
		if existing[key] {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO custom_field_options (field_id, label, label_key, position)
			VALUES (?, ?, ?, ?)`, field.ID, label, key, nextPos); err != nil {
			return err
		}
		existing[key] = true
		nextPos++
	}
	return nil
}

func translateImportValues(w DeckImportWord, fieldByKey map[string]CustomField, optionIDs map[int64]map[string]int64) ([]FieldValueInput, error) {
	values := make([]FieldValueInput, 0, len(w.CustomFieldValues))
	for _, v := range w.CustomFieldValues {
		field, ok := fieldByKey[normalizeKey(v.Name)]
		if !ok {
			return nil, BadRequest(fmt.Sprintf("自定义字段“%s”不存在", v.Name))
		}
		fv := FieldValueInput{FieldID: field.ID, TextValue: v.Text}
		labels := v.OptionLabels
		// CSV has no way to carry option IDs, so a select field's cell is read as
		// option labels joined by MultiOptionSeparator.
		if field.Type.IsSelect() && len(labels) == 0 && v.Text != nil {
			for _, part := range strings.Split(*v.Text, MultiOptionSeparator) {
				if label := strings.TrimSpace(part); label != "" {
					labels = append(labels, label)
				}
			}
			fv.TextValue = nil
		}
		for _, label := range labels {
			id, ok := optionIDs[field.ID][normalizeKey(label)]
			if !ok {
				return nil, BadRequest(fmt.Sprintf("字段“%s”的选项“%s”不存在", field.Name, label))
			}
			fv.OptionIDs = append(fv.OptionIDs, id)
		}
		values = append(values, fv)
	}
	return values, nil
}
