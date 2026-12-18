package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/GuyomeC/ExamBlancGo/models"

	"github.com/google/uuid"
)

func InsertMatch(match models.Matches) error {
	_, err := Connection.Exec("INSERT INTO matches(id, athlete1_id, athlete2_id, judge_id, date, score1, score2) VALUES (?,?,?,?,?,?,?)",
		match.Id, match.Athlete1Id, match.Athlete2Id, match.JudgeId, match.Date, match.Score1, match.Score2)
	return err
}

func GetMatchById(id uuid.UUID) (*models.Matches, error) {
	var match models.Matches
	row := Connection.QueryRow("SELECT id, athlete1_id, athlete2_id, judge_id, date, score1, score2 FROM matches WHERE id = ?", id)
	err := row.Scan(&match.Id, &match.Athlete1Id, &match.Athlete2Id, &match.JudgeId, &match.Date, &match.Score1, &match.Score2)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("GetMatchById(db) (id : %s) : %s", id, err.Error())
	}
	return &match, nil
}

func GetMatchesByJudge(judgeId uuid.UUID) ([]models.Matches, error) {
	matches := []models.Matches{}

	rows, err := Connection.Query("SELECT id, athlete1_id, athlete2_id, judge_id, date, score1, score2 FROM matches WHERE judge_id = ? ORDER BY date", judgeId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var match models.Matches
		err = rows.Scan(&match.Id, &match.Athlete1Id, &match.Athlete2Id, &match.JudgeId, &match.Date, &match.Score1, &match.Score2)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}
	return matches, rows.Err()
}

func CountJudgeMatchesBetween(judgeId uuid.UUID, start int64, end int64) (int, error) {
	var count int
	row := Connection.QueryRow("SELECT COUNT(*) FROM matches WHERE judge_id = ? AND date >= ? AND date < ?", judgeId, start, end)
	err := row.Scan(&count)
	return count, err
}

func CountAthletesMatchesBetween(athlete1Id uuid.UUID, athlete2Id uuid.UUID, start int64, end int64) (int, error) {
	var count int
	row := Connection.QueryRow(`SELECT COUNT(*) FROM matches
		WHERE ((athlete1_id = ? AND athlete2_id = ?) OR (athlete1_id = ? AND athlete2_id = ?))
		AND date >= ? AND date < ?`,
		athlete1Id, athlete2Id, athlete2Id, athlete1Id, start, end)
	err := row.Scan(&count)
	return count, err
}

func DeleteMatch(id uuid.UUID) error {
	_, err := Connection.Exec("DELETE FROM matches WHERE id = ?", id)
	return err
}
