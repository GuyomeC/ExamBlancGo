package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/GuyomeC/ExamBlancGo/models"

	"github.com/google/uuid"
)

func GetAthleteByName(name string) (*models.Athletes, error) {
	var athlete models.Athletes
	row := Connection.QueryRow("SELECT id, name, country, age FROM user WHERE name = ?", name)
	err := row.Scan(&athlete.Id, &athlete.Name, &athlete.Country, &athlete.Age)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("GetAthleteByName(db) (name : %s) : %s", name, err.Error())
	}
	return &athlete, nil
}

func GetAthleteById(id uuid.UUID) (*models.Athletes, error) {
	var athlete models.Athletes
	row := Connection.QueryRow("SELECT id, name, country, age FROM user WHERE id = ?", id)
	err := row.Scan(&athlete.Id, &athlete.Name, &athlete.Country, &athlete.Age)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("GetAthleteById(db) (id : %s) : %s", id, err.Error())
	}
	return &athlete, nil
}

func GetAthletesFromData() ([]models.Athletes, error) {
	var athletes []models.Athletes

	rows, err := Connection.Query("SELECT id, name, country, age FROM athletes.user")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var athlete models.Athletes
		err = rows.Scan(&athlete.Id, &athlete.Name, &athlete.Country, &athlete.Age)
		if err != nil {
			return nil, err
		}
		athletes = append(athletes, athlete)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return athletes, nil
}

func InsertAthlete(athletes models.Athletes) error {
	_, err := Connection.Exec("INSERT INTO athletes.user(id, name, country, age) VALUES (?,?,?,?)",
		athletes.Id, athletes.Name, athletes.Country, athletes.Age)

	if err != nil {
		return err
	}

	return nil
}

func UpdateAthlete(athlete models.Athletes) error {
	_, err := Connection.Exec("UPDATE athletes SET name = ?, country = ?, age = ? WHERE id = ?",
		athlete.Name, athlete.Country, athlete.Age, athlete.Id)
	if err != nil {
		return err
	}

	return nil
}

func DeleteAthlete(id uuid.UUID) error {
	_, err := Connection.Exec("DELETE FROM athletes WHERE id = ?", id)
	if err != nil {
		return err
	}

	return nil
}
