package repository

import "github.com/NikitaShatalov97/wevLibrary/models"

type BookRepository interface {
	GetBookById(id int64) (*models.Book, error)
}
