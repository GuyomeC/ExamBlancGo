package main

import (
	"fmt"
	"net/http"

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

	http.HandleFunc("GET /athletes", healthCheck)
	http.HandleFunc("POST /athletes", CreateAthlete)
	http.HandleFunc("GET /athletes{id}", GetAthleteById)
	http.HandleFunc("PUT /athletes{id}", UpdateAthlete)
	http.HandleFunc("DELETE /athletes{id}", GetAthletesById)

	http.ListenAndServe(":8080", nil)
}
