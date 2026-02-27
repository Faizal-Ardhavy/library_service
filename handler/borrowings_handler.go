package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"ordent/middleware"
	"ordent/models"
)

func GetMyBorrowingsHandler(borrowingModel *models.BorrowingModel) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if borrowingModel == nil {
			http.Error(w, "borrowing model is nil", http.StatusInternalServerError)
			return
		}

		userID, ok := middleware.GetUserID(r.Context())
		if !ok {
			http.Error(w, "user not found in context", http.StatusUnauthorized)
			return
		}

		borrowings, err := borrowingModel.ListByUser(r.Context(), userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Message": "Borrowings Data retrieved successfully",
			"Data":    borrowings,
		})
	}
}

type BorrowBookRequest struct {
	BookID  int64  `json:"book_id"`
	DueDate string `json:"due_date,omitempty"` // RFC3339, optional
}

func AddBorrowingHandler(borrowingModel *models.BorrowingModel, bookModel *models.BookModel) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if borrowingModel == nil {
			http.Error(w, "borrowing model is nil", http.StatusInternalServerError)
			return
		}
		if bookModel == nil {
			http.Error(w, "book model is nil", http.StatusInternalServerError)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		userID, ok := middleware.GetUserID(r.Context())
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		var req BorrowBookRequest
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if req.BookID <= 0 {
			http.Error(w, "book_id is required", http.StatusBadRequest)
			return
		}

		dueDate := time.Now().Add(7 * 24 * time.Hour)
		if req.DueDate != "" {
			parsed, err := time.Parse(time.RFC3339, req.DueDate)
			if err != nil {
				http.Error(w, "invalid due_date format (use RFC3339)", http.StatusBadRequest)
				return
			}
			dueDate = parsed
		}

		borrowingRequest, err := borrowingModel.BorrowBookTx(r.Context(), bookModel, userID, req.BookID, dueDate)
		if err != nil {
			switch {
			case errors.Is(err, models.ErrNotFound):
				http.Error(w, "book not found", http.StatusNotFound)
				return
			case errors.Is(err, models.ErrInsufficientStock):
				http.Error(w, "insufficient stock", http.StatusConflict)
				return
			default:
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Message": "Book borrowed successfully",
			"Data":    borrowingRequest,
		})
	}
}

type ReturnBookRequest struct {
	ID int64 `json:"id"`
}

func ReturnBorrowingHandler(borrowingModel *models.BorrowingModel, bookModel *models.BookModel) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if borrowingModel == nil {
			http.Error(w, "borrowing model is nil", http.StatusInternalServerError)
			return
		}
		if bookModel == nil {
			http.Error(w, "book model is nil", http.StatusInternalServerError)
			return
		}
		if r.Method != http.MethodPut {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		user, ok := middleware.GetAuthClaims(r.Context())
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		// Accept borrowing id from either query param (?id=) or JSON body {"id": ...}
		var req struct {
			ID int64 `json:"id"`
		}

		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()

		if err := dec.Decode(&req); err != nil {
			if errors.Is(err, io.EOF) {
				http.Error(w, "request body is required", http.StatusBadRequest)
				return
			}
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		if req.ID <= 0 {
			http.Error(w, "id must be greater than 0", http.StatusBadRequest)
			return
		}

		borrowingID := req.ID

		if !user.IsAdmin {
			// Non-admin can only return their own borrowings.
			listBorrowings, err := borrowingModel.ListByUser(r.Context(), user.UserID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			found := false
			for _, b := range listBorrowings {
				if b.ID == borrowingID {
					found = true
					break
				}
			}
			if !found {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}

		if err := borrowingModel.ReturnBookTx(r.Context(), bookModel, borrowingID); err != nil {
			switch {
			case errors.Is(err, models.ErrNotFound):
				http.Error(w, "borrowing not found", http.StatusNotFound)
				return
			default:
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Message": "Book returned successfully",
			"Data": map[string]interface{}{
				"id": borrowingID,
			},
		})
	}
}
