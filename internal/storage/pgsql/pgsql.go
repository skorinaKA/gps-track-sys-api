package pgsql

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type Storage struct {
	db *sql.DB
}

type RequestCoordinates struct {
	Id          int    `json:"id"`
	DeviceID    string `json:"device_id"`
	Coordinates struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"coordinates"`
	Timestamp string `json:"timestamp"`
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

func (s *Storage) AddCoordinate(reqcoord RequestCoordinates, timestamp string) error {
	const funcName = "storage.pgsql.AddCoordinate"

	fmt.Println(funcName)
	rows, err := s.db.Query("select exists (select true from Devices where id=$1)", reqcoord.DeviceID)
	if err != nil {
		fmt.Println("ERROR1:")
		return fmt.Errorf("%s: %w", funcName, err)
	}
	defer rows.Close()

	var exist bool
	fmt.Println("EXIST1:")

	for rows.Next() {
		err := rows.Scan(&exist)
		if err != nil {
			fmt.Println(err)
		}
	}
	fmt.Println("EXIST2:")

	if exist {
		fmt.Println("Device is exist")
		reqcoord.Timestamp = timestamp
		stmt, err := s.db.Exec("INSERT INTO Positiondata(latitude, longitude, timestamp, device_id) VALUES ($1, $2, $3, $4)", reqcoord.Coordinates.Latitude, reqcoord.Coordinates.Longitude, reqcoord.Timestamp, reqcoord.DeviceID)
		if err != nil {
			return fmt.Errorf("%s: %w", funcName, err)
		}
		fmt.Println(stmt.LastInsertId())
		fmt.Println(stmt.RowsAffected())
	} else {
		fmt.Println("OOOOPS ADDING NEW DEVICE")
		s.AddDevice("name", "description", reqcoord.DeviceID)
	}

	return nil
}
