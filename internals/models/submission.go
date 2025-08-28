package models

type Submission struct {
	ID     int    `json:"id"`
	UserID int    `json:"user_id"`
	Video  string `json:"video"`
	Result string `json:"result"`
}
