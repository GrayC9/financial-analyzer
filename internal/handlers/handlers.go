package handlers

import (
	"encoding/json"
	"finance-analyzer/internal/ai"
	"finance-analyzer/internal/database"
	"finance-analyzer/internal/models"
	"finance-analyzer/internal/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type Handler struct {
	transactionService *services.TransactionService
	accountService     *services.AccountService
	categoryService    *services.CategoryService
	budgetService      *services.BudgetService
	dashboardService   *services.DashboardService
	aiService          *ai.AIService
}

func NewHandler() *Handler {
	return &Handler{
		transactionService: services.NewTransactionService(),
		accountService:     services.NewAccountService(),
		categoryService:    services.NewCategoryService(),
		budgetService:      services.NewBudgetService(),
		dashboardService:   services.NewDashboardService(),
		aiService:          ai.NewAIService(),
	}
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

const demoUserID = 1

func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := h.dashboardService.GetStats(demoUserID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, stats)
}

func (h *Handler) GetSpendingTrend(w http.ResponseWriter, r *http.Request) {
	monthsStr := r.URL.Query().Get("months")
	months := 6
	if monthsStr != "" {
		if m, err := strconv.Atoi(monthsStr); err == nil {
			months = m
		}
	}

	trend, err := h.dashboardService.GetSpendingTrend(demoUserID, months)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, trend)
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var tx models.Transaction
	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	tx.UserID = demoUserID
	if err := h.transactionService.Create(&tx); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if tx.Type == "expense" {
		h.budgetService.UpdateSpent(tx.UserID, tx.CategoryID, tx.Date)
	}

	respondJSON(w, http.StatusCreated, tx)
}

func (h *Handler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 50
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	transactions, err := h.transactionService.GetAll(demoUserID, limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, transactions)
}

func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid transaction ID")
		return
	}

	transaction, err := h.transactionService.GetByID(id, demoUserID)
	if err != nil {
		respondError(w, http.StatusNotFound, "Transaction not found")
		return
	}

	respondJSON(w, http.StatusOK, transaction)
}

func (h *Handler) UpdateTransaction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid transaction ID")
		return
	}

	var tx models.Transaction
	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	tx.ID = id
	tx.UserID = demoUserID

	if err := h.transactionService.Update(&tx); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if tx.Type == "expense" {
		h.budgetService.UpdateSpent(tx.UserID, tx.CategoryID, tx.Date)
	}

	respondJSON(w, http.StatusOK, tx)
}

func (h *Handler) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid transaction ID")
		return
	}

	if err := h.transactionService.Delete(id, demoUserID); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Transaction deleted"})
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var acc models.Account
	if err := json.NewDecoder(r.Body).Decode(&acc); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	acc.UserID = demoUserID
	if err := h.accountService.Create(&acc); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, acc)
}

func (h *Handler) GetAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.accountService.GetAll(demoUserID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, accounts)
}

func (h *Handler) UpdateAccount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid account ID")
		return
	}

	var acc models.Account
	if err := json.NewDecoder(r.Body).Decode(&acc); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	acc.ID = id
	acc.UserID = demoUserID

	if err := h.accountService.Update(&acc); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, acc)
}

func (h *Handler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid account ID")
		return
	}

	if err := h.accountService.Delete(id, demoUserID); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Account deleted"})
}

func (h *Handler) GetCategories(w http.ResponseWriter, r *http.Request) {
	catType := r.URL.Query().Get("type")

	var categories []models.Category
	var err error

	if catType != "" {
		categories, err = h.categoryService.GetByType(demoUserID, catType)
	} else {
		categories, err = h.categoryService.GetAll(demoUserID)
	}

	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, categories)
}

func (h *Handler) GetBudgets(w http.ResponseWriter, r *http.Request) {
	monthStr := r.URL.Query().Get("month")
	var month time.Time
	var err error

	if monthStr != "" {
		month, err = time.Parse("2006-01", monthStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "Invalid month format (use YYYY-MM)")
			return
		}
	} else {
		now := time.Now()
		month = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}

	budgets, err := h.budgetService.GetByMonth(demoUserID, month)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, budgets)
}

func (h *Handler) CreateOrUpdateBudget(w http.ResponseWriter, r *http.Request) {
	var budget models.Budget
	if err := json.NewDecoder(r.Body).Decode(&budget); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	budget.UserID = demoUserID
	if err := h.budgetService.CreateOrUpdate(&budget); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, budget)
}

func (h *Handler) GetToBeBudgeted(w http.ResponseWriter, r *http.Request) {
	monthStr := r.URL.Query().Get("month")
	var month time.Time
	var err error

	if monthStr != "" {
		month, err = time.Parse("2006-01", monthStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "Invalid month format")
			return
		}
	} else {
		now := time.Now()
		month = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}

	amount, err := h.budgetService.GetToBeBudgeted(demoUserID, month)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]float64{"to_be_budgeted": amount})
}

func (h *Handler) ChatWithAI(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Message string `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	response, err := h.aiService.Chat(demoUserID, req.Message)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"response": response})
}

func (h *Handler) GenerateInsights(w http.ResponseWriter, r *http.Request) {
	insight, err := h.aiService.AnalyzeSpending(demoUserID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, insight)
}

func (h *Handler) GetInsights(w http.ResponseWriter, r *http.Request) {
	insights, err := h.aiService.GetInsights(demoUserID, 10)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, insights)
}

func (h *Handler) ServeDashboard(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/templates/dashboard.html")
}

func (h *Handler) ServeTransactions(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/templates/transactions.html")
}

func (h *Handler) ServeBudget(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/templates/budget.html")
}

func (h *Handler) ServeAI(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/templates/ai.html")
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var cat models.Category
	if err := json.NewDecoder(r.Body).Decode(&cat); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	cat.UserID.Int64 = int64(demoUserID)
	cat.UserID.Valid = true
	cat.IsSystem = false

	query := `
		INSERT INTO categories (user_id, name, icon, color, type, is_system)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	err := database.DB.QueryRow(query, cat.UserID.Int64, cat.Name, cat.Icon, cat.Color, cat.Type, cat.IsSystem).
		Scan(&cat.ID, &cat.CreatedAt)

	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, cat)
}
