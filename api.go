package main

import (
	"net/http"

	"github.com/GuyomeC/ExamBlancGo/application"
	"github.com/GuyomeC/ExamBlancGo/db"
)

func main() {

	db.Connection = db.NewDB()

	http.HandleFunc("GET /athletes", application.GetAllAthletes)
	http.HandleFunc("POST /athletes", application.CreateAthlete)
	http.HandleFunc("GET /athletes/{id}", application.GetAthletesById)
	http.HandleFunc("PUT /athletes/{id}", application.UpdateAthlete)
	http.HandleFunc("DELETE /athletes/{id}", application.DeleteAthlete)

	http.HandleFunc("GET /judges", application.GetAllJudges)
	http.HandleFunc("POST /judges", application.CreateJudge)
	http.HandleFunc("GET /judges/{id}", application.GetJudgeById)
	http.HandleFunc("DELETE /judges/{id}", application.DeleteJudge)

	http.HandleFunc("POST /matches", application.CreateMatch)
	http.HandleFunc("GET /judges/{id}/matches", application.GetJudgeMatches)
	http.HandleFunc("DELETE /matches/{id}", application.DeleteMatch)

	http.HandleFunc("POST /login", application.Login)

	http.ListenAndServe(":8081", nil)
}
