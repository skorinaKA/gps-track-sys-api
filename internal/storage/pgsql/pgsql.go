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

func (s *Storage) AddDevice(name string, description string, newuuid string) error {
	const funcName = "storage.pgsql.AddDevice"

	// newuuid, err := uuid.NewRandom()

	stmt, err := s.db.Exec("INSERT INTO Devices(id, name, description) VALUES ($1, $2, $3)", newuuid, name, description)
	if err != nil {
		return fmt.Errorf("%s: %w", funcName, err)
	}
	fmt.Println(stmt.LastInsertId())
	fmt.Println(stmt.RowsAffected())

	// _, err = stmt.Exec(name, description)
	// if err != nil {
	// 	return fmt.Errorf("%s: %w", funcName, err)
	// }

	return nil
}
