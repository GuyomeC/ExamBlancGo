package application

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"

	"github.com/GuyomeC/ExamBlancGo/db"
	"github.com/GuyomeC/ExamBlancGo/models"

	"github.com/google/uuid"
)

var athleteNameRegex = regexp.MustCompile(`^[^0-9!%*@]{2,50}$`)

func validateAthlete(athlete models.Athletes) []string {
	var errorsMsg []string

	if !athleteNameRegex.MatchString(athlete.Name) {
		errorsMsg = append(errorsMsg, "name must be 2 to 50 chars, without digits or ! % * @")
	}
	if len(athlete.Country) < 3 || len(athlete.Country) > 50 {
		errorsMsg = append(errorsMsg, "country must be 3 to 50 chars")
	}
	if athlete.Age < 12 || athlete.Age > 60 {
		errorsMsg = append(errorsMsg, "age must be between 12 and 60")
	}

	return errorsMsg
}

func GetAllAthletes(w http.ResponseWriter, r *http.Request) {
	athletesData, err := db.GetAthletesFromData()
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get athletes", 500)
		return
	}

	msg, err := json.Marshal(athletesData)

	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not translate athletes", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "%s", msg)
}

func GetAthletesById(w http.ResponseWriter, r *http.Request) {

	id, err := uuid.Parse(r.PathValue("id"))

	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "User id is not a uuid", http.StatusBadRequest)
		return
	}
	user, err := db.GetAthleteById(id)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get user", http.StatusInternalServerError)
		return
	}
	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	msg, err := json.Marshal(user)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not translate user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "%s", msg)
}

func CreateAthlete(w http.ResponseWriter, r *http.Request) {
	var athleteDto models.Athletes
	err := json.NewDecoder(r.Body).Decode(&athleteDto)
	if err != nil {
		http.Error(w, "Athlete(name,country,age) needed", http.StatusBadRequest)
		return
	}

	errorsMsg := validateAthlete(athleteDto)
	if len(errorsMsg) > 0 {
		encodedMsg, _ := json.Marshal(errorsMsg)
		http.Error(w, string(encodedMsg), http.StatusBadRequest)
		return
	}

	athleteDto.Id = uuid.New().String()

	err = db.InsertAthlete(athleteDto)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not create athlete", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func UpdateAthlete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Athlete id is not a uuid", http.StatusBadRequest)
		return
	}

	existing, err := db.GetAthleteById(id)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get athlete", http.StatusInternalServerError)
		return
	}
	if existing == nil {
		http.Error(w, "Athlete not found", http.StatusNotFound)
		return
	}

	var athleteDto models.Athletes
	err = json.NewDecoder(r.Body).Decode(&athleteDto)
	if err != nil {
		http.Error(w, "Athlete(name,country,age) needed", http.StatusBadRequest)
		return
	}

	errorsMsg := validateAthlete(athleteDto)
	if len(errorsMsg) > 0 {
		encodedMsg, _ := json.Marshal(errorsMsg)
		http.Error(w, string(encodedMsg), http.StatusBadRequest)
		return
	}

	athleteDto.Id = id.String()

	err = db.UpdateAthlete(athleteDto)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not update athlete", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func DeleteAthlete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Athlete id is not a uuid", http.StatusBadRequest)
		return
	}
	existing, err := db.GetAthleteById(id)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get athlete", http.StatusInternalServerError)
		return
	}
	if existing == nil {
		http.Error(w, "Athlete not found", http.StatusNotFound)
		return
	}

	err = db.DeleteAthlete(id)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not delete athlete", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
