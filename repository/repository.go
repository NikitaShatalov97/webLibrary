package repository

import (
	"fmt"

	"github.com/NikitaShatalov97/wevLibrary/models"
	"github.com/jmoiron/sqlx"
)

type BookRepo struct {
	DB *sqlx.DB
}

func NewBookRepository(db *sqlx.DB) *BookRepo {
	return &BookRepo{
		DB: db,
	}
}

func (repo *BookRepo) GetBookById(id int64) (*models.Book, error) {
	var bookResponse models.BookResponse
	query := `SELECT title, pages, year, books.author_id, name 
	FROM books INNER JOIN author ON books.author_id = author.author_id
	WHERE books_id =$1`

	err := repo.DB.Get(&bookResponse, query, id)

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(bookResponse.AuthorName)
	return &models.Book{
		BookId: id,
		Title:  bookResponse.Title,
		Pages:  bookResponse.Pages,
		Year:   bookResponse.Year,
		Author: models.Author{
			AuthorId: bookResponse.AuthorId,
			Name:     bookResponse.AuthorName,
		},
	}, nil
}
