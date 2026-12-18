package models

type Judges struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Password string `json:"password,omitempty"`
	Phone    string `json:"phone"`
	XPyears  int    `json:"experience_years"`
}
