package pgsql

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
)

type Storage struct {
	db *sql.DB
}

func New(connectionStr string) (*Storage, error) {
	const funcName = "storage.pgsql.New"

	db, err := sql.Open("postgres", connectionStr)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}

	// TODO: add migrations here
	// or not...

	return &Storage{db: db}, nil
}
