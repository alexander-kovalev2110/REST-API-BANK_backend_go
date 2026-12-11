package handler

import (
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/alexander-kovalev2110/REST-API-BANK_backend_go/internal/domain"
	"github.com/alexander-kovalev2110/REST-API-BANK_backend_go/internal/middleware"
	"github.com/alexander-kovalev2110/REST-API-BANK_backend_go/internal/usecase"
	"github.com/go-chi/chi/v5"
)

type TransactionHandler struct {
	transactionUC *usecase.TransactionUseCase
}

func NewTransactionHandler(transactionUC *usecase.TransactionUseCase) *TransactionHandler {
	return &TransactionHandler{transactionUC: transactionUC}
}

type AmountTransactionRequest struct {
	Amount *float64 `json:"amount"`
}

func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	customerID, ok := middleware.GetCustomerID(r.Context())
	if !ok {
		middleware.WriteJSON(w, http.StatusUnauthorized, middleware.ErrorResponse{Error: "Unauthorized"})
		return
	}

	var req AmountTransactionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		middleware.WriteValidationError(w, "Amount must be a numeric.")
		return
	}

	if req.Amount == nil {
		middleware.WriteValidationError(w, "Amount is required.")
		return
	}

	if *req.Amount <= 0 {
		middleware.WriteValidationError(w, "Amount must be greater than zero.")
		return
	}
	if *req.Amount > 999999999999.99 || math.Abs(*req.Amount-math.Round(*req.Amount*100)/100) > 0.00000001 {
		middleware.WriteValidationError(w, "Amount must be at most 999999999999.99 with no more than two decimal places.")
		return
	}

	res, err := h.transactionUC.Create(r.Context(), customerID, *req.Amount)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}

	middleware.WriteJSON(w, http.StatusCreated, res)
}

func (h *TransactionHandler) GetList(w http.ResponseWriter, r *http.Request) {
	customerID, ok := middleware.GetCustomerID(r.Context())
	if !ok {
		middleware.WriteJSON(w, http.StatusUnauthorized, middleware.ErrorResponse{Error: "Unauthorized"})
		return
	}

	query := r.URL.Query()
	filter := domain.TransactionFilter{
		CustomerID: customerID,
		Page:       1,
		Limit:      10,
	}

	if p := query.Get("page"); p != "" {
		page, err := strconv.Atoi(p)
		if err != nil || page < 1 || page > 100000 {
			middleware.WriteValidationError(w, "Page must be a positive integer.")
			return
		}
		filter.Page = page
	}

	if l := query.Get("limit"); l != "" {
		limit, err := strconv.Atoi(l)
		if err != nil || limit < 1 || limit > 100 {
			middleware.WriteValidationError(w, "Limit must be between 1 and 100.")
			return
		}
		filter.Limit = limit
	}

	if a := query.Get("amount"); a != "" {
		amount, err := strconv.ParseFloat(a, 64)
		if err != nil || amount <= 0 {
			middleware.WriteValidationError(w, "Amount must be a positive number.")
			return
		}
		if amount > 999999999999.99 || math.Abs(amount-math.Round(amount*100)/100) > 0.00000001 {
			middleware.WriteValidationError(w, "Amount must be at most 999999999999.99 with no more than two decimal places.")
			return
		}
		filter.Amount = &amount
	}

	if d := query.Get("date"); d != "" {
		parsedDate, err := time.Parse("2006-01-02", d)
		if err != nil {
			middleware.WriteValidationError(w, "Date must use YYYY-MM-DD format.")
			return
		}
		filter.Date = &parsedDate
	}

	res, err := h.transactionUC.GetList(r.Context(), filter)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}

	middleware.WriteJSON(w, http.StatusOK, res)
}

func (h *TransactionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	customerID, ok := middleware.GetCustomerID(r.Context())
	if !ok {
		middleware.WriteJSON(w, http.StatusUnauthorized, middleware.ErrorResponse{Error: "Unauthorized"})
		return
	}

	transactionIDParam := chi.URLParam(r, "transactionId")
	transactionID, err := strconv.ParseInt(transactionIDParam, 10, 64)
	if err != nil {
		middleware.WriteValidationError(w, "Invalid transaction ID.")
		return
	}

	res, err := h.transactionUC.GetByID(r.Context(), customerID, transactionID)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}

	middleware.WriteJSON(w, http.StatusOK, res)
}

func (h *TransactionHandler) Update(w http.ResponseWriter, r *http.Request) {
	customerID, ok := middleware.GetCustomerID(r.Context())
	if !ok {
		middleware.WriteJSON(w, http.StatusUnauthorized, middleware.ErrorResponse{Error: "Unauthorized"})
		return
	}

	transactionIDParam := chi.URLParam(r, "transactionId")
	transactionID, err := strconv.ParseInt(transactionIDParam, 10, 64)
	if err != nil {
		middleware.WriteValidationError(w, "Invalid transaction ID.")
		return
	}

	var req AmountTransactionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		middleware.WriteValidationError(w, "Amount must be a numeric.")
		return
	}

	if req.Amount == nil {
		middleware.WriteValidationError(w, "Amount is required.")
		return
	}

	if *req.Amount <= 0 {
		middleware.WriteValidationError(w, "Amount must be greater than zero.")
		return
	}
	if *req.Amount > 999999999999.99 || math.Abs(*req.Amount-math.Round(*req.Amount*100)/100) > 0.00000001 {
		middleware.WriteValidationError(w, "Amount must be at most 999999999999.99 with no more than two decimal places.")
		return
	}

	res, err := h.transactionUC.Update(r.Context(), customerID, transactionID, *req.Amount)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}

	middleware.WriteJSON(w, http.StatusOK, res)
}

func (h *TransactionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	customerID, ok := middleware.GetCustomerID(r.Context())
	if !ok {
		middleware.WriteJSON(w, http.StatusUnauthorized, middleware.ErrorResponse{Error: "Unauthorized"})
		return
	}

	transactionIDParam := chi.URLParam(r, "transactionId")
	transactionID, err := strconv.ParseInt(transactionIDParam, 10, 64)
	if err != nil {
		middleware.WriteValidationError(w, "Invalid transaction ID.")
		return
	}

	if err := h.transactionUC.Delete(r.Context(), customerID, transactionID); err != nil {
		middleware.WriteError(w, err)
		return
	}

	middleware.WriteJSON(w, http.StatusOK, &domain.TransactionListView{
		Transactions: []domain.TransactionView{},
		Total:        0,
	})
}
