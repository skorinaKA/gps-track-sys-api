package httpserver

import (
	"bytes"
	"encoding/json"
	"gps-track-sys-api/internal/storage/pgsql"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAddDevice(t *testing.T) {
	var b bytes.Buffer
	var d pgsql.Device

	d.Id = "14c00a88-f6f0-4867-a53f-1a228c43e7b9"
	d.Name = "TestDevice"
	d.Description = "For Test. It could be deleted"

	enc := json.NewEncoder(&b)
	err1 := enc.Encode(d)
	_ = err1
	r := bytes.NewReader([]byte(b.Bytes()))
	_ = r

	// Act
	resp, err := http.Post("http://localhost:8088/add/device", "application/json", r)
	_ = err

	// Assert
	require.Equal(t, 200, resp.StatusCode)
}

func TestAddDeviceFail(t *testing.T) {
	var b bytes.Buffer
	var d pgsql.Device

	d.Id = ""
	d.Name = "TestDeviceFail"
	d.Description = "For Test. It could be deleted"

	enc := json.NewEncoder(&b)
	err1 := enc.Encode(d)
	_ = err1
	r := bytes.NewReader([]byte(b.Bytes()))
	_ = r

	// Act
	resp, err := http.Post("http://localhost:8088/add/device", "application/json", r)
	_ = err

	// Assert
	require.Equal(t, 400, resp.StatusCode)
}

func TestAddDeviceAgain(t *testing.T) {
	var b bytes.Buffer
	var d pgsql.Device

	d.Id = "14c00a88-f6f0-4867-a53f-1a228c43e7b9"
	d.Name = "TestDevice"
	d.Description = "For Test. It could be deleted"

	enc := json.NewEncoder(&b)
	err1 := enc.Encode(d)
	_ = err1
	r := bytes.NewReader([]byte(b.Bytes()))
	_ = r

	// Act
	resp, err := http.Post("http://localhost:8088/add/device", "application/json", r)
	_ = err

	// Assert
	require.Equal(t, 200, resp.StatusCode)
}

func TestAddUser(t *testing.T) {
}

func TestAddUserFail(t *testing.T) {
}

func TestAddUserAgain(t *testing.T) {
}

func TestDeleteDevice(t *testing.T) {
}

func TestDeleteDeviceFail(t *testing.T) {
}

func TestDeleteDeviceAgain(t *testing.T) {
}

func TestDeleteUser(t *testing.T) {
}

func TestDeleteUserFail(t *testing.T) {
}

func TestDeleteUserAgain(t *testing.T) {
}

func TestAddCoordinate(t *testing.T) {
	var b bytes.Buffer
	var d pgsql.RequestCoordinates

	d.Coordinates.Latitude = 60.01
	d.Coordinates.Longitude = 30.01
	d.DeviceID = "14c00a88-f6f0-4867-a53f-1a228c43e7b6"

	enc := json.NewEncoder(&b)
	err := enc.Encode(d)
	_ = err
	r := bytes.NewBuffer([]byte(b.Bytes()))
	_ = r

	// fmt.Println(r)

	// var q pgsql.RequestCoordinates
	// err := json.NewDecoder(r).Decode(&q)
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(q.DeviceID)
	// fmt.Println(q.Coordinates.Latitude)
	// fmt.Println(q.Coordinates.Longitude)

	// Act
	for i := 0; i < 6; i++ {
		resp, err := http.Post("http://localhost:8088/add/coordinate", "application/json", r)
		_ = err
		require.Equal(t, 200, resp.StatusCode)
	}

	// Assert
}

func TestAddCoordinateFail(t *testing.T) {
	var b bytes.Buffer
	var d pgsql.Device

	d.Id = ""
	d.Name = "TestDeviceFail"
	d.Description = "For Test. It could be deleted"

	enc := json.NewEncoder(&b)
	err1 := enc.Encode(d)
	_ = err1
	r := bytes.NewReader([]byte(`{"foo":"bar"}`))

	// Act
	resp, err := http.Post("http://localhost:8088/add/coordinate", "application/json", r)
	_ = err

	// Assert
	require.Equal(t, 400, resp.StatusCode)
}
