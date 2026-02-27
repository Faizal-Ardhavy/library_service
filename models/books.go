package models

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type Book struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	ISBN      string    `json:"isbn"`
	Stock     int       `json:"stock"`
	CreatedBy int64     `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type BookModel struct {
	db *sql.DB
}

func (m *BookModel) Create(ctx context.Context, b *Book) (*Book, error) {
	res, err := m.db.ExecContext(ctx,
		`INSERT INTO books (title, author, isbn, stock, created_by) VALUES (?, ?, ?, ?, ?)`,
		b.Title, b.Author, b.ISBN, b.Stock, b.CreatedBy,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return m.GetByID(ctx, id)
}

func (m *BookModel) GetByID(ctx context.Context, id int64) (*Book, error) {
	var b Book
	err := m.db.QueryRowContext(ctx,
		`SELECT id, title, author, isbn, stock, created_by, created_at, updated_at FROM books WHERE id = ?`,
		id,
	).Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Stock, &b.CreatedBy, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &b, nil
}

func (m *BookModel) ListAll(ctx context.Context) ([]*Book, error) {
	rows, err := m.db.QueryContext(ctx,
		`SELECT id, title, author, isbn, stock, created_by, created_at, updated_at FROM books ORDER BY id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Stock, &b.CreatedBy, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

// DecrementStock decreases stock by 1 if current stock > 0.
func (m *BookModel) DecrementStock(ctx context.Context, tx *sql.Tx, bookID int64) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE books SET stock = stock - 1 WHERE id = ? AND stock > 0`,
		bookID,
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrInsufficientStock
	}
	return nil
}

func (m *BookModel) IncrementStock(ctx context.Context, tx *sql.Tx, bookID int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE books SET stock = stock + 1 WHERE id = ?`, bookID)
	return err
}
