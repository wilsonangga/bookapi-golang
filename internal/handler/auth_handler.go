package handler

import (
	"bookapi/internal/auth"
	"encoding/json"
	"net/http"
)

type AuthHandler struct {
	jwtSecret string
}

func NewAuthHandler(jwtSecret string) *AuthHandler {
	return &AuthHandler{jwtSecret: jwtSecret}
}

type loginRequest struct{
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct{
	Token string `json:"token"`
}

// Login endpoint super simpel - user/password di-hardcode dulu.
// Di real project, ini bakal cek ke database (dengan password di-hash,
// BUKAN disimpan plain text - itu topik terpisah, bcrypt biasanya dipakai).
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req loginRequest
	if err :=json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validasi super sederhana - hardcoded, cuman buat contoh.
	if req.Username != "admin" || req.Password != "password" {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	token, err := auth.GenerateToken(req.Username, h.jwtSecret)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(loginResponse{Token: token})
}