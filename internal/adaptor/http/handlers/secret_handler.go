package handlers

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/mux"
	"gophKeeper/internal/adaptor/http/middleware"
	"gophKeeper/internal/adaptor/http/models"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/useCases"
	"net/http"
)

type SecretHandler struct {
	secretUseCase *useCases.SecretService
}

func NewSecretHandler(secretUseCase *useCases.SecretService) *SecretHandler {
	return &SecretHandler{secretUseCase: secretUseCase}
}

func (h *SecretHandler) CreateSecret(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r.Context())
	encryptionKey := r.Header.Get("X-Encryption-Key")

	if encryptionKey == "" {
		http.Error(w, "Encryption key required", http.StatusBadRequest)
		return
	}

	var req models.CreateSecretRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Printf("Creating secret for user %s: type=%v, meta=%s\n", userID, req.Type, req.Meta)

	secret, err := h.secretUseCase.CreateSecret(r.Context(), userID, req.Type, req.Data, req.Meta, encryptionKey)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response := models.SecretResponse{
		ID:        secret.ID,
		Type:      secret.Type,
		Meta:      secret.Meta,
		Version:   secret.Version,
		CreatedAt: secret.CreatedAt,
		UpdatedAt: secret.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *SecretHandler) handleError(w http.ResponseWriter, err error) {
	switch err {
	case domain.ErrSecretNotFound:
		http.Error(w, "Secret not found", http.StatusNotFound)
	case domain.ErrInvalidSecretData:
		http.Error(w, "Invalid secret data: "+err.Error(), http.StatusBadRequest)
	case domain.ErrUnauthorized:
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	default:
		fmt.Printf("Internal server error: %v\n", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
func (h *SecretHandler) GetSecret(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if err := recover(); err != nil {
			fmt.Printf("🚨 PANIC in GetSecret: %v\n", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
	}()

	userID := middleware.GetUserIDFromContext(r.Context())
	encryptionKey := r.Header.Get("X-Encryption-Key")
	vars := mux.Vars(r)
	secretID := vars["id"]

	fmt.Printf("🔑 GetSecret - UserID: %s, SecretID: %s\n", userID, secretID)
	fmt.Printf("🔐 Encryption key provided: %t\n", encryptionKey != "")

	if encryptionKey == "" {
		http.Error(w, "Encryption key required", http.StatusBadRequest)
		return
	}

	secret, data, err := h.secretUseCase.GetSecret(r.Context(), secretID, userID, encryptionKey)
	if err != nil {
		fmt.Printf("❌ GetSecret use case error: %v\n", err)
		h.handleError(w, err)
		return
	}

	response := models.SecretResponse{
		ID:        secret.ID,
		Type:      secret.Type,
		Data:      data,
		Meta:      secret.Meta,
		Version:   secret.Version,
		CreatedAt: secret.CreatedAt,
		UpdatedAt: secret.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Printf("❌ Failed to encode response: %v\n", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	fmt.Printf("✅ GetSecret completed successfully for secret: %s\n", secret.ID)
}
func (h *SecretHandler) ListSecrets(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r.Context())

	secrets, err := h.secretUseCase.ListSecrets(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response := models.ListSecretsResponse{Secrets: secrets}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *SecretHandler) UpdateSecret(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r.Context())
	encryptionKey := r.Header.Get("X-Encryption-Key")
	vars := mux.Vars(r)
	var meta string
	secretID := vars["id"]

	secret, _, err := h.secretUseCase.GetSecret(r.Context(), secretID, userID, encryptionKey)
	if err != nil {
		h.handleError(w, err)
		return
	}

	var req models.UpdateSecretRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Type != 0 {
		secret.Type = req.Type
	}

	if req.Meta != "" {
		meta = req.Meta
	}

	err = h.secretUseCase.UpdateSecret(r.Context(), secret, req.Data, meta, encryptionKey)
	if err != nil {
		h.handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SecretHandler) DeleteSecret(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromContext(r.Context())
	vars := mux.Vars(r)
	secretID := vars["id"]

	err := h.secretUseCase.DeleteSecret(r.Context(), secretID, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
