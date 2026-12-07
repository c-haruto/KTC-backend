package controller

import (
	"db/usecase"
	"encoding/json"
	"log"
	"net/http"
	"unicode/utf8"
)

type UserReqForHTTPPost struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}
type UserResForHTTPPost struct {
	Id string `json:"id"`
}

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req UserReqForHTTPPost
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("fail: json.Decode, %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if req.Name == "" || utf8.RuneCountInString(req.Name) > 50 {
		log.Println("fail: name is empty or too long")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if req.Age < 20 || req.Age > 80 {
		log.Println("fail: age is out of range")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id, err := usecase.RegisterUser(req.Name, req.Age)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	bytes, err := json.Marshal(UserResForHTTPPost{Id: id})
	if err != nil {
		log.Printf("fail: json.Marshal, %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}
