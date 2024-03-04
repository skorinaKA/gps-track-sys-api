package httpserver

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gps-track-sys-api/internal/storage/pgsql"
	"log"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

var (
	St  *pgsql.Storage
	Lg  *slog.Logger
	Get string
)

func HelloWorld(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World!"))
}

func GoodbyeWorld(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Goodbye World!"))
}

func AddDevice(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Test pgsql!"))
	err := St.AddDevice("Device1", "Test", "adffef2f-b51c-4ade-9360-478efcb7fb0f")
	if err != nil {
		Lg.Error(err.Error())
	}
}

func GetDevice(w http.ResponseWriter, r *http.Request) {
	// w.Write([]byte("get/device!\n"))
	w.Header().Set("Access-Control-Allow-Origin", "*")
	var b bytes.Buffer
	var t []pgsql.Device
	err := St.GetDevice(&t)
	fmt.Println(t)
	if err != nil {
		Lg.Error(err.Error())
	}
	if err != nil {
		panic(err)
	}
	enc := json.NewEncoder(&b)
	err1 := enc.Encode(t)
	if err1 != nil {
		Lg.Error(err1.Error())
	}

	w.Write([]byte(b.Bytes()))
}

func AddCoordinate(w http.ResponseWriter, r *http.Request) {
	fmt.Println("TESTING")
	var t pgsql.RequestCoordinates
	log.Println(r.Body)
	err := json.NewDecoder(r.Body).Decode(&t)
	if err != nil {
		panic(err)
	}
	log.Println(t.DeviceID)
	log.Println(t.Coordinates.Latitude)
	log.Println(t.Coordinates.Longitude)
	fmt.Println(time.Now().String())
	w.Write([]byte("Add new coordinaate: " + t.DeviceID))
	Get = time.Now().String()
	St.AddCoordinate(t, Get)
	if err != nil {
		Lg.Error(err.Error())
	}
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	var b bytes.Buffer
	var t []pgsql.User
	err := St.GetUsers(&t)
	fmt.Println(t)
	if err != nil {
		Lg.Error(err.Error())
	}
	if err != nil {
		panic(err)
	}
	enc := json.NewEncoder(&b)
	err1 := enc.Encode(t)
	if err1 != nil {
		Lg.Error(err1.Error())
	}
	w.Write([]byte(b.Bytes()))
}

func AddUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	var t pgsql.User
	log.Println(r.Body)
	err := json.NewDecoder(r.Body).Decode(&t)
	if err != nil {
		panic(err)
	}
	log.Println(t.Login)
	log.Println(t.Name)
	fmt.Println(time.Now().String())
	w.Write([]byte("Add new user: " + t.Login))
	Get = time.Now().String()
	St.AddUser(t)
	if err != nil {
		Lg.Error(err.Error())
	}
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	var t pgsql.DeleteUserRequest
	log.Println(r.Body)
	err := json.NewDecoder(r.Body).Decode(&t)
	if err != nil {
		panic(err)
	}
	w.Write([]byte("Delete User: " + strconv.Itoa(t.Id)))
	St.DeleteUser(t.Id)
	if err != nil {
		Lg.Error(err.Error())
	}
}

func DeleteDevice(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	var t pgsql.DeleteDeviceRequest
	log.Println(r.Body)
	err := json.NewDecoder(r.Body).Decode(&t)
	if err != nil {
		panic(err)
	}
	w.Write([]byte("Delete Device: " + t.Id))
	St.DeleteDevice(t.Id)
	if err != nil {
		Lg.Error(err.Error())
	}
}
