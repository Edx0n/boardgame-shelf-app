package models

type Game struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	PlayCount   int     `json:"playCount"`
	TotalHours  float64 `json:"totalHours"`
	LastWinner  string  `json:"lastWinner"`
}