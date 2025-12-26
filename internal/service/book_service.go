package service

import (
	"library-api/internal/models"
	"library-api/internal/repository"
)

type BookService interface {
	Create(book models.Book) error
	GetBookByISBN(isbn string) (models.Book , error)
	DeleteBookByISBN(isbn string) error
}

type bookService struct {
	repo repository.BookRepository
}

func NewBookService( repo repository.BookRepository) BookService {
	return &bookService{repo: repo}
}

func (srv *bookService) Create(book models.Book) error {
	return srv.repo.Save(book)
}

func (srv *bookService) GetBookByISBN(isbn string) (models.Book , error) {
	return srv.repo.GetBookByISBN(isbn)
}

func (srv * bookService) DeleteBookByISBN(isbn string) error {
	return srv.repo.DeleteBookByISBN(isbn)
}