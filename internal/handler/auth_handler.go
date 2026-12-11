package handler

import (
	"encoding/json"
	"io"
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
	if err := decodeJSON(w, r, &req); err != nil {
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
	if len([]rune(trimmedName)) > 255 {
		middleware.WriteValidationError(w, "Name must not exceed 255 characters.")
		return
	}

	if strings.TrimSpace(req.Password) == "" {
		middleware.WriteValidationError(w, "Password is required.")
		return
	}
	if len([]rune(req.Password)) < 12 {
		middleware.WriteValidationError(w, "Password must be at least 12 characters long.")
		return
	}
	if len([]byte(req.Password)) > 72 {
		middleware.WriteValidationError(w, "Password must not exceed 72 bytes with bcrypt.")
		return
	}

	res, err := h.customerUC.Register(r.Context(), trimmedName, req.Password)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}

	middleware.WriteJSON(w, http.StatusCreated, res)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		middleware.WriteValidationError(w, "Invalid JSON payload.")
		return
	}

	trimmedName := strings.TrimSpace(req.Name)
	if trimmedName == "" {
		middleware.WriteValidationError(w, "Name is required.")
		return
	}

	if strings.TrimSpace(req.Password) == "" {
		middleware.WriteValidationError(w, "Password is required.")
		return
	}

	res, err := h.customerUC.Login(r.Context(), trimmedName, req.Password)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}

	middleware.WriteJSON(w, http.StatusOK, res)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return err
	}
	return nil
}
