package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

func loadOptions(ctx context.Context, q dbtx, fieldID int64) ([]FieldOption, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT id, label FROM custom_field_options
		WHERE field_id = ? ORDER BY position, id`, fieldID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	opts := make([]FieldOption, 0)
	for rows.Next() {
		var o FieldOption
		if err := rows.Scan(&o.ID, &o.Label); err != nil {
			return nil, err
		}
		opts = append(opts, o)
	}
	return opts, rows.Err()
}

func loadFields(ctx context.Context, q dbtx, deckID int64) ([]CustomField, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT id, deck_id, name, type, required, position
		FROM custom_fields WHERE deck_id = ? ORDER BY position, id`, deckID)
	if err != nil {
		return nil, err
	}
	fields := make([]CustomField, 0)
	for rows.Next() {
		var f CustomField
		var req int
		if err := rows.Scan(&f.ID, &f.DeckID, &f.Name, &f.Type, &req, &f.Position); err != nil {
			rows.Close()
			return nil, err
		}
		f.Required = req != 0
		fields = append(fields, f)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range fields {
		opts, err := loadOptions(ctx, q, fields[i].ID)
		if err != nil {
			return nil, err
		}
		fields[i].Options = opts
	}
	return fields, nil
}

func getField(ctx context.Context, q dbtx, id int64) (CustomField, error) {
	var f CustomField
	var req int
	err := q.QueryRowContext(ctx, `
		SELECT id, deck_id, name, type, required, position
		FROM custom_fields WHERE id = ?`, id).
		Scan(&f.ID, &f.DeckID, &f.Name, &f.Type, &req, &f.Position)
	if errors.Is(err, sql.ErrNoRows) {
		return CustomField{}, NotFound("自定义字段不存在")
	}
	if err != nil {
		return CustomField{}, err
	}
	f.Required = req != 0
	opts, err := loadOptions(ctx, q, f.ID)
	if err != nil {
		return CustomField{}, err
	}
	f.Options = opts
	return f, nil
}

func (s *Store) ListFields(ctx context.Context, deckID int64) ([]CustomField, error) {
	exists, err := deckExists(ctx, s.db, deckID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, NotFound("词库不存在")
	}
	return loadFields(ctx, s.db, deckID)
}

func validateSelectOptions(options []FieldOptionInput) ([]string, error) {
	if len(options) == 0 {
		return nil, BadRequest("单选或多选字段至少需要一个选项")
	}
	labels := make([]string, 0, len(options))
	seen := make(map[string]bool, len(options))
	for _, o := range options {
		label := trimText(o.Label)
		if label == "" {
			return nil, BadRequest("选项名称不能为空")
		}
		key := strings.ToLower(label)
		if seen[key] {
			return nil, BadRequest("选项名称不能重复")
		}
		seen[key] = true
		labels = append(labels, label)
	}
	return labels, nil
}

func validateFieldName(name string) (string, string, error) {
	trimmed := trimText(name)
	if trimmed == "" {
		return "", "", BadRequest("字段名称不能为空")
	}
	key := normalizeKey(trimmed)
	if reservedFieldNames[key] {
		return "", "", BadRequest("字段名称不能与核心属性（拼写、释义、词性、备注）重名")
	}
	return trimmed, key, nil
}

func validateFieldType(t string) error {
	if !FieldTypes[t] {
		return BadRequest("字段类型无效")
	}
	return nil
}

func (s *Store) CreateField(ctx context.Context, deckID int64, input CreateFieldInput) (CustomField, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CustomField{}, err
	}
	defer tx.Rollback()

	exists, err := deckExists(ctx, tx, deckID)
	if err != nil {
		return CustomField{}, err
	}
	if !exists {
		return CustomField{}, NotFound("词库不存在")
	}

	name, nameKey, err := validateFieldName(input.Name)
	if err != nil {
		return CustomField{}, err
	}
	if err := validateFieldType(input.Type); err != nil {
		return CustomField{}, err
	}

	isSelect := SelectFieldTypes[input.Type]
	var labels []string
	if isSelect {
		labels, err = validateSelectOptions(input.Options)
		if err != nil {
			return CustomField{}, err
		}
	} else if len(input.Options) > 0 {
		return CustomField{}, BadRequest("该字段类型不支持选项")
	}

	var otherID int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM custom_fields WHERE deck_id = ? AND name_key = ?`, deckID, nameKey).Scan(&otherID)
	if err == nil {
		return CustomField{}, Conflict("字段名称已存在")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return CustomField{}, err
	}

	var pos int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), -1) + 1 FROM custom_fields WHERE deck_id = ?`, deckID).Scan(&pos); err != nil {
		return CustomField{}, err
	}

	res, err := tx.ExecContext(ctx, `
		INSERT INTO custom_fields (deck_id, name, name_key, type, required, position)
		VALUES (?, ?, ?, ?, ?, ?)`,
		deckID, name, nameKey, input.Type, boolToInt(input.Required), pos)
	if err != nil {
		return CustomField{}, err
	}
	fieldID, err := res.LastInsertId()
	if err != nil {
		return CustomField{}, err
	}
	for i, label := range labels {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO custom_field_options (field_id, label, label_key, position)
			VALUES (?, ?, ?, ?)`, fieldID, label, strings.ToLower(label), i); err != nil {
			return CustomField{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return CustomField{}, err
	}
	return getField(ctx, s.db, fieldID)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (s *Store) UpdateField(ctx context.Context, id int64, input UpdateFieldInput) (CustomField, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CustomField{}, err
	}
	defer tx.Rollback()

	var f CustomField
	var req int
	err = tx.QueryRowContext(ctx, `
		SELECT id, deck_id, name, type, required, position
		FROM custom_fields WHERE id = ?`, id).
		Scan(&f.ID, &f.DeckID, &f.Name, &f.Type, &req, &f.Position)
	if errors.Is(err, sql.ErrNoRows) {
		return CustomField{}, NotFound("自定义字段不存在")
	}
	if err != nil {
		return CustomField{}, err
	}
	f.Required = req != 0
	existingOpts, err := loadOptions(ctx, tx, id)
	if err != nil {
		return CustomField{}, err
	}
	f.Options = existingOpts

	if input.Type != nil && *input.Type != f.Type {
		return CustomField{}, Conflict("字段类型不可修改")
	}

	newName := f.Name
	newNameKey := normalizeKey(f.Name)
	if input.Name != nil {
		n, nk, err := validateFieldName(*input.Name)
		if err != nil {
			return CustomField{}, err
		}
		var otherID int64
		err = tx.QueryRowContext(ctx, `
			SELECT id FROM custom_fields WHERE deck_id = ? AND name_key = ? AND id <> ?`,
			f.DeckID, nk, id).Scan(&otherID)
		if err == nil {
			return CustomField{}, Conflict("字段名称已存在")
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return CustomField{}, err
		}
		newName, newNameKey = n, nk
	}

	newRequired := f.Required
	if input.Required != nil {
		newRequired = *input.Required
	}

	isSelect := SelectFieldTypes[f.Type]
	if input.Options != nil {
		if !isSelect {
			if len(*input.Options) > 0 {
				return CustomField{}, BadRequest("该字段类型不支持选项")
			}
		} else if err := updateFieldOptions(ctx, tx, f, *input.Options); err != nil {
			return CustomField{}, err
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE custom_fields SET name = ?, name_key = ?, required = ? WHERE id = ?`,
		newName, newNameKey, boolToInt(newRequired), id); err != nil {
		return CustomField{}, err
	}
	if err := tx.Commit(); err != nil {
		return CustomField{}, err
	}
	return getField(ctx, s.db, id)
}

