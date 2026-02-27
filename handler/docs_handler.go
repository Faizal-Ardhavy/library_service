package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

type DocsResponse struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Version     string         `json:"version"`
	GeneratedAt time.Time      `json:"generated_at"`
	Endpoints   []DocsEndpoint `json:"endpoints"`
}

type DocsEndpoint struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Auth        string `json:"auth"`
	Description string `json:"description"`
}

func DocsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		resp := DocsResponse{
			Name:        "Ordent Library API",
			Description: "Simple library service: login, books, borrowings",
			Version:     "1.0.0",
			GeneratedAt: time.Now().UTC(),
			Endpoints: []DocsEndpoint{
				{Method: http.MethodPost, Path: "/login", Auth: "public", Description: "Login and get JWT (Bearer token)."},
				{Method: http.MethodGet, Path: "/books", Auth: "public", Description: "List all books."},
				{Method: http.MethodPost, Path: "/addBooks", Auth: "bearer", Description: "Create a book (admin only)."},
				{Method: http.MethodGet, Path: "/myBorrowings", Auth: "bearer", Description: "List my borrowings (based on JWT user)."},
				{Method: http.MethodPost, Path: "/borrowingBook", Auth: "bearer", Description: "Borrow a book (decrement stock, create borrowing)."},
				{Method: http.MethodPut, Path: "/returnBook", Auth: "bearer", Description: "Return a borrowing. Accepts id via query (?id=) or JSON body {id}."},
				{Method: http.MethodGet, Path: "/docs", Auth: "public", Description: "This documentation endpoint."},
			},
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(resp)
	}
}
