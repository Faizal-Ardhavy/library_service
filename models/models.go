package models

import "database/sql"

// Models groups all table-access helpers so handlers can depend on a single object.
type Models struct {
	Users      *UserModel
	Books      *BookModel
	Borrowings *BorrowingModel
}

func New(db *sql.DB) *Models {
	return &Models{
		Users:      &UserModel{db: db},
		Books:      &BookModel{db: db},
		Borrowings: &BorrowingModel{db: db},
	}
}
