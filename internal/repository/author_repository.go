package repository

import (
	"database/sql"
	"library-api/internal/models"
)

type AuthorRepository interface {
	Save(author models.Author) error
	GetAuthorByID(id string) (models.Author, error)
	DeleteAuthorByID(id string) error
}

type MySQLAuthorRepository struct {
	db *sql.DB
}

func NewMySQLAuthorRepository(db *sql.DB) *MySQLAuthorRepository {
	return &MySQLAuthorRepository{db : db}
}

func (repo *MySQLAuthorRepository) Save(author models.Author) error {

	query := `INSERT INTO Author 
	VALUES (? , ? , ?)`

	_,err := repo.db.Exec(
		query,
		author.ID,
		author.Fullname,
		author.Country,
	)

	if err != nil {
		return err
	}
	return nil
}

func (repo *MySQLAuthorRepository) GetAuthorByID(id string ) (models.Author, error) {
	var author models.Author

	query := `SELECT id,full_name,country from Author Where id = ?`
	err := repo.db.QueryRow(query,id).Scan(&author.ID,&author.Fullname,&author.Country)

	if err == sql.ErrNoRows {
		return models.Author{}, ErrAuthorNotFound
	}

	if err != nil {
		return models.Author{}, err
	}

	return author,nil
}

func (repo *MySQLAuthorRepository) DeleteAuthorByID(id string) error {
	query := `DELETE FROM Author WHERE id = ?`

	result, err := repo.db.Exec(query,id)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected() 

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrAuthorNotFound
	}

	return nil
}