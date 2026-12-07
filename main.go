package main 

import (
	"log"
	"net/http"

	"db/controller"
	"db/dao"
)

func main() {

	if err := dao.InitDB(); err != nil {
		log.Fatalf("fail: InitDB %v\n", err)
	}
	http.HandleFunc("/user", handler)

	dao.CloseDBWithSysCall()

	log.Println("Listening...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		controller.SearchUser(w, r)
	case http.MethodPost:
		controller.RegisterUser(w, r)
	default:
		log.Printf("fail: HTTP Method is %s\n", r.Method)
		w.WriteHeader(http.StatusBadRequest)
	}
}
