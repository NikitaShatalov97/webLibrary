package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/NikitaShatalov97/wevLibrary/database"
	"github.com/NikitaShatalov97/wevLibrary/handlers"
	"github.com/NikitaShatalov97/wevLibrary/repository"
	"github.com/NikitaShatalov97/wevLibrary/service"
	"github.com/go-chi/chi/v5"
)

type application struct {
	port      int
	nameOfEnv string
	logger    *log.Logger
}

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	app := application{
		port:      8080,
		nameOfEnv: "bookLib",
		logger:    logger,
	}

	dsn := "host=localhost port=5432 user=postgres password=123 dbname=books sslmode=disable"

	db, err := database.NewConnection(dsn)

	repo := repository.NewBookRepository(db)

	serv := service.NewBookService(repo)

	handlers := handlers.NewHandler(*serv)

	if err != nil {
		fmt.Println(err)
	}

	mux := chi.NewMux()
	mux.Get("/v1/book/{id}", handlers.GetBookById)
	mux.Get("/", helloHandler)

	srv := http.Server{
		Addr:         fmt.Sprintf(":%d", app.port),
		Handler:      mux,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	logger.Printf("starting server on port %d\n", app.port)
	err = srv.ListenAndServe()
	logger.Fatal(err)
}

func helloHandler(wr http.ResponseWriter, r *http.Request) {
	wr.Header().Set("Context-Type", "application/json")

	fmt.Fprintf(wr, `message: "hello"`)
}
