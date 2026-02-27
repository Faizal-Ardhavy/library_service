package models

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type Borrowing struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	BookID     int64      `json:"book_id"`
	BorrowedAt time.Time  `json:"borrowed_at"`
	DueDate    time.Time  `json:"due_date"`
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type BorrowingModel struct {
	db *sql.DB
}

func (m *BorrowingModel) Create(ctx context.Context, tx *sql.Tx, userID, bookID int64, dueDate time.Time) (*Borrowing, error) {
	res, err := tx.ExecContext(ctx,
		`INSERT INTO borrowings (user_id, book_id, due_date, status) VALUES (?, ?, ?, 'borrowed')`,
		userID, bookID, dueDate,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	var b Borrowing
	var returnedAt sql.NullTime
	err = tx.QueryRowContext(ctx,
		`SELECT id, user_id, book_id, borrowed_at, due_date, returned_at, status, created_at, updated_at FROM borrowings WHERE id = ?`,
		id,
	).Scan(&b.ID, &b.UserID, &b.BookID, &b.BorrowedAt, &b.DueDate, &returnedAt, &b.Status, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if returnedAt.Valid {
		t := returnedAt.Time
		b.ReturnedAt = &t
	}
	return &b, nil
}

// func (m *BorrowingModel) GetByID(ctx context.Context, id int64) (*Borrowing, error) {
// 	var b Borrowing
// 	var returnedAt sql.NullTime
// 	err := m.db.QueryRowContext(ctx,
// 		`SELECT id, user_id, book_id, borrowed_at, due_date, returned_at, status, created_at, updated_at FROM borrowings WHERE id = ?`,
// 		id,
// 	).Scan(&b.ID, &b.UserID, &b.BookID, &b.BorrowedAt, &b.DueDate, &returnedAt, &b.Status, &b.CreatedAt, &b.UpdatedAt)
// 	if err != nil {
// 		if errors.Is(err, sql.ErrNoRows) {
// 			return nil, ErrNotFound
// 		}
// 		return nil, err
// 	}
// 	if returnedAt.Valid {
// 		t := returnedAt.Time
// 		b.ReturnedAt = &t
// 	}
// 	return &b, nil
// }

func (m *BorrowingModel) ListByUser(ctx context.Context, userID int64) ([]*Borrowing, error) {
	rows, err := m.db.QueryContext(ctx,
		`SELECT id, user_id, book_id, borrowed_at, due_date, returned_at, status, created_at, updated_at
		 FROM borrowings WHERE user_id = ? ORDER BY id DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*Borrowing
	for rows.Next() {
		var b Borrowing
		var returnedAt sql.NullTime
		if err := rows.Scan(&b.ID, &b.UserID, &b.BookID, &b.BorrowedAt, &b.DueDate, &returnedAt, &b.Status, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		if returnedAt.Valid {
			t := returnedAt.Time
			b.ReturnedAt = &t
		}
		out = append(out, &b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// MarkReturned marks borrowing as returned (does not change book stock).
func (m *BorrowingModel) MarkReturned(ctx context.Context, tx *sql.Tx, borrowingID int64) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE borrowings SET status = 'returned', returned_at = NOW() WHERE id = ? AND status = 'borrowed'`,
		borrowingID,
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

// BorrowBookTx is a convenience method that (1) decrements book stock and (2) creates borrowing in a single transaction.
func (m *BorrowingModel) BorrowBookTx(ctx context.Context, bookModel *BookModel, userID, bookID int64, dueDate time.Time) (*Borrowing, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := bookModel.DecrementStock(ctx, tx, bookID); err != nil {
		return nil, err
	}

	bor, err := m.Create(ctx, tx, userID, bookID, dueDate)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return bor, nil
}

// ReturnBookTx is a convenience method that (1) marks borrowing returned and (2) increments book stock in one transaction.
func (m *BorrowingModel) ReturnBookTx(ctx context.Context, bookModel *BookModel, borrowingID int64) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Find book_id for that borrowing.
	var bookID int64
	err = tx.QueryRowContext(ctx, `SELECT book_id FROM borrowings WHERE id = ? AND status = 'borrowed'`, borrowingID).Scan(&bookID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if err := m.MarkReturned(ctx, tx, borrowingID); err != nil {
		return err
	}
	if err := bookModel.IncrementStock(ctx, tx, bookID); err != nil {
		return err
	}

	return tx.Commit()
}
