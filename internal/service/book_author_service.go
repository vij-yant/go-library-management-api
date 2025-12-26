package service

import "library-api/internal/repository"

type BookAuthorService interface {
	AddAuthorToBook(isbn string, authorID string) error
	RemoveAuthor(isbn, authorID string) error
}

type bookAuthorService struct {
	repo repository.BookAuthorRepository
}

func NewBookAuthorService(repo repository.BookAuthorRepository) BookAuthorService {
	return &bookAuthorService{repo: repo}
}

func (s *bookAuthorService) AddAuthorToBook(isbn string, authorID string) error {
	return s.repo.CreateRelation(isbn, authorID)
}
func (s *bookAuthorService) RemoveAuthor(isbn, authorID string) error {
	return s.repo.RemoveAuthorFromBook(isbn, authorID)
}