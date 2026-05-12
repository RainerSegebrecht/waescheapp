package handlers

import (
	"net/http"
	"time"
	"waescheapp/internal/db"
	"waescheapp/internal/mail"
	"waescheapp/internal/models"
)

// GET /api/status  (öffentlich)
func GetStatus(w http.ResponseWriter, r *http.Request) {
	// Letztes Wäsche-Event
	var event models.LaundryEvent
	var createdAt string
	err := db.DB.QueryRow(`
		SELECT le.id, le.reported_by, u.name, le.created_at
		FROM laundry_events le JOIN users u ON u.id = le.reported_by
		ORDER BY le.created_at DESC LIMIT 1
	`).Scan(&event.ID, &event.ReportedBy, &event.ReporterName, &createdAt)

	var resp models.StatusResponse

	// Alle User
	rows, _ := db.DB.Query("SELECT id, name, email FROM users ORDER BY name")
	defer rows.Close()
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Name, &u.Email)
		resp.AllUsers = append(resp.AllUsers, u)
	}
	resp.TotalUsers = len(resp.AllUsers)

	if err == nil {
		event.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		resp.ActiveEvent = &event

		// Bestätigungen für dieses Event
		cRows, _ := db.DB.Query(`
			SELECT c.id, c.event_id, c.user_id, u.name, c.confirmed_at
			FROM confirmations c JOIN users u ON u.id = c.user_id
			WHERE c.event_id = ?
		`, event.ID)
		defer cRows.Close()
		for cRows.Next() {
			var c models.Confirmation
			var ca string
			cRows.Scan(&c.ID, &c.EventID, &c.UserID, &c.UserName, &ca)
			c.ConfirmedAt, _ = time.Parse("2006-01-02 15:04:05", ca)
			resp.Confirmations = append(resp.Confirmations, c)
		}
		resp.ConfirmedCount = len(resp.Confirmations)
		resp.AllDone = resp.TotalUsers > 0 && resp.ConfirmedCount >= resp.TotalUsers
	}

	writeJSON(w, http.StatusOK, resp)
}

// POST /api/laundry/new  (eingeloggt)
func NewLaundry(w http.ResponseWriter, r *http.Request) {
	claims := claimsFromContext(r.Context())
	res, err := db.DB.Exec("INSERT INTO laundry_events (reported_by) VALUES (?)", claims.UserID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "Fehler beim Anlegen")
		return
	}
	eventID, _ := res.LastInsertId()

	// Alle anderen User per Mail benachrichtigen
	rows, _ := db.DB.Query("SELECT email FROM users WHERE id != ?", claims.UserID)
	defer rows.Close()
	var emails []string
	for rows.Next() {
		var e string
		rows.Scan(&e)
		emails = append(emails, e)
	}
	if len(emails) > 0 {
		go mail.SendNewLaundryNotification(emails, claims.Name)
	}

	writeJSON(w, http.StatusCreated, map[string]any{"event_id": eventID, "message": "Neue Wäsche gemeldet!"})
}

// POST /api/laundry/done  (eingeloggt)
func MarkDone(w http.ResponseWriter, r *http.Request) {
	claims := claimsFromContext(r.Context())

	// Aktuell aktives Event
	var eventID int64
	err := db.DB.QueryRow("SELECT id FROM laundry_events ORDER BY created_at DESC LIMIT 1").Scan(&eventID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "Kein aktives Wäsche-Event")
		return
	}

	_, err = db.DB.Exec("INSERT OR IGNORE INTO confirmations (event_id, user_id) VALUES (?, ?)", eventID, claims.UserID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "Fehler beim Bestätigen")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Wäsche als weggeräumt markiert!"})
}
