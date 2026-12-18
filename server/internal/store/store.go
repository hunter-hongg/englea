package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	timeLayout         = "2006-01-02T15:04:05.000000Z"
	pageSize           = 50
	InvalidPageMessage = "页码必须大于等于 1"
)

// AppError carries an HTTP status and a user-facing Chinese message.
type AppError struct {
	Status  int
	Message string
}

func (e *AppError) Error() string { return e.Message }

func BadRequest(msg string) error { return &AppError{Status: 400, Message: msg} }
func NotFound(msg string) error   { return &AppError{Status: 404, Message: msg} }
func Conflict(msg string) error   { return &AppError{Status: 409, Message: msg} }

type Deck struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	WordCount int    `json:"wordCount"`
	CreatedAt string `json:"createdAt"`
}

type FieldOption struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

type FieldType string

const (
	FieldTypeText         FieldType = "text"
	FieldTypeTextarea     FieldType = "textarea"
	FieldTypeNumber       FieldType = "number"
	FieldTypeDate         FieldType = "date"
	FieldTypeSingleSelect FieldType = "single_select"
	FieldTypeMultiSelect  FieldType = "multi_select"
)

func (t FieldType) IsSelect() bool {
	return t == FieldTypeSingleSelect || t == FieldTypeMultiSelect
}

func (t FieldType) IsMultiSelect() bool {
	return t == FieldTypeMultiSelect
}

type Pos string

const (
	PosNoun   Pos = "n."
	PosVerb   Pos = "v."
	PosAdj    Pos = "adj."
	PosAdv    Pos = "adv."
	PosPron   Pos = "pron."
	PosPrep   Pos = "prep."
	PosConj   Pos = "conj."
	PosNum    Pos = "num."
	PosArt    Pos = "art."
	PosInterj Pos = "interj."
	PosAux    Pos = "aux."
	PosPhr    Pos = "phr."
)

type CustomField struct {
	ID       int64         `json:"id"`
	DeckID   int64         `json:"deckId"`
	Name     string        `json:"name"`
	Type     FieldType     `json:"type"`
	Required bool          `json:"required"`
	Position int           `json:"position"`
	Options  []FieldOption `json:"options"`
}

type Sense struct {
	Pos        Pos    `json:"pos"`
	Definition string `json:"definition"`
}

type FieldValue struct {
	FieldID   int64   `json:"fieldId"`
	TextValue *string `json:"textValue,omitempty"`
	OptionIDs []int64 `json:"optionIds,omitempty"`
}

type Word struct {
	ID                int64        `json:"id"`
	DeckID            int64        `json:"deckId"`
	Spelling          string       `json:"spelling"`
	Senses            []Sense      `json:"senses"`
	Notes             []string     `json:"notes"`
	CustomFieldValues []FieldValue `json:"customFieldValues"`
	CreatedAt         string       `json:"createdAt"`
	UpdatedAt         string       `json:"updatedAt"`
}

type WordPage struct {
	Items    []Word `json:"items"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

type SenseInput struct {
	Pos        string `json:"pos"`
	Definition string `json:"definition"`
}

type FieldValueInput struct {
	FieldID   int64   `json:"fieldId"`
	TextValue *string `json:"textValue"`
	OptionIDs []int64 `json:"optionIds"`
}

type WordInput struct {
	Spelling          string            `json:"spelling"`
	Senses            []SenseInput      `json:"senses"`
	Notes             []string          `json:"notes"`
	CustomFieldValues []FieldValueInput `json:"customFieldValues"`
}

type FieldOptionInput struct {
	ID    *int64 `json:"id"`
	Label string `json:"label"`
}

type CreateFieldInput struct {
	Name     string             `json:"name"`
	Type     FieldType          `json:"type"`
	Required bool               `json:"required"`
	Options  []FieldOptionInput `json:"options"`
}

type UpdateFieldInput struct {
	Name     *string             `json:"name"`
	Type     *FieldType          `json:"type"`
	Required *bool               `json:"required"`
	Options  *[]FieldOptionInput `json:"options"`
}

// PosValues is the fixed part-of-speech enum.
var PosValues = map[Pos]string{
	PosNoun:   "名词",
	PosVerb:   "动词",
	PosAdj:    "形容词",
	PosAdv:    "副词",
	PosPron:   "代词",
	PosPrep:   "介词",
	PosConj:   "连词",
	PosNum:    "数词",
	PosArt:    "冠词",
	PosInterj: "感叹词",
	PosAux:    "助动词",
	PosPhr:    "短语",
}

var validFieldTypes = map[FieldType]bool{
	FieldTypeText:         true,
	FieldTypeTextarea:     true,
	FieldTypeNumber:       true,
	FieldTypeDate:         true,
	FieldTypeSingleSelect: true,
	FieldTypeMultiSelect:  true,
}

var reservedFieldNames = map[string]bool{
	"拼写": true,
	"释义": true,
	"词性": true,
	"备注": true,
}

type dbtx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type Store struct {
	db *sql.DB
}

var migrations = []string{
	`
CREATE TABLE decks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    name_key TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL
);

