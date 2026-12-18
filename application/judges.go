package application

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/GuyomeC/ExamBlancGo/db"
	"github.com/GuyomeC/ExamBlancGo/models"
	"github.com/GuyomeC/ExamBlancGo/utils"

	"github.com/google/uuid"
)

var judgeNameRegex = regexp.MustCompile(`^[^0-9!%*@]{2,50}$`)
var phoneRegex = regexp.MustCompile(`0^0[0-9]{9}$`)

func validateJudge(judge models.Judges) []string {
	var errorsMsg []string

	if !judgeNameRegex.MatchString(judge.Name) {
		errorsMsg = append(errorsMsg, "name must be 2 to 50 chars, without digits or ! % * @")
	}
	if len(judge.Password) < 6 || len(judge.Password) > 50 {
		errorsMsg = append(errorsMsg, "password must be 6 to 50 chars")
	}
	if !strings.ContainsAny(judge.Password, "!+*/") {
		errorsMsg = append(errorsMsg, "password must contain at least one of ! + * /")
	}
	if !phoneRegex.MatchString(judge.Phone) {
		errorsMsg = append(errorsMsg, "phone must be 10 digits starting with 0")
	}
	if judge.XPyears < 0 {
		errorsMsg = append(errorsMsg, "experience years must be higher than 0")
	}

	return errorsMsg
}

func GetAllJudges(w http.ResponseWriter, r *http.Request) {
	judgesData, err := db.GetJudgesFromData()
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get judges", 500)
		return
	}

	msg, err := json.Marshal(judgesData)

	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not translate judges", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "%s", msg)
}

func GetJudgeById(w http.ResponseWriter, r *http.Request) {

	id, err := uuid.Parse(r.PathValue("id"))

	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "User id is not a uuid", http.StatusBadRequest)
		return
	}
	judge, err := db.GetJudgeById(id)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get judge", http.StatusInternalServerError)
		return
	}
	if judge == nil {
		http.Error(w, "judge not found", http.StatusNotFound)
		return
	}

	msg, err := json.Marshal(judge)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not translate judge", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "%s", msg)
}

func CreateJudge(w http.ResponseWriter, r *http.Request) {
	var judgeDto models.Judges
	err := json.NewDecoder(r.Body).Decode(&judgeDto)
	if err != nil {
		http.Error(w, "Judge(name,password,experience_years,phone) needed", http.StatusBadRequest)
		return
	}

	errorsMsg := validateJudge(judgeDto)
	if len(errorsMsg) > 0 {
		encodedMsg, _ := json.Marshal(errorsMsg)
		http.Error(w, string(encodedMsg), http.StatusBadRequest)
		return
	}
	existing, err := db.GetJudgeByName(judgeDto.Name)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not check judge name", http.StatusInternalServerError)
		return
	}
	if existing != nil {
		http.Error(w, "name must be unique", http.StatusConflict)
		return
	}

	judgeDto.Id = uuid.New().String()
	judgeDto.Password = utils.HashPassword(judgeDto.Password)

	err = db.InsertJudge(judgeDto)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not create judge", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func DeleteJudge(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Judge id is not a uuid", http.StatusBadRequest)
		return
	}
	existing, err := db.GetJudgeById(id)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get judge", http.StatusInternalServerError)
		return
	}
	if existing == nil {
		http.Error(w, "Judge not found", http.StatusNotFound)
		return
	}

	err = db.DeleteJudge(id)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not delete judge", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
