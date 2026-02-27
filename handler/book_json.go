package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"ordent/models"
)

var (
	ErrInvalidJSON  = errors.New("invalid json")
	ErrInvalidInput = errors.New("invalid input")
)

type CreateBookRequest struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	ISBN   string `json:"isbn"`
	Stock  int    `json:"stock"`
}

func (r *CreateBookRequest) Validate() error {
	r.Title = strings.TrimSpace(r.Title)
	r.Author = strings.TrimSpace(r.Author)
	r.ISBN = strings.TrimSpace(r.ISBN)
	if r.Title == "" || r.Author == "" || r.ISBN == "" {
		return ErrInvalidInput
	}
	if r.Stock < 0 {
		return ErrInvalidInput
	}
	return nil
}

func (r *CreateBookRequest) ToBook(createdBy int64) *models.Book {
	return &models.Book{
		Title:     r.Title,
		Author:    r.Author,
		ISBN:      r.ISBN,
		Stock:     r.Stock,
		CreatedBy: createdBy,
	}
}

func DecodeCreateBookRequest(req *http.Request) (*CreateBookRequest, error) {
	dec := json.NewDecoder(req.Body)
	dec.DisallowUnknownFields()

	var payload CreateBookRequest
	if err := dec.Decode(&payload); err != nil {
		return nil, ErrInvalidJSON
	}
	if dec.More() {
		return nil, ErrInvalidJSON
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	return &payload, nil
}
