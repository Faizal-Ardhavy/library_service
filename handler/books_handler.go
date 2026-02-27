package handler

import (
	"encoding/json"
	"net/http"

	"ordent/middleware"
	"ordent/models"
)

func GetBooksHandler(bookModel *models.BookModel) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if bookModel == nil {
			http.Error(w, "book model is nil", http.StatusInternalServerError)
			return
		}

		books, err := bookModel.ListAll(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(books)
	}
}

func CreateBooksHandler(bookModel *models.BookModel) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if bookModel == nil {
			http.Error(w, "book model is nil", http.StatusInternalServerError)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		payload, err := DecodeCreateBookRequest(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if !middleware.IsAdmin(r.Context()) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		createdBy, ok := middleware.GetUserID(r.Context())
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		book := payload.ToBook(createdBy)

		createdBook, err := bookModel.Create(r.Context(), book)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Message": "Book created successfully",
			"book":    createdBook,
		})
	}
}
