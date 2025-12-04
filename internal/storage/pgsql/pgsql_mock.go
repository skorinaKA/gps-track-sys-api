package pgsql

import (
	"database/sql"
	"fmt"
	"gps-track-sys-api/internal/config"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

var (
	db          *sql.DB
	isConnected bool = true
	device      Device
	us          User
)

var stMock *Storage

func OpenMock(driverName, dataSourceName string) (*sql.DB, error) {

	_ = driverName
	_ = dataSourceName

	var dB *sql.DB

	return dB, nil
}

func NewMock(connectionStr string) (*Storage, error) {
	const funcName = "storage.pgsql.New"

	fmt.Println(connectionStr)

	db, err := OpenMock("postgres", connectionStr)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", funcName, err)
	}

	fmt.Println("ALL OK")

	isConnected = true

	return &Storage{db: db}, nil
}

func (s *Storage) AddDeviceMock(name string, description string, newuuid string) error {
	const funcName = "storage.pgsql.AddDeviceMock"
	fmt.Println(funcName)

	if device.Id == newuuid {
		return fmt.Errorf("%s", funcName)
	}

	device.Id = newuuid

	if isConnected != true {
		return fmt.Errorf("%s", funcName)
	}

	return nil
}

func (s *Storage) GetDeviceMock(name *[]Device) error {
	const funcName = "storage.pgsql.GetDeviceMock"
	fmt.Println(funcName)

	if isConnected != true {
		return fmt.Errorf("%s", funcName)
	}

	return nil
}

func (s *Storage) GetUsersMock(name *[]User) error {
	const funcName = "storage.pgsql.GetUsersMock"

	if isConnected == true {
		return nil
	} else {
		return fmt.Errorf("%s", funcName)
	}
}

func (s *Storage) AddCoordinateMock(reqcoord RequestCoordinates, timestamp string) error {
	const funcName = "storage.pgsql.AddCoordinateMock"
	fmt.Println(funcName)

	if isConnected == true {
		return nil
	} else {
		return fmt.Errorf("%s", funcName)
	}
}

func (s *Storage) DeleteUserMock(id int) error {
	const funcName = "storage.pgsql.DeleteUserMock"
	fmt.Println(funcName)

	if isConnected == true {
		return nil
	} else {
		return fmt.Errorf("%s", funcName)
	}
}

func (s *Storage) DeleteDeviceMock(id string) error {
	const funcName = "storage.pgsql.DeleteDeviceMock"
	fmt.Println(funcName)

	if isConnected == true {
		return nil
	} else {
		return fmt.Errorf("%s", funcName)
	}
}

func (s *Storage) AddUserMock(user User) error {
	const funcName = "storage.pgsql.AddUserMock"
	fmt.Println(funcName)

	if us.Login == user.Login || user.Login == "" {
		return fmt.Errorf("%s", funcName)
	}
	us.Login = user.Login

	if isConnected != true {
		return fmt.Errorf("%s", funcName)
	}

	return nil
}

func (s *Storage) CloseMock() error {
	const funcName = "storage.pgsql.CloseMock"
	fmt.Println(funcName)

	isConnected = false

	return nil
}

func testNew(t *testing.T) {
	// Arrange
	// t.Parallel()

	err := os.Setenv("CONFIG_PATH", "../../../config/local.yaml")
	if err != nil {
		t.Errorf("Can't set CONFIG_PATH")
	}

	cfg := config.MustLoad()
	t.Logf("config.MustLoad completed \n")
	t.Logf("%s\n", cfg)

	// Act
	stMock, err = NewMock(cfg.PgSqlParams.FormatDSN())
	_ = stMock

	// Assert
	if err != nil {
		t.Logf("Failed to init storage")
		require.NotEqual(t, nil, err.Error())
		return
		// require.False(t, err != nil)
	}
	t.Logf("init storage completed \n")
	require.Equal(t, nil, err)
	// require.True(t, err != nil)
}

