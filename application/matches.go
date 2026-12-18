package application

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/GuyomeC/ExamBlancGo/db"
	"github.com/GuyomeC/ExamBlancGo/models"

	"github.com/google/uuid"
)

const maxMatchesPerJudgePerDay = 5

func validateMatch(match models.MatchesInput) []string {
	var errorsMsg []string

	if uuid.Validate(match.Athlete1Id) != nil {
		errorsMsg = append(errorsMsg, "athlete1_id must be a uuid")
	}
	if uuid.Validate(match.Athlete2Id) != nil {
		errorsMsg = append(errorsMsg, "athlete2_id must be a uuid")
	}
	if uuid.Validate(match.JudgeId) != nil {
		errorsMsg = append(errorsMsg, "judge_id must be a uuid")
	}
	if match.Athlete1Id == match.Athlete2Id {
		errorsMsg = append(errorsMsg, "the two athletes must be different")
	}
	if match.Date == nil {
		errorsMsg = append(errorsMsg, "date is required")
	} else if *match.Date > time.Now().Unix() {
		errorsMsg = append(errorsMsg, "date cannot be in the future")
	}
	if match.Score1 == nil || *match.Score1 < 0 {
		errorsMsg = append(errorsMsg, "score1 is required and must be 0 or more")
	}
	if match.Score2 == nil || *match.Score2 < 0 {
		errorsMsg = append(errorsMsg, "score2 is required and must be 0 or more")
	}

	return errorsMsg
}

func dayBounds(timestamp int64) (int64, int64) {
	t := time.Unix(timestamp, 0)
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	end := start.AddDate(0, 0, 1)
	return start.Unix(), end.Unix()
}

func CreateMatch(w http.ResponseWriter, r *http.Request) {
	var matchDto models.MatchesInput
	err := json.NewDecoder(r.Body).Decode(&matchDto)
	if err != nil {
		http.Error(w, "Match(athlete1_id,athlete2_id,judge_id,date,score1,score2) needed", http.StatusBadRequest)
		return
	}

	errorsMsg := validateMatch(matchDto)
	if len(errorsMsg) > 0 {
		encodedMsg, _ := json.Marshal(errorsMsg)
		http.Error(w, string(encodedMsg), http.StatusBadRequest)
		return
	}

	athlete1Id := uuid.MustParse(matchDto.Athlete1Id)
	athlete2Id := uuid.MustParse(matchDto.Athlete2Id)
	judgeId := uuid.MustParse(matchDto.JudgeId)

	judge, err := db.GetJudgeById(judgeId)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get judge", http.StatusInternalServerError)
		return
	}
	if judge == nil {
		http.Error(w, "Judge not found", http.StatusNotFound)
		return
	}

	for _, athleteId := range []uuid.UUID{athlete1Id, athlete2Id} {
		athlete, err := db.GetAthleteById(athleteId)
		if err != nil {
			fmt.Println(err.Error())
			http.Error(w, "Server could not get athlete", http.StatusInternalServerError)
			return
		}
		if athlete == nil {
			http.Error(w, "Athlete "+athleteId.String()+" not found", http.StatusNotFound)
			return
		}
	}

	dayStart, dayEnd := dayBounds(*matchDto.Date)

	judgeMatches, err := db.CountJudgeMatchesBetween(judgeId, dayStart, dayEnd)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not count judge matches", http.StatusInternalServerError)
		return
	}
	if judgeMatches >= maxMatchesPerJudgePerDay {
		http.Error(w, "Judge already has 5 matches this day", http.StatusConflict)
		return
	}

	sameOpponentMatches, err := db.CountAthletesMatchesBetween(athlete1Id, athlete2Id, dayStart, dayEnd)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not count athletes matches", http.StatusInternalServerError)
		return
	}
	if sameOpponentMatches > 0 {
		http.Error(w, "These athletes already faced each other this day", http.StatusConflict)
		return
	}

	match := models.Matches{
		Id:         uuid.New().String(),
		Athlete1Id: matchDto.Athlete1Id,
		Athlete2Id: matchDto.Athlete2Id,
		JudgeId:    matchDto.JudgeId,
		Date:       *matchDto.Date,
		Score1:     *matchDto.Score1,
		Score2:     *matchDto.Score2,
	}

	err = db.InsertMatch(match)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not create match", http.StatusInternalServerError)
		return
	}

	msg, err := json.Marshal(match)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not translate match", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "%s", msg)
}

func GetJudgeMatches(w http.ResponseWriter, r *http.Request) {
	judgeId, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Judge id is not a uuid", http.StatusBadRequest)
		return
	}

	judge, err := db.GetJudgeById(judgeId)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get judge", http.StatusInternalServerError)
		return
	}
	if judge == nil {
		http.Error(w, "Judge not found", http.StatusNotFound)
		return
	}

	matches, err := db.GetMatchesByJudge(judgeId)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get matches", http.StatusInternalServerError)
		return
	}

	msg, err := json.Marshal(matches)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not translate matches", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "%s", msg)
}

func DeleteMatch(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Match id is not a uuid", http.StatusBadRequest)
		return
	}

	existing, err := db.GetMatchById(id)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not get match", http.StatusInternalServerError)
		return
	}
	if existing == nil {
		http.Error(w, "Match not found", http.StatusNotFound)
		return
	}

	err = db.DeleteMatch(id)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Server could not delete match", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
