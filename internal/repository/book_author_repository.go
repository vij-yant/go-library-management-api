package repository

import "database/sql"

type BookAuthorRepository interface {
	CreateRelation(bookISBN string, authorID string) error
	RemoveAuthorFromBook(isbn, authorID string) error
}

type MySQLBookAuthorRepository struct {
	db *sql.DB
}

func NewMySQLBookAuthorRepository(db *sql.DB) *MySQLBookAuthorRepository {
	return &MySQLBookAuthorRepository{db: db}
}

func (repo *MySQLBookAuthorRepository) CreateRelation(isbn, authorID string) error {
	query := `
		INSERT INTO BookAuthor (isbn, author_id)
		VALUES (?, ?)
	`

	_, err := repo.db.Exec(query, isbn, authorID)
	return err
}

func (r *MySQLBookAuthorRepository) RemoveAuthorFromBook(isbn, authorID string) error {
	query := `
		DELETE FROM book_author
		WHERE book_isbn = ? AND author_id = ?
	`
	res, err := r.db.Exec(query, isbn, authorID)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrMappingNotFound
	}

	return nil
}