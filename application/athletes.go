package application

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/GuyomeC/ExamBlancGo/db"
	"github.com/GuyomeC/ExamBlancGo/models"
	"github.com/GuyomeC/ExamBlancGo/utils"

	"github.com/google/uuid"
)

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
	tokenString := r.Header.Get("Authorization")
	name, err := utils.VerifyJWT(tokenString)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}
	currentAthletes, err := db.GetAthleteByName(name)
	if err != nil {
		http.Error(w, "Server could not get Athletes", http.StatusInternalServerError)
		return
	}
	if currentAthletes == nil {
		http.Error(w, "Athletes no longer exists", http.StatusUnauthorized)
		return
	}
	//verifier s'il a plus de 15 en grade
	if currentAthletes.Age < 15 {
		http.Error(w, "Grade too low", http.StatusForbidden)
		return
	}

	id, err := uuid.Parse(r.PathValue("UserId"))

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
	var userDto models.Athletes
	err := json.NewDecoder(r.Body).Decode(&userDto)
	if err != nil {
		http.Error(w, "Athlete(id,name,country,age) needed", http.StatusBadRequest)
		return
	}

	//validation du DataTransferObject DTO

	var errorsMsg []string

	if len(userDto.Name) > 20 || len(userDto.Name) < 3 {
		errorsMsg = append(errorsMsg, "Name should be between 3 and 20 chars")
	}
	if len(userDto.Country) > 50 || len(userDto.Country) < 3 {
		errorsMsg = append(errorsMsg, "Country should be between 3 and 50 chars")
	}
	if userDto.Age > 70.0 || userDto.Age < 8.0 {
		errorsMsg = append(errorsMsg, "Age should be between 8.0 and 70.0 chars")
	}

	if len(errorsMsg) > 0 {
		encodedMsg, _ := json.Marshal(errorsMsg)
		http.Error(w, string(encodedMsg), http.StatusBadRequest)
		return
	}

	userDto.Id = uuid.New().String()

	err = db.InsertAthlete(userDto)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not create user", 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func UpdateAthlete(w http.ResponseWriter, r *http.Request) {
	tokenString := r.Header.Get("Authorization")
	name, err := utils.VerifyJWT(tokenString)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	currentAthletes, err := db.GetAthleteByName(name)
	if err != nil {
		http.Error(w, "Server could not get Athletes", http.StatusInternalServerError)
		return
	}
	if currentAthletes == nil {
		http.Error(w, "Athletes no longer exists", http.StatusUnauthorized)
		return
	}

	id, err := uuid.Parse(r.PathValue("UserId"))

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
