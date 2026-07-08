package database

import (
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewConnection(dsn string) (*sqlx.DB, error) {
	db, err := sqlx.Connect("pgx", dsn)

	if err != nil {
		return nil, fmt.Errorf("Connection error")
	}

	log.Println("succesfull connection")

	return db, nil

}
