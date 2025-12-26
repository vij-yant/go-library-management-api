package db

import (
	"database/sql"
	"log"
	 _ "github.com/go-sql-driver/mysql"
)

func NewMySQL() *sql.DB{
	dsn := "root:rodwassp@tcp(localhost:3306)/librarydb"
	db, err := sql.Open("mysql",dsn)

	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	return db
}