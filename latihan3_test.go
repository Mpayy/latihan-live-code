package latihan_tes

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/julienschmidt/httprouter"
)

//Soal 3 — REST API Mini (30 menit)
//Ini yang paling mungkin keluar. Buat API sederhana untuk manajemen user dengan endpoint:
//POST   /users        → buat user baru (nama, email)
//GET    /users        → list semua user
//GET    /users/:id    → get user by id
//Pakai httprouter, data boleh di memori (tidak perlu database). Response harus JSON dengan format:
//json{ "status": "success", "data": {...} }

type User struct {
	Name  string
	Email string
}

var users []User

func TestManagemenUser(t *testing.T) {
	router := httprouter.New()
	router.POST("/api/users", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		var user User
		err := json.NewDecoder(r.Body).Decode(&user)
		if err != nil {
			fmt.Println(err)
			return
		}
		users = append(users, user)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "success",
			"data":   users,
		})
	})
	router.GET("/api/users", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "success",
			"data":   users,
		})
	})
	router.GET("/api/users/:id", func(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
		idString := params.ByName("id")
		id, _ := strconv.Atoi(idString)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "success",
			"data":   users[id],
		})
	})

	reqBody := `{"name": "pai", "email": "rifaih@gmail.com"}`
	requestCreate := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(reqBody))
	requestCreate.Header.Add("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, requestCreate)
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))

	requestGetAll := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	requestGetAll.Header.Add("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, requestGetAll)
	response = recorder.Result()
	body, _ = io.ReadAll(response.Body)
	fmt.Println(string(body))

	requestFindId := httptest.NewRequest(http.MethodGet, "/api/users/1", nil)
	requestFindId.Header.Add("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, requestFindId)
	response = recorder.Result()
	body, _ = io.ReadAll(response.Body)
	fmt.Println(string(body))
}
