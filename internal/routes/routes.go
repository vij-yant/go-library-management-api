package routes

import (
	"library-api/internal/handler"
	"net/http"
	"github.com/gorilla/mux"
)



func RegisterBookRoutes(r *mux.Router, h *handler.BookHandler) {
	r.HandleFunc("/api/books",h.CreateBook).Methods(http.MethodPost)
	r.HandleFunc("/api/books/{isbn}",h.GetBookByISBN).Methods(http.MethodGet)
	r.HandleFunc("/api/books/{isbn}",h.DeleteBookByISBN).Methods(http.MethodDelete)
}

func RegisterAuthorRoutes(r *mux.Router, h *handler.AuthorHandler) {
	r.HandleFunc("/api/authors",h.CreateAuthor).Methods(http.MethodPost)
	r.HandleFunc("/api/authors/{authorId}",h.GetAuthorByID).Methods(http.MethodGet)
	r.HandleFunc("/api/authors/{authorId}",h.DeleteAuthorByID).Methods(http.MethodDelete)
}

func RegisterBookAuthorRoutes(r *mux.Router, h *handler.BookAuthorHandler) {
	r.HandleFunc("/api/books/{isbn}/authors",h.AddAuthorToBook).Methods(http.MethodPost)
	r.HandleFunc("/api/books/{isbn}/authors/{authorId}",h.RemoveAuthorFromBook).Methods(http.MethodDelete)
}