func testAddDevice(t *testing.T) {

	// t.Parallel()
	err1 := stMock.AddDeviceMock("Device1", "Test", "adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("AddDeviceMock completed \n")

	// Assert
	require.Equal(t, nil, err1)

}

func testAddDeviceAgain(t *testing.T) {

	// t.Parallel()
	err1 := stMock.AddDeviceMock("Device1", "Test", "adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("AddDeviceMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)

}

func testGetDevice(t *testing.T) {

	// t.Parallel()
	var d []Device

	err1 := stMock.GetDeviceMock(&d)
	t.Logf("GetDeviceMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func testAddCoordinate(t *testing.T) {

	var r RequestCoordinates
	r.DeviceID = "841490a8-c508-4cf9-a1dd-1af55f853ef0"
	r.Coordinates.Latitude = 59.714667
	r.Coordinates.Longitude = 30.212039
	// Act
	Get := time.Now().String()
	err1 := stMock.AddCoordinateMock(r, Get)
	t.Logf("AddCoordinateMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func testAddUserFail(t *testing.T) {

	var r User
	r.Id = 8
	r.Name = `Kirill`
	r.Role = 1
	// Act
	err1 := stMock.AddUserMock(r)
	t.Logf("AddUserMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}

func testAddUser(t *testing.T) {

	var r User
	r.Id = 8
	r.Login = "Kirill"
	r.Password = "12345678"
	r.Email = "kirilskorina@gmail.com"
	r.Name = "Kirill"
	// r.Phone = "123456789"
	r.Role = 1

	// Act
	err1 := stMock.AddUserMock(r)
	t.Logf("AddUserMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func testAddUserAgain(t *testing.T) {

	var r User
	r.Id = 8
	r.Login = "Kirill"
	r.Password = "12345678"
	r.Email = "kirilskorina@gmail.com"
	r.Name = "Kirill"
	// r.Phone = "123456789"
	r.Role = 1

	// Act
	err1 := stMock.AddUserMock(r)
	t.Logf("AddUserMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}

func testGetUsers(t *testing.T) {
	var d []User

	err1 := stMock.GetUsersMock(&d)
	t.Logf("GetUsersMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
	// require.Equal(t, d[0].Login, "admin")
	// require.Equal(t, d[1].Login, "user")
	// require.Equal(t, d[2].Login, "Kirill")

}

func testDeleteUser(t *testing.T) {

	// Act
	err1 := stMock.DeleteUserMock(8)
	t.Logf("DeleteUserMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func testDeleteUserAgain(t *testing.T) {

	// Act
	err1 := stMock.DeleteUserMock(8)
	t.Logf("DeleteUserMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func testDeleteDevice(t *testing.T) {

	// Act
	err1 := stMock.DeleteDeviceMock("adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("DeleteDeviceMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func testDeleteDeviceAgain(t *testing.T) {

	// Act
	err1 := stMock.DeleteDeviceMock("adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("DeleteDeviceMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func testClose(t *testing.T) {

	err1 := stMock.CloseMock()
	t.Logf("CloseMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func testAddDevice2(t *testing.T) {

	// t.Parallel()
	err1 := stMock.AddDeviceMock("Device1", "Test", "adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("AddDeviceMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)

}

func testGetDevice2(t *testing.T) {

	// t.Parallel()
	var d []Device

	err1 := stMock.GetDeviceMock(&d)
	t.Logf("GetDeviceMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)

}

func testGetUsers2(t *testing.T) {
	var d []User

	err1 := stMock.GetUsersMock(&d)
	t.Logf("GetUsersMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)

}

func testAddCoordinate2(t *testing.T) {

	var r RequestCoordinates
	r.DeviceID = "841490a8-c508-4cf9-a1dd-1af55f853ef0"
	r.Coordinates.Latitude = 59.714667
	r.Coordinates.Longitude = 30.212039
	// Act
	Get := time.Now().String()
	err1 := stMock.AddCoordinateMock(r, Get)
	t.Logf("AddCoordinateMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}

func testAddUser2(t *testing.T) {

	var r User
	r.Id = 8
	r.Login = "Kirill"
	r.Password = "12345678"
	r.Email = "kirilskorina@gmail.com"
	r.Name = "Kirill"
	// r.Phone = "123456789"
	r.Role = 1

	// Act
	err1 := stMock.AddUserMock(r)
	t.Logf("AddUserMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}

func testDeleteUser2(t *testing.T) {

	// Act
	err1 := stMock.DeleteUserMock(8)
	t.Logf("DeleteUserMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}
func testDeleteDevice2(t *testing.T) {

	// Act
	err1 := stMock.DeleteDeviceMock("adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("DeleteDeviceMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}
func testCloseAgain(t *testing.T) {

	err1 := stMock.CloseMock()
	t.Logf("CloseMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}
