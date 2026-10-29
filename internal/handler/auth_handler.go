package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/alexander-kovalev2110/REST-API-BANK_backend_go/internal/middleware"
	"github.com/alexander-kovalev2110/REST-API-BANK_backend_go/internal/usecase"
)

type AuthHandler struct {
	customerUC *usecase.CustomerUseCase
}

func NewAuthHandler(customerUC *usecase.CustomerUseCase) *AuthHandler {
	return &AuthHandler{customerUC: customerUC}
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteValidationError(w, "Invalid JSON payload.")
		return
	}

	trimmedName := strings.TrimSpace(req.Name)
	if trimmedName == "" {
		middleware.WriteValidationError(w, "Name is required.")
		return
	}
	if len([]rune(trimmedName)) < 3 {
		middleware.WriteValidationError(w, "Name must be at least 3 characters long.")
		return
	}

	trimmedPassword := strings.TrimSpace(req.Password)
	if trimmedPassword == "" {
		middleware.WriteValidationError(w, "Password is required.")
		return
	}
	if len([]rune(trimmedPassword)) < 3 {
		middleware.WriteValidationError(w, "Password must be at least 3 characters long.")
		return
	}

	res, err := h.customerUC.Register(r.Context(), trimmedName, trimmedPassword)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}

	middleware.WriteJSON(w, http.StatusCreated, res)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteValidationError(w, "Invalid JSON payload.")
		return
	}

	trimmedName := strings.TrimSpace(req.Name)
	if trimmedName == "" {
		middleware.WriteValidationError(w, "Name is required.")
		return
	}

	trimmedPassword := strings.TrimSpace(req.Password)
	if trimmedPassword == "" {
		middleware.WriteValidationError(w, "Password is required.")
		return
	}

	res, err := h.customerUC.Login(r.Context(), trimmedName, trimmedPassword)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}

	middleware.WriteJSON(w, http.StatusOK, res)
}
