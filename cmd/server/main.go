package main

import (
	"library-api/internal/db"
	"library-api/internal/handler"
	"library-api/internal/repository"
	"library-api/internal/routes"
	"library-api/internal/service"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)




func main() {

	db := db.NewMySQL()
	defer db.Close()

	bookRepository := repository.NewMYSQLBookRepository(db)
	authorRepository := repository.NewMySQLAuthorRepository(db)
	bookAuthorRepository := repository.NewMySQLBookAuthorRepository(db)

	bookService := service.NewBookService(bookRepository)
	authorService := service.NewAuthorService(authorRepository)
	bookAuthorService := service.NewBookAuthorService(bookAuthorRepository)

	bookHandler := handler.NewBookHandler(bookService)
	authorHandler := handler.NewAuthorHandler(authorService)
	bookAuthorHandler := handler.NewBookAuthorHandler(bookAuthorService)

	r := mux.NewRouter()

	routes.RegisterBookRoutes(r,bookHandler)
	routes.RegisterAuthorRoutes(r,authorHandler)
	routes.RegisterBookAuthorRoutes(r,bookAuthorHandler)

	log.Println("server started on port : 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}