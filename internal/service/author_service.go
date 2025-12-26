package service

import (
	"library-api/internal/dto"
	"library-api/internal/models"
	"library-api/internal/repository"

	"github.com/google/uuid"
)

type AuthorService interface {
	Create(req dto.CreateAuthorRequest) (models.Author, error)
	GetAuthorByID(authorId string) (models.Author, error)
	DeleteAuthorByID(authorId string ) error
}

type authorService struct {
	repo repository.AuthorRepository
}

func NewAuthorService(repo repository.AuthorRepository) AuthorService {
	return &authorService{repo: repo}
}

func (srv * authorService) Create(req dto.CreateAuthorRequest) (models.Author, error) {
	author := models.Author {
		ID : uuid.NewString(),
		Fullname: req.FullName,
		Country: req.Country,
	}
	if err := srv.repo.Save(author); err != nil {
		return models.Author{}, err
	}

	return author, nil
}

func (srv *authorService) GetAuthorByID(authorId string) (models.Author, error) {
	return srv.repo.GetAuthorByID(authorId)
}

func(srv *authorService) DeleteAuthorByID(authorId string) error {
	return srv.repo.DeleteAuthorByID(authorId)
}