package pgsql

import (
	"database/sql"
	"encoding/json"
	"fmt"

	// "path"

	_ "github.com/lib/pq"
)

type Storage struct {
	db *sql.DB
}

type Device struct {
	Id          string
	Name        string
	Description string
	Coordinate  []RequestCoordinates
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

type Coordinates struct {
	DeviceID    string `json:"device_id"`
	Coordinates struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"coordinates"`
}

type User struct {
	Id       int
	Login    string
	Password string
	Role     int
	// Phone    string
	Email string
	Name  string
}

// type DeleteUserRequest struct {
// 	Login string
// }

type DeleteDeviceRequest struct {
	Id string
}

func (p *RequestCoordinates) UnmarshalJSON(data []byte) error {
	var m map[string]interface{}
	err := json.Unmarshal(data, &m)
	if err != nil {
		return err
	}
	return nil
}

func New(connectionStr string) (*Storage, error) {
	const funcName = "storage.pgsql.New"

	// psqlconn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", "localhost", 5433, "postgres", "postgres", "mydb")
	// _ = psqlconn

	fmt.Println(connectionStr)

	db, err := sql.Open("postgres", connectionStr)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}

	// fmt.Println("ALL OK")

	// TODO: add migrations here
	// or not...

	stmt, err := db.Prepare(`
	CREATE TABLE IF NOT EXISTS Roles (
		id SERIAL PRIMARY KEY,
		role TEXT NOT NULL
	);
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}
	_, err = stmt.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}

	stmt1, err := db.Prepare(`
	CREATE TABLE IF NOT EXISTS Users (
		id SERIAL PRIMARY KEY,
		login TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		role_id INTEGER,
		FOREIGN KEY (role_id) REFERENCES Roles(id),
		email TEXT,
		name TEXT
	);
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}
	_, err = stmt1.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}

	// stmt11, err := db.Prepare(`
	// ALTER TABLE IF EXISTS Users
	// 	ADD CONSTRAINT unique_login UNIQUE (login);
	// `)

	// if err != nil {
	// 	return nil, fmt.Errorf("%s: %w", funcName, err)
	// }
	// _, err = stmt11.Exec()
	// if err != nil {
	// 	return nil, fmt.Errorf("%s: %w", funcName, err)
	// }

	stmt2, err := db.Prepare(`
	CREATE TABLE IF NOT EXISTS Devices (
		id uuid PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT NOT NULL
	);
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}
	_, err = stmt2.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}

	stmt3, err := db.Prepare(`
	CREATE TABLE IF NOT EXISTS PositionData (
		id SERIAL PRIMARY KEY,
		latitude DOUBLE PRECISION NOT NULL,
		longitude DOUBLE PRECISION NOT NULL,
		timestamp TEXT NOT NULL,
		device_id uuid,
		FOREIGN KEY (device_id) REFERENCES Devices(id) ON DELETE CASCADE
	);
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}
	_, err = stmt3.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}

	stmt4, err := db.Prepare(`
	INSERT INTO roles(
	id, role)
	VALUES (1, 'admin') ON CONFLICT DO NOTHING;`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}
	_, err = stmt4.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}

	stmt5, err := db.Prepare(`
	INSERT INTO roles(
	id, role)
	VALUES (2, 'user') ON CONFLICT DO NOTHING;`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}
	_, err = stmt5.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}

	stmt6, err := db.Prepare(`
	INSERT INTO public.users(id, login, password, role_id, email, name)
	VALUES (1, 'admin', 'admin', 1, 'admin@admin.admin', 'Начальник') ON CONFLICT DO NOTHING;`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}
	_, err = stmt6.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}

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

