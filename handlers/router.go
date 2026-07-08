package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/NikitaShatalov97/wevLibrary/service"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service service.BookService
}

func NewHandler(serv service.BookService) *Handler {
	return &Handler{
		service: serv,
	}
}

var logger = log.New(os.Stdout, "", log.Ldate|log.Ltime)

func (hand *Handler) GetBookById(wr http.ResponseWriter, r *http.Request) {
	wr.Header().Set("Context-Type", "application/json")
	param := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(param, 10, 64)

	if err != nil {
		logger.Println(err)
	}

	if v, err := hand.service.GetBookById(id); err != nil {
		http.Error(wr, "Not found book", http.StatusNotFound)
		return
	} else {
		wr.WriteHeader(http.StatusOK)
		json.NewEncoder(wr).Encode(v)
	}

}
