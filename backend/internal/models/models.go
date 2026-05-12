package models

import "time"

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type LaundryEvent struct {
	ID           int64     `json:"id"`
	ReportedBy   int64     `json:"reported_by"`
	ReporterName string    `json:"reporter_name"`
	CreatedAt    time.Time `json:"created_at"`
}

type Confirmation struct {
	ID          int64     `json:"id"`
	EventID     int64     `json:"event_id"`
	UserID      int64     `json:"user_id"`
	UserName    string    `json:"user_name"`
	ConfirmedAt time.Time `json:"confirmed_at"`
}

type StatusResponse struct {
	ActiveEvent   *LaundryEvent  `json:"active_event"`
	Confirmations []Confirmation `json:"confirmations"`
	AllUsers      []User         `json:"all_users"`
	TotalUsers    int            `json:"total_users"`
	ConfirmedCount int           `json:"confirmed_count"`
	AllDone       bool           `json:"all_done"`
}
