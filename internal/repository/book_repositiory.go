package repository

import (
	"library-api/internal/models"
	"database/sql"
)

type BookRepository interface {
	Save(book models.Book) error
	GetBookByISBN(isbn string) (models.Book , error)
	DeleteBookByISBN(isbn string) error
}

type MySQLBookRepository struct {
	db *sql.DB
}

func NewMYSQLBookRepository(db *sql.DB) BookRepository{
	return &MySQLBookRepository{db: db}
}

func(repo * MySQLBookRepository) Save(book models.Book) error {

	query := `
		INSERT INTO book (isbn,title,price,publisher)
		VALUES (?, ?, ?, ?)
	`

	_, err := repo.db.Exec(
		query,
		book.ISBN,
		book.Title,
		book.Price,
		book.Publisher,
	)

	if err != nil {
		return err
	}
	return nil
}

func (repo * MySQLBookRepository) GetBookByISBN(isbn string) (models.Book, error) {

	query := `
		SELECT isbn, title, price, publisher FROM Book WHERE isbn = ?
	`
	var book models.Book

	

	err := repo.db.QueryRow(query,isbn).Scan(&book.ISBN,&book.Title,&book.Price,&book.Publisher)


	if err == sql.ErrNoRows {
		return models.Book{}, ErrBookNotFound
	}

	if err != nil {
		return models.Book{}, err
	}

	return book,nil
}

func (repo *MySQLBookRepository) DeleteBookByISBN(isbn string ) error {

	query := `DELETE FROM Book WHERE isbn = ?`

	result, err := repo.db.Exec(query,isbn)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected() 

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrBookNotFound
	}

	return nil
	
}