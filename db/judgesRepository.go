package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/GuyomeC/ExamBlancGo/models"

	"github.com/google/uuid"
)

func GetJudgeByName(name string) (*models.Judges, error) {
	var judge models.Judges
	row := Connection.QueryRow("SELECT id, name, password, phone, experience_years FROM judges WHERE name = ?", name)
	err := row.Scan(&judge.Id, &judge.Name, &judge.Password, &judge.Phone, &judge.XPyears)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("GetJudgeByName(db) (name : %s) : %s", name, err.Error())
	}
	return &judge, nil
}

func GetJudgeById(id uuid.UUID) (*models.Judges, error) {
	var judge models.Judges
	row := Connection.QueryRow("SELECT id, name, phone, experience_years FROM judges WHERE id = ?", id)
	err := row.Scan(&judge.Id, &judge.Name, &judge.Phone, &judge.XPyears)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("GetJudgeById(db) (id : %s) : %s", id, err.Error())
	}
	return &judge, nil
}

func GetJudgesFromData() ([]models.Judges, error) {
	var judges []models.Judges

	rows, err := Connection.Query("SELECT id, name, password, phone, experience_years FROM examblanc.judges")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var judge models.Judges
		err = rows.Scan(&judge.Id, &judge.Name, &judge.Password, &judge.Phone, &judge.XPyears)
		if err != nil {
			return nil, err
		}
		judges = append(judges, judge)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return judges, nil
}

func InsertJudge(judges models.Judges) error {
	_, err := Connection.Exec("INSERT INTO examblanc.judges(id, name, password, phone, experience_years) VALUES (?,?,?,?,?)",
		judges.Id, judges.Name, judges.Password, judges.Phone, judges.XPyears)

	if err != nil {
		return err
	}

	return nil
}

func DeleteJudge(id uuid.UUID) error {
	_, err := Connection.Exec("DELETE FROM judges WHERE id = ?", id)
	if err != nil {
		return err
	}

	return nil
}
