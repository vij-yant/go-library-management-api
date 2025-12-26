package handler

import (
	"encoding/json"
	"errors"
	"library-api/internal/service"
	"net/http"
	"github.com/gorilla/mux"
)

type BookAuthorHandler struct {
	service service.BookAuthorService
}

func NewBookAuthorHandler(service service.BookAuthorService) *BookAuthorHandler {
	return &BookAuthorHandler{service: service}
}

func (h *BookAuthorHandler) AddAuthorToBook(w http.ResponseWriter, r *http.Request) {
	isbn := mux.Vars(r)["isbn"]

	var req struct {
		AuthorID string `json:"author_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if isbn == "" || req.AuthorID == "" {
		http.Error(w, "isbn and author_id are required", http.StatusBadRequest)
		return
	}

	if err := h.service.AddAuthorToBook(isbn, req.AuthorID); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *BookAuthorHandler) RemoveAuthorFromBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	isbn := vars["isbn"]
	authorID := vars["authorId"]

	var ErrMappingNotFound = errors.New("Mapping not found")

	err := h.service.RemoveAuthor(isbn, authorID)
	if err != nil {
		if err == ErrMappingNotFound {
			http.Error(w, "author not linked to book", http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
