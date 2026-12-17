package models

type Athletes struct {
	Id      string  `json:"id"`
	Name    string  `json:"name"`
	Country string  `json:"country"`
	Age     float64 `json:"age"`
}
