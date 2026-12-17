package store

import (
	"context"
	"database/sql"
	"errors"
)

func (s *Store) ListDecks(ctx context.Context) ([]Deck, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT d.id, d.name, d.created_at, COUNT(w.id)
		FROM decks d
		LEFT JOIN words w ON w.deck_id = d.id
		GROUP BY d.id
		ORDER BY d.created_at DESC, d.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	decks := make([]Deck, 0)
	for rows.Next() {
		var d Deck
		if err := rows.Scan(&d.ID, &d.Name, &d.CreatedAt, &d.WordCount); err != nil {
			return nil, err
		}
		decks = append(decks, d)
	}
	return decks, rows.Err()
}

func (s *Store) CreateDeck(ctx context.Context, name string) (Deck, error) {
	trimmed := trimText(name)
	if trimmed == "" {
		return Deck{}, BadRequest("词库名称不能为空")
	}
	key := normalizeKey(trimmed)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Deck{}, err
	}
	defer tx.Rollback()

	var one int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM decks WHERE name_key = ?`, key).Scan(&one)
	if err == nil {
		return Deck{}, Conflict("词库名称已存在")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Deck{}, err
	}

	now := nowString()
	res, err := tx.ExecContext(ctx, `INSERT INTO decks (name, name_key, created_at) VALUES (?, ?, ?)`, trimmed, key, now)
	if err != nil {
		return Deck{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Deck{}, err
	}
	if err := tx.Commit(); err != nil {
		return Deck{}, err
	}
	return Deck{ID: id, Name: trimmed, WordCount: 0, CreatedAt: now}, nil
}

func (s *Store) RenameDeck(ctx context.Context, id int64, name string) (Deck, error) {
	trimmed := trimText(name)
	if trimmed == "" {
		return Deck{}, BadRequest("词库名称不能为空")
	}
	key := normalizeKey(trimmed)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Deck{}, err
	}
	defer tx.Rollback()

	var createdAt string
	err = tx.QueryRowContext(ctx, `SELECT created_at FROM decks WHERE id = ?`, id).Scan(&createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Deck{}, NotFound("词库不存在")
	}
	if err != nil {
		return Deck{}, err
	}

	var otherID int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM decks WHERE name_key = ? AND id <> ?`, key, id).Scan(&otherID)
	if err == nil {
		return Deck{}, Conflict("词库名称已存在")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Deck{}, err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE decks SET name = ?, name_key = ? WHERE id = ?`, trimmed, key, id); err != nil {
		return Deck{}, err
	}

	var wordCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM words WHERE deck_id = ?`, id).Scan(&wordCount); err != nil {
		return Deck{}, err
	}
	if err := tx.Commit(); err != nil {
		return Deck{}, err
	}
	return Deck{ID: id, Name: trimmed, WordCount: wordCount, CreatedAt: createdAt}, nil
}

func (s *Store) DeleteDeck(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `DELETE FROM decks WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return NotFound("词库不存在")
	}
	return tx.Commit()
}
