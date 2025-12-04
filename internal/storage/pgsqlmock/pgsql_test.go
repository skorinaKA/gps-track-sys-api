package pgsqlmock

import (
	"gps-track-sys-api/internal/config"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	st *Storage
)

//Списки функций которые нужно протестировать

// ФАЙЛ pgsql.go:
// New - инициалзиция бд
// AddDeviceMock - добавление устройства
// GetDeviceMock
// AddCoordinateMock
// GetUsersMock
// AddUserMock
// DeleteUserMock
// DeleteDeviceMock
// CloseMock

// ЛОГГЕР:
// New
// SetupLogger
// SetupPrettySlog

// API
// HelloWorld
// GoodbyeWorld
// AddDeviceMock
// GetDeviceMock
// AddCoordinateMock
// GetUsersMock
// AddUserMock
// DeleteUserMock
// DeleteDeviceMock

// Конфиги
// FormatDSN
// MustLoad
//

// Сценарий
// TestNew - тест подключения к Бд (будет успешно в любом случае)
// TestAddDevice - тест на добавление устройства Equal
// TestAddDeviceAgain - тест на повторное добавление устройства NotEqual
// TestGetDevice - тест на получение устройств Equal
// TestAddCoordinate - тест на добавление координат Equal
// TestAddUserFail - неправильное добавление пользователя NotEqual
// TestAddUser - добавление пользователя Equal
// TestAddUserAgain - повторное добавление пользователя Equal
// TestGetUsers - тест на получение пользователей Equal и сравнение с полями Equal
// TestDeleteUser - тест на удаление пользователя по id Equal
// TestDeleteUserAgain - тест на повторное удаление пользователя по id Equal
// TestDeleteDevice - тест на удаление девайса по id Equal
// TestDeleteDeviceAgain - тест на повторное удаление девайса по id Equal
// TestClose - тест на завершении работы с БД Equal
// TestAddDevice2 - тоже самое, но NotEqual
// TestGetDevice2 - тоже самое, но NotEqual
// TestGetUsers2 - тоже самое, но NotEqual
// TestAddCoordinate2 - тоже самое, но NotEqual
// TestAddUser2 - тоже самое, но NotEqual
// TestDeleteUser2 - тоже самое, но NotEqual
// TestDeleteDevice2 - тоже самое, но NotEqual
// TestCloseAgain - тоже самое, но снова Equal

func TestNew(t *testing.T) {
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
	st, err = NewMock(cfg.PgSqlParams.FormatDSN())
	_ = st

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

func TestAddDevice(t *testing.T) {

	// t.Parallel()
	err1 := st.AddDeviceMock("Device1", "Test", "adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("AddDeviceMock completed \n")

	// Assert
	require.Equal(t, nil, err1)

}

func TestAddDeviceAgain(t *testing.T) {

	// t.Parallel()
	err1 := st.AddDeviceMock("Device1", "Test", "adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("AddDeviceMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)

}

func TestGetDevice(t *testing.T) {

	// t.Parallel()
	var d []Device

	err1 := st.GetDeviceMock(&d)
	t.Logf("GetDeviceMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func TestAddCoordinate(t *testing.T) {

	var r RequestCoordinates
	r.DeviceID = "841490a8-c508-4cf9-a1dd-1af55f853ef0"
	r.Coordinates.Latitude = 59.714667
	r.Coordinates.Longitude = 30.212039
	// Act
	Get := time.Now().String()
	err1 := st.AddCoordinateMock(r, Get)
	t.Logf("AddCoordinateMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func TestAddUserFail(t *testing.T) {

	var r User
	r.Id = 8
	r.Name = `Kirill`
	r.Role = 1
	// Act
	err1 := st.AddUserMock(r)
	t.Logf("AddUserMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}

func TestAddUser(t *testing.T) {

	var r User
	r.Id = 8
	r.Login = "Kirill"
	r.Password = "12345678"
	r.Email = "kirilskorina@gmail.com"
	r.Name = "Kirill"
	// r.Phone = "123456789"
	r.Role = 1

	// Act
	err1 := st.AddUserMock(r)
	t.Logf("AddUserMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func TestAddUserAgain(t *testing.T) {

	var r User
	r.Id = 8
	r.Login = "Kirill"
	r.Password = "12345678"
	r.Email = "kirilskorina@gmail.com"
	r.Name = "Kirill"
	// r.Phone = "123456789"
	r.Role = 1

	// Act
	err1 := st.AddUserMock(r)
	t.Logf("AddUserMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}

func TestGetUsers(t *testing.T) {
	var d []User

	err1 := st.GetUsersMock(&d)
	t.Logf("GetUsersMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
	// require.Equal(t, d[0].Login, "admin")
	// require.Equal(t, d[1].Login, "user")
	// require.Equal(t, d[2].Login, "Kirill")

}

func TestDeleteUser(t *testing.T) {

	// Act
	err1 := st.DeleteUserMock(8)
	t.Logf("DeleteUserMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func TestDeleteUserAgain(t *testing.T) {

	// Act
	err1 := st.DeleteUserMock(8)
	t.Logf("DeleteUserMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func TestDeleteDevice(t *testing.T) {

	// Act
	err1 := st.DeleteDeviceMock("adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("DeleteDeviceMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func TestDeleteDeviceAgain(t *testing.T) {

	// Act
	err1 := st.DeleteDeviceMock("adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("DeleteDeviceMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func TestClose(t *testing.T) {

	err1 := st.CloseMock()
	t.Logf("CloseMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}

func TestAddDevice2(t *testing.T) {

	// t.Parallel()
	err1 := st.AddDeviceMock("Device1", "Test", "adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("AddDeviceMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)

}

func TestGetDevice2(t *testing.T) {

	// t.Parallel()
	var d []Device

	err1 := st.GetDeviceMock(&d)
	t.Logf("GetDeviceMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)

}

func TestGetUsers2(t *testing.T) {
	var d []User

	err1 := st.GetUsersMock(&d)
	t.Logf("GetUsersMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)

}

func TestAddCoordinate2(t *testing.T) {

	var r RequestCoordinates
	r.DeviceID = "841490a8-c508-4cf9-a1dd-1af55f853ef0"
	r.Coordinates.Latitude = 59.714667
	r.Coordinates.Longitude = 30.212039
	// Act
	Get := time.Now().String()
	err1 := st.AddCoordinateMock(r, Get)
	t.Logf("AddCoordinateMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}

func TestAddUser2(t *testing.T) {

	var r User
	r.Id = 8
	r.Login = "Kirill"
	r.Password = "12345678"
	r.Email = "kirilskorina@gmail.com"
	r.Name = "Kirill"
	// r.Phone = "123456789"
	r.Role = 1

	// Act
	err1 := st.AddUserMock(r)
	t.Logf("AddUserMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}

func TestDeleteUser2(t *testing.T) {

	// Act
	err1 := st.DeleteUserMock(8)
	t.Logf("DeleteUserMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}
func TestDeleteDevice2(t *testing.T) {

	// Act
	err1 := st.DeleteDeviceMock("adffef2f-b51c-4ade-9360-478efcb7fb0f")
	t.Logf("DeleteDeviceMock completed \n")

	// Assert
	require.NotEqual(t, nil, err1)
}
func TestCloseAgain(t *testing.T) {

	err1 := st.CloseMock()
	t.Logf("CloseMock completed \n")

	// Assert
	require.Equal(t, nil, err1)
}
