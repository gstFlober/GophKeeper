package handlers

import (
	"encoding/json"
	"gophKeeper/internal/adaptor/http/models"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/useCases"
	"net/http"
)

type AuthHandler struct {
	authUseCase *useCases.AuthService
}

func NewAuthHandler(authUseCase *useCases.AuthService) *AuthHandler {
	return &AuthHandler{authUseCase: authUseCase}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, token, err := h.authUseCase.Register(r.Context(), req.Login, req.Password)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response := models.AuthResponse{
		Token: token,
		User:  user,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, token, err := h.authUseCase.Login(r.Context(), req.Login, req.Password)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response := models.AuthResponse{
		Token: token,
		User:  user,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) handleError(w http.ResponseWriter, err error) {
	switch err {
	case domain.ErrUserAlreadyExists:
		http.Error(w, "User already exists", http.StatusConflict)
	case domain.ErrInvalidCredentials:
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
	default:
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
