package main

import (
	"fmt"
	"net/http"

	"github.com/GuyomeC/ExamBlancGo/application"
	"github.com/GuyomeC/ExamBlancGo/db"
	"github.com/GuyomeC/ExamBlancGo/models"
)

var athletesData []models.Athletes

func healthCheck(w http.ResponseWriter, r *http.Request) {
	// err := db.Connection.Ping()
	// if err != nil {
	// 	http.Error(w, err.Error(), http.StatusInternalServerError)
	// 	return
	// }
	fmt.Fprintf(w, "ping successful")
}

func main() {

	db.Connection = db.NewDB()

	http.HandleFunc("GET /athletes", application.GetAllAthletes)
	http.HandleFunc("POST /athletes", application.CreateAthlete)
	http.HandleFunc("GET /athletes/{id}", application.GetAthletesById)
	http.HandleFunc("PUT /athletes/{id}" /*UpdateAthlete*/)
	http.HandleFunc("DELETE /athletes/{id}" /*GetAthletesById*/)

	http.ListenAndServe(":8080", nil)
}
