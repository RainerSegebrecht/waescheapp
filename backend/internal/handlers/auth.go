package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"waescheapp/internal/auth"
	"waescheapp/internal/db"
	"waescheapp/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func errorJSON(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ---- Auth Middleware ----

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			errorJSON(w, http.StatusUnauthorized, "Nicht autorisiert")
			return
		}
		claims, err := auth.ParseToken(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			errorJSON(w, http.StatusUnauthorized, "Ungültiger Token")
			return
		}
		r = r.WithContext(withClaims(r.Context(), claims))
		next.ServeHTTP(w, r)
	})
}

// ---- Register ----

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" || req.Email == "" || req.Password == "" {
		errorJSON(w, http.StatusBadRequest, "Name, E-Mail und Passwort erforderlich")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "Fehler beim Hashieren")
		return
	}
	res, err := db.DB.Exec("INSERT INTO users (name, email, password) VALUES (?, ?, ?)", req.Name, req.Email, string(hash))
	if err != nil {
		errorJSON(w, http.StatusConflict, "E-Mail bereits registriert")
		return
	}
	id, _ := res.LastInsertId()
	token, _ := auth.GenerateToken(id, req.Name, req.Email)
	writeJSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  models.User{ID: id, Name: req.Name, Email: req.Email},
	})
}

// ---- Login ----

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "Ungültige Anfrage")
		return
	}
	var id int64
	var name, hash string
	err := db.DB.QueryRow("SELECT id, name, password FROM users WHERE email = ?", req.Email).Scan(&id, &name, &hash)
	if err != nil {
		errorJSON(w, http.StatusUnauthorized, "E-Mail oder Passwort falsch")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		errorJSON(w, http.StatusUnauthorized, "E-Mail oder Passwort falsch")
		return
	}
	token, _ := auth.GenerateToken(id, name, req.Email)
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  models.User{ID: id, Name: name, Email: req.Email},
	})
}
