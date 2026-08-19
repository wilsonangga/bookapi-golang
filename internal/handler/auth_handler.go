package handler

import (
	"bookapi/internal/auth"
	"bookapi/internal/model"
	"bookapi/internal/repository"
	"encoding/json"
	"errors"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	userRepo repository.UserRepository
	jwtSecret string
}

func NewAuthHandler(userRepo repository.UserRepository,jwtSecret string) *AuthHandler {
	return &AuthHandler{userRepo: userRepo, jwtSecret: jwtSecret}
}

type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := model.ValidateCredentials(req.Username, req.Password); err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	// GenerateFromPassword: input password asli, output hash-nya.
	// Parameter kedua (bcrypt.DefaultCost) itu "seberapa lambat" hashing-nya -
	// semakin tinggi, semakin aman tapi semakin lambat. DefaultCost (10)
	// itu keseimbangan yang direkomendasikan buat kebanyakan kasus.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	user, err := h.userRepo.Create(req.Username, string(hashedPassword))
	if err != nil {
		if errors.Is(err, repository.ErrUserExists) {
			http.Error(w, "Username already exists", http.StatusConflict)
			return
		}
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user) // aman, karena PasswordHash punya tag json:"-"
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

	user, err := h.userRepo.GetByUsername(req.Username)
	if err != nil {
		// Sengaja pesan error-nya SAMA baik username nggak ketemu
		// maupun password salah - lihat penjelasan di bawah kenapa ini penting.
		http.Error(w, "Username or password incorrect", http.StatusUnauthorized)
		return
	}

	// CompareHashAndPassword: bandingin hash yang tersimpan dengan
	// password yang baru diinput. INI YANG MENGGANTIKAN proses "decrypt" -
	// karena bcrypt itu one-way, kita nggak pernah "buka" hash jadi
	// password asli, kita cuma bisa "cek cocok atau nggak".
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		http.Error(w, "Username or password incorrect", http.StatusUnauthorized)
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