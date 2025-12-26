package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"library-api/internal/models"
	"library-api/internal/repository"
	"library-api/internal/service"
	"net/http"

	"github.com/gorilla/mux"
)

type BookHandler struct {
	service service.BookService
}

func NewBookHandler(service service.BookService) *BookHandler {
	return &BookHandler{service: service}
}

func(h *BookHandler) CreateBook(w http.ResponseWriter, r * http.Request) {
	var book models.Book

	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
	}

	if err := h.service.Create(book); err != nil {
		http.Error(w, "failed to save book", http.StatusInternalServerError)
	}
	w.WriteHeader(http.StatusCreated)
}

func(h *BookHandler) GetBookByISBN(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)

	isbn := vars["isbn"]
	fmt.Printf("isbn : %s\n",isbn)

	if isbn == "" {
		http.Error(w, "isbn is required",http.StatusBadRequest)
		return
	}

	book, err := h.service.GetBookByISBN(isbn)

	if err != nil {
		http.Error(w,"book not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(book)
}

func(h *BookHandler) DeleteBookByISBN(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	isbn := vars["isbn"]

	if isbn == "" {
		http.Error(w, "isbn is required",http.StatusBadRequest)
		return
	}

	err := h.service.DeleteBookByISBN(isbn)

	if err != nil {
		if errors.Is(err, repository.ErrBookNotFound) {
			http.Error(w, "book not found", http.StatusNotFound)
			return
		}

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	
}