package service

import (
	"github.com/NikitaShatalov97/wevLibrary/models"
	"github.com/NikitaShatalov97/wevLibrary/repository"
)

type BookService struct {
	bookRepo repository.BookRepository
}

func NewBookService(repo repository.BookRepository) *BookService {
	return &BookService{
		bookRepo: repo,
	}
}

func (serv *BookService) GetBookById(id int64) (*models.Book, error) {
	book, err := serv.bookRepo.GetBookById(id)

	if err != nil {
		return nil, err
	}

	return book, nil
}
