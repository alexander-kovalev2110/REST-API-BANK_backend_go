package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexander-kovalev2110/REST-API-BANK_backend_go/internal/domain"
	"github.com/alexander-kovalev2110/REST-API-BANK_backend_go/internal/handler"
	"github.com/alexander-kovalev2110/REST-API-BANK_backend_go/internal/middleware"
	"github.com/alexander-kovalev2110/REST-API-BANK_backend_go/internal/usecase"
	"github.com/go-chi/chi/v5"
)

type mockCustomerRepo struct{}

func (m *mockCustomerRepo) FindByName(ctx context.Context, name string) (*domain.Customer, error) {
	return nil, nil
}
func (m *mockCustomerRepo) FindByID(ctx context.Context, id int64) (*domain.Customer, error) {
	return nil, nil
}
func (m *mockCustomerRepo) Create(ctx context.Context, customer *domain.Customer) error {
	return nil
}

type mockTxRepo struct{}

func (m *mockTxRepo) Create(ctx context.Context, transaction *domain.Transaction) error {
	return nil
}
func (m *mockTxRepo) GetByID(ctx context.Context, id int64) (*domain.Transaction, error) {
	return nil, nil
}
func (m *mockTxRepo) GetList(ctx context.Context, filter domain.TransactionFilter) ([]domain.Transaction, int, error) {
	return nil, 0, nil
}
func (m *mockTxRepo) Update(ctx context.Context, customerID int64, transaction *domain.Transaction) error {
	return nil
}
func (m *mockTxRepo) Delete(ctx context.Context, customerID int64, id int64) error {
	return nil
}

func checkErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, expectedStatus int, expectedError string) {
	t.Helper()
	if rec.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d. Body: %s", expectedStatus, rec.Code, rec.Body.String())
	}

	var res map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}

	if res["error"] != expectedError {
		t.Fatalf("expected error '%s', got '%v'", expectedError, res["error"])
	}
}

func TestAuthValidation_Register(t *testing.T) {
	custUC := usecase.NewCustomerUseCase(&mockCustomerRepo{}, "secret")
	h := handler.NewAuthHandler(custUC)

	tests := []struct {
		name          string
		payload       string
		expectedError string
	}{
		{
			name:          "missing name",
			payload:       `{"name":"","password":"password123"}`,
			expectedError: "Name is required.",
		},
		{
			name:          "short name",
			payload:       `{"name":"ab","password":"password123"}`,
			expectedError: "Name must be at least 3 characters long.",
		},
		{
			name:          "missing password",
			payload:       `{"name":"john_doe","password":""}`,
			expectedError: "Password is required.",
		},
		{
			name:          "short password",
			payload:       `{"name":"john_doe","password":"12"}`,
			expectedError: "Password must be at least 12 characters long.",
		},
		{
			name:          "invalid json",
			payload:       `{not-valid-json`,
			expectedError: "Invalid JSON payload.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/customers/register", bytes.NewBufferString(tt.payload))
			rec := httptest.NewRecorder()
			h.Register(rec, req)

			checkErrorResponse(t, rec, http.StatusBadRequest, tt.expectedError)
		})
	}
}

func TestAuthValidation_Login(t *testing.T) {
	custUC := usecase.NewCustomerUseCase(&mockCustomerRepo{}, "secret")
	h := handler.NewAuthHandler(custUC)

	tests := []struct {
		name          string
		payload       string
		expectedError string
	}{
		{
			name:          "missing name",
			payload:       `{"name":"","password":"password123"}`,
			expectedError: "Name is required.",
		},
		{
			name:          "missing password",
			payload:       `{"name":"john_doe","password":""}`,
			expectedError: "Password is required.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/customers/login", bytes.NewBufferString(tt.payload))
			rec := httptest.NewRecorder()
			h.Login(rec, req)

			checkErrorResponse(t, rec, http.StatusBadRequest, tt.expectedError)
		})
	}
}

func TestTransactionValidation_CreateAndUpdate(t *testing.T) {
	txUC := usecase.NewTransactionUseCase(&mockTxRepo{})
	h := handler.NewTransactionHandler(txUC)

	tests := []struct {
		name          string
		payload       string
		expectedError string
	}{
		{
			name:          "non numeric amount",
			payload:       `{"amount":"not-a-number"}`,
			expectedError: "Amount must be a numeric.",
		},
		{
			name:          "missing amount",
			payload:       `{}`,
			expectedError: "Amount is required.",
		},
		{
			name:          "zero amount",
			payload:       `{"amount":0}`,
			expectedError: "Amount must be greater than zero.",
		},
		{
			name:          "negative amount",
			payload:       `{"amount":-50}`,
			expectedError: "Amount must be greater than zero.",
		},
	}

	for _, tt := range tests {
		t.Run("Create - "+tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString(tt.payload))
			ctx := context.WithValue(req.Context(), middleware.CustomerIDKey, int64(1))
			req = req.WithContext(ctx)

			rec := httptest.NewRecorder()
			h.Create(rec, req)

			checkErrorResponse(t, rec, http.StatusBadRequest, tt.expectedError)
		})
	}

	// Test invalid transactionId parameter with Chi context
	t.Run("Invalid transactionId param", func(t *testing.T) {
		r := chi.NewRouter()
		r.Get("/transactions/{transactionId}", func(w http.ResponseWriter, req *http.Request) {
			ctx := context.WithValue(req.Context(), middleware.CustomerIDKey, int64(1))
			h.GetByID(w, req.WithContext(ctx))
		})

		req := httptest.NewRequest(http.MethodGet, "/transactions/abc", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		checkErrorResponse(t, rec, http.StatusBadRequest, "Invalid transaction ID.")
	})
}
