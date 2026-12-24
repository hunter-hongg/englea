package store

import (
	"context"
	"database/sql"
	"errors"
)

// MultiOptionSeparator joins multi-select labels inside one CSV cell.
const MultiOptionSeparator = "、"

// DeckExport is a portable snapshot of a deck: no database IDs, field values
// are expressed with field names and option labels so the file can be imported
// into any deck.
type DeckExport struct {
	Name   string            `json:"name"`
	Fields []DeckExportField `json:"fields"`
	Words  []DeckExportWord  `json:"words"`
}

type DeckExportField struct {
	Name     string    `json:"name"`
	Type     FieldType `json:"type"`
	Required bool      `json:"required"`
	Options  []string  `json:"options,omitempty"`
}

type DeckExportValue struct {
	Name         string   `json:"name"`
	Text         *string  `json:"text,omitempty"`
	OptionLabels []string `json:"optionLabels,omitempty"`
}

type DeckExportWord struct {
	Spelling          string            `json:"spelling"`
	Senses            []Sense           `json:"senses"`
	Notes             []string          `json:"notes"`
	CustomFieldValues []DeckExportValue `json:"customFieldValues"`
}

func (s *Store) ExportDeck(ctx context.Context, deckID int64) (DeckExport, error) {
	var out DeckExport
	err := s.db.QueryRowContext(ctx, `SELECT name FROM decks WHERE id = ?`, deckID).Scan(&out.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DeckExport{}, NotFound("词库不存在")
		}
		return DeckExport{}, err
	}

	fields, err := loadFields(ctx, s.db, deckID)
	if err != nil {
		return DeckExport{}, err
	}
	fieldNames := make(map[int64]string, len(fields))
	optionLabels := make(map[int64]string)
	out.Fields = make([]DeckExportField, 0, len(fields))
	for _, f := range fields {
		fieldNames[f.ID] = f.Name
		exp := DeckExportField{Name: f.Name, Type: f.Type, Required: f.Required}
		for _, o := range f.Options {
			optionLabels[o.ID] = o.Label
			exp.Options = append(exp.Options, o.Label)
		}
		out.Fields = append(out.Fields, exp)
	}

	rows, err := s.db.QueryContext(ctx, `SELECT id FROM words WHERE deck_id = ? ORDER BY created_at, id`, deckID)
	if err != nil {
		return DeckExport{}, err
	}
	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return DeckExport{}, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return DeckExport{}, err
	}
	rows.Close()

	out.Words = make([]DeckExportWord, 0, len(ids))
	for _, id := range ids {
		w, err := hydrateWord(ctx, s.db, id)
		if err != nil {
			return DeckExport{}, err
		}
		exp := DeckExportWord{
			Spelling:          w.Spelling,
			Senses:            w.Senses,
			Notes:             w.Notes,
			CustomFieldValues: make([]DeckExportValue, 0, len(w.CustomFieldValues)),
		}
		for _, v := range w.CustomFieldValues {
			name, ok := fieldNames[v.FieldID]
			if !ok {
				continue
			}
			val := DeckExportValue{Name: name, Text: v.TextValue}
			for _, oid := range v.OptionIDs {
				if label, ok := optionLabels[oid]; ok {
					val.OptionLabels = append(val.OptionLabels, label)
				}
			}
			exp.CustomFieldValues = append(exp.CustomFieldValues, val)
		}
		out.Words = append(out.Words, exp)
	}
	return out, nil
}
