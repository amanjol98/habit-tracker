package models

type Habit struct {
	Title            string `json:"title"`
	ID               int    `json:"id"`
	IsDone           bool   `json:"is_done"`
	LastCompleteDate string `json:"last_completed_date"`
	Streak           int    `json:"streak"`
}