func updateFieldOptions(ctx context.Context, tx dbtx, f CustomField, opts []FieldOptionInput) error {
	if len(opts) == 0 {
		return BadRequest("单选或多选字段至少需要一个选项")
	}

	existing := make(map[int64]bool, len(f.Options))
	for _, o := range f.Options {
		existing[o.ID] = true
	}

	type parsedOption struct {
		ID       *int64
		Label    string
		LabelKey string
	}
	parsed := make([]parsedOption, 0, len(opts))
	seenLabels := make(map[string]bool, len(opts))
	keptIDs := make(map[int64]bool, len(opts))
	for _, o := range opts {
		label := trimText(o.Label)
		if label == "" {
			return BadRequest("选项名称不能为空")
		}
		labelKey := strings.ToLower(label)
		if seenLabels[labelKey] {
			return BadRequest("选项名称不能重复")
		}
		seenLabels[labelKey] = true
		if o.ID != nil {
			if !existing[*o.ID] {
				return BadRequest("选项不存在或不属于该字段")
			}
			if keptIDs[*o.ID] {
				return BadRequest("选项重复提交")
			}
			keptIDs[*o.ID] = true
		}
		parsed = append(parsed, parsedOption{ID: o.ID, Label: label, LabelKey: labelKey})
	}

	for id := range existing {
		if !keptIDs[id] {
			if _, err := tx.ExecContext(ctx, `DELETE FROM custom_field_options WHERE id = ? AND field_id = ?`, id, f.ID); err != nil {
				return err
			}
		}
	}
	// Move kept options to temporary keys first so label swaps/renames cannot
	// collide with the per-field unique constraint.
	for _, p := range parsed {
		if p.ID != nil {
			if _, err := tx.ExecContext(ctx, `
				UPDATE custom_field_options SET label_key = ? WHERE id = ? AND field_id = ?`,
				fmt.Sprintf("\x1f%d", *p.ID), *p.ID, f.ID); err != nil {
				return err
			}
		}
	}
	for i, p := range parsed {
		if p.ID != nil {
			if _, err := tx.ExecContext(ctx, `
				UPDATE custom_field_options SET label = ?, label_key = ?, position = ?
				WHERE id = ? AND field_id = ?`,
				p.Label, p.LabelKey, i, *p.ID, f.ID); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO custom_field_options (field_id, label, label_key, position)
				VALUES (?, ?, ?, ?)`, f.ID, p.Label, p.LabelKey, i); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) ReorderFields(ctx context.Context, deckID int64, fieldIDs []int64) ([]CustomField, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	exists, err := deckExists(ctx, tx, deckID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, NotFound("词库不存在")
	}
	fields, err := loadFields(ctx, tx, deckID)
	if err != nil {
		return nil, err
	}
	if len(fieldIDs) != len(fields) {
		return nil, BadRequest("字段排序列表无效")
	}
	existing := make(map[int64]bool, len(fields))
	for _, f := range fields {
		existing[f.ID] = true
	}
	seen := make(map[int64]bool, len(fieldIDs))
	for _, id := range fieldIDs {
		if !existing[id] || seen[id] {
			return nil, BadRequest("字段排序列表无效")
		}
		seen[id] = true
	}
	for pos, id := range fieldIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE custom_fields SET position = ? WHERE id = ? AND deck_id = ?`, pos, id, deckID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.ListFields(ctx, deckID)
}

func (s *Store) DeleteField(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM custom_fields WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return NotFound("自定义字段不存在")
	}
	return nil
}