func (s *Storage) GetDevice(name *[]Device) error {
	const funcName = "storage.pgsql.GetDevice"

	rows, err := s.db.Query("Select * from Devices")
	if err != nil {
		return fmt.Errorf("%s: %w", funcName, err)
	}
	defer rows.Close()

	devices := []Device{}

	d := Device{}

	for rows.Next() {
		err := rows.Scan(&d.Id, &d.Name, &d.Description)
		if err != nil {
			fmt.Println(err)
		}
		// fmt.Println(d.Id, d.Name, d.Description)

		rows, err := s.db.Query("SELECT * FROM positiondata WHERE device_id=$1 ORDER BY id DESC LIMIT 50", d.Id)
		if err != nil {
			return fmt.Errorf("%s: %w", funcName, err)
		}
		defer rows.Close()
		coordinates := []RequestCoordinates{}
		coordinate := RequestCoordinates{}
		for rows.Next() {
			err := rows.Scan(&coordinate.Id, &coordinate.Coordinates.Latitude, &coordinate.Coordinates.Longitude, &coordinate.Timestamp, &coordinate.DeviceID)
			if err != nil {
				fmt.Println("YES COORDINATES")
				fmt.Println(err)
			}
			coordinates = append(coordinates, coordinate)
			// fmt.Println(coordinate.DeviceID, coordinate.Coordinates.Latitude, )
		}
		d.Coordinate = coordinates

		devices = append(devices, d)
	}
	*name = devices

	// for _, p := range rows{
	//     fmt.Println(d.id, d.name, d.description)
	// }

	// _, err = stmt.Exec(name, description)
	// if err != nil {
	// 	return fmt.Errorf("%s: %w", funcName, err)
	// }

	return nil
}

func (s *Storage) GetUsers(name *[]User) error {
	const funcName = "storage.pgsql.GetUsers"

	rows, err := s.db.Query("Select * from Users")
	if err != nil {
		return fmt.Errorf("%s: %w", funcName, err)
	}
	defer rows.Close()

	users := []User{}
	user := User{}

	for rows.Next() {
		err := rows.Scan(&user.Id, &user.Login, &user.Password, &user.Role, &user.Email, &user.Name)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(user.Id, user.Login, user.Password, user.Role, user.Email, user.Name)
		users = append(users, user)
	}
	*name = users

	return nil
}

func (s *Storage) AddCoordinate(reqcoord RequestCoordinates, timestamp string) error {
	const funcName = "storage.pgsql.AddCoordinate"

	// fmt.Println(funcName)
	// fmt.Println(reqcoord.DeviceID)
	// u, _ := uuid.FromString(reqcoord.DeviceID)
	rows, err := s.db.Query("select exists (select true from Devices where id=$1)", reqcoord.DeviceID)
	if err != nil {
		fmt.Println("ERROR1:")
		return fmt.Errorf("%s: %w", funcName, err)
	}
	defer rows.Close()

	var exist bool
	// fmt.Println("EXIST1:")

	for rows.Next() {
		err := rows.Scan(&exist)
		if err != nil {
			fmt.Println(err)
		}
	}
	// fmt.Println("EXIST2:")

	if exist {
		// fmt.Println("Device is exist")
		reqcoord.Timestamp = timestamp
		stmt, err := s.db.Exec("INSERT INTO Positiondata(latitude, longitude, timestamp, device_id) VALUES ($1, $2, $3, $4)", reqcoord.Coordinates.Latitude, reqcoord.Coordinates.Longitude, reqcoord.Timestamp, reqcoord.DeviceID)
		if err != nil {
			return fmt.Errorf("%s: %w", funcName, err)
		}
		fmt.Println(stmt.LastInsertId())
		fmt.Println(stmt.RowsAffected())
	} else {
		fmt.Println("OOOOPS ADDING NEW DEVICE")
		s.AddDevice("NEW", "DEVICE", reqcoord.DeviceID)
	}

	return nil
}

func (s *Storage) DeleteUser(login string) error {
	const funcName = "storage.pgsql.DeleteUser"
	fmt.Println(funcName)

	stmt, err := s.db.Exec("DELETE FROM Users WHERE login=$1", login)
	if err != nil {
		return fmt.Errorf("%s: %w", funcName, err)
	}

	fmt.Println(stmt.LastInsertId())
	fmt.Println(stmt.RowsAffected())

	return nil
}

func (s *Storage) DeleteDevice(id string) error {
	const funcName = "storage.pgsql.DeleteDevice"
	fmt.Println(funcName)
	fmt.Println(id)

	stmt, err := s.db.Exec("DELETE FROM Devices WHERE id=$1", id)
	if err != nil {
		return fmt.Errorf("%s: %w", funcName, err)
	}

	fmt.Println(stmt.LastInsertId())
	fmt.Println(stmt.RowsAffected())

	return nil
}

func (s *Storage) AddUser(user User) error {
	const funcName = "storage.pgsql.AddUser"
	fmt.Println(funcName)

	stmt, err := s.db.Exec("INSERT INTO Users(login, password, role_id, email, name) VALUES ($1, $2, $3, $4, $5)", user.Login, user.Password, user.Role, user.Email, user.Name)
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

func (s *Storage) Close() error {
	const funcName = "storage.pgsql.Close"

	err := s.db.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", funcName, err)
	}

	return nil
}