CREATE TABLE words (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    deck_id INTEGER NOT NULL REFERENCES decks(id) ON DELETE CASCADE,
    spelling TEXT NOT NULL,
    spelling_key TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE(deck_id, spelling_key)
);

CREATE TABLE senses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    word_id INTEGER NOT NULL REFERENCES words(id) ON DELETE CASCADE,
    pos TEXT NOT NULL,
    definition TEXT NOT NULL,
    position INTEGER NOT NULL,
    UNIQUE(word_id, pos, definition)
);

CREATE TABLE notes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    word_id INTEGER NOT NULL REFERENCES words(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    position INTEGER NOT NULL
);

CREATE TABLE custom_fields (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    deck_id INTEGER NOT NULL REFERENCES decks(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    name_key TEXT NOT NULL,
    type TEXT NOT NULL,
    required INTEGER NOT NULL DEFAULT 0,
    position INTEGER NOT NULL,
    UNIQUE(deck_id, name_key)
);

CREATE TABLE custom_field_options (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    field_id INTEGER NOT NULL REFERENCES custom_fields(id) ON DELETE CASCADE,
    label TEXT NOT NULL,
    label_key TEXT NOT NULL,
    position INTEGER NOT NULL,
    UNIQUE(field_id, label_key)
);

CREATE TABLE word_field_values (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    word_id INTEGER NOT NULL REFERENCES words(id) ON DELETE CASCADE,
    field_id INTEGER NOT NULL REFERENCES custom_fields(id) ON DELETE CASCADE,
    text_value TEXT,
    option_id INTEGER REFERENCES custom_field_options(id) ON DELETE CASCADE
);

CREATE INDEX idx_words_deck ON words(deck_id);
CREATE INDEX idx_senses_word ON senses(word_id);
CREATE INDEX idx_notes_word ON notes(word_id);
CREATE INDEX idx_custom_fields_deck ON custom_fields(deck_id);
CREATE INDEX idx_options_field ON custom_field_options(field_id);
CREATE INDEX idx_field_values_word ON word_field_values(word_id);
CREATE INDEX idx_field_values_field ON word_field_values(field_id);
CREATE INDEX idx_field_values_option ON word_field_values(option_id);
`,
}

// Open opens (and creates if needed) the SQLite database and applies migrations.
func Open(path string) (*Store, error) {
	dsn, err := buildDSN(path)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func buildDSN(path string) (string, error) {
	pragmas := []string{"foreign_keys(1)", "busy_timeout(5000)", "journal_mode(WAL)"}
	if path == ":memory:" {
		q := url.Values{}
		for _, p := range pragmas {
			q.Add("_pragma", p)
		}
		return "file::memory:?" + q.Encode(), nil
	}
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	q := u.Query()
	for _, p := range pragmas {
		q.Add("_pragma", p)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	var version int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	for i := version; i < len(migrations); i++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func nowString() string {
	return time.Now().UTC().Format(timeLayout)
}

func normalizeKey(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func existsQuery(ctx context.Context, q dbtx, query string, args ...any) (bool, error) {
	var one int
	err := q.QueryRowContext(ctx, query, args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func deckExists(ctx context.Context, q dbtx, id int64) (bool, error) {
	return existsQuery(ctx, q, `SELECT 1 FROM decks WHERE id = ?`, id)
}

var numberPattern = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)

func validNumber(s string) bool {
	if !numberPattern.MatchString(s) {
		return false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return false
	}
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func validDate(s string) bool {
	if len(s) != 10 {
		return false
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return false
	}
	return t.Format("2006-01-02") == s
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
