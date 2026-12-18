package application

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/GuyomeC/ExamBlancGo/db"
	"github.com/GuyomeC/ExamBlancGo/models"
	"github.com/GuyomeC/ExamBlancGo/utils"
)

func Login(w http.ResponseWriter, r *http.Request) {
	var creds models.Credentials
	err := json.NewDecoder(r.Body).Decode(&creds)
	if err != nil {
		http.Error(w, "Credentials(name,password) needed", http.StatusBadRequest)
		return
	}

	judge, err := db.GetJudgeByName(creds.Name)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get judge", http.StatusInternalServerError)
		return
	}
	if judge == nil || judge.Password != utils.HashPassword(creds.Password) {
		http.Error(w, "Invalid name or password", http.StatusUnauthorized)
		return
	}

	token, err := utils.GenerateJWT(judge.Name)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not generate token", http.StatusInternalServerError)
		return
	}

	msg, err := json.Marshal(map[string]string{"token": token})
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not translate token", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "%s", msg)
}

func currentJudge(w http.ResponseWriter, r *http.Request) (*models.Judges, bool) {
	tokenString := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	name, err := utils.VerifyJWT(tokenString)
	if err != nil {
		http.Error(w, "Invalid or missing token", http.StatusUnauthorized)
		return nil, false
	}

	judge, err := db.GetJudgeByName(name)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get judge", http.StatusInternalServerError)
		return nil, false
	}
	if judge == nil {
		http.Error(w, "Judge no longer exists", http.StatusUnauthorized)
		return nil, false
	}

	return judge, true
}
