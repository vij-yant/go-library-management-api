package handler

import (
	"encoding/json"
	"errors"
	"library-api/internal/dto"
	"library-api/internal/repository"
	"library-api/internal/service"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
)

type AuthorHandler struct {
	service service.AuthorService
}
func NewAuthorHandler (service service.AuthorService) *AuthorHandler{
	return &AuthorHandler{service: service}
}

func (h *AuthorHandler) CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateAuthorRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if strings.Trim(req.FullName,"") == "" {
		http.Error(w, "full_name is required", http.StatusBadRequest)
		return
	}
	
	author, err := h.service.Create(req)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(author)
}

func (h *AuthorHandler) GetAuthorByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	
	authorId := vars["authorId"]

	if authorId == "" {
		http.Error(w, "authorId is required",http.StatusBadRequest)
		return
	}
	author, err := h.service.GetAuthorByID(authorId)
	if err != nil {
		http.Error(w,"Author not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(author)
}

func (h *AuthorHandler) DeleteAuthorByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	
	authorId := vars["authorId"]

	if authorId == "" {
		http.Error(w, "authorId is required",http.StatusBadRequest)
		return
	}
	err := h.service.DeleteAuthorByID(authorId)

	if err != nil {
		if errors.Is(err, repository.ErrAuthorNotFound) {
			http.Error(w, "book not found", http.StatusNotFound)
			return
		}

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

