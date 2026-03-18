package models

import (
	"database/sql"
	"encoding/json"
	"time"
)

// NullInt64 is a wrapper around sql.NullInt64 that properly serializes to JSON
type NullInt64 struct {
	sql.NullInt64
}

func (n NullInt64) MarshalJSON() ([]byte, error) {
	if n.Valid {
		return json.Marshal(n.Int64)
	}
	return json.Marshal(nil)
}

func (n *NullInt64) UnmarshalJSON(data []byte) error {
	var value *int64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value != nil {
		n.Valid = true
		n.Int64 = *value
	} else {
		n.Valid = false
	}
	return nil
}

// NullString is a wrapper around sql.NullString that properly serializes to JSON
type NullString struct {
	sql.NullString
}

func (n NullString) MarshalJSON() ([]byte, error) {
	if n.Valid {
		return json.Marshal(n.String)
	}
	return json.Marshal(nil)
}

func (n *NullString) UnmarshalJSON(data []byte) error {
	var value *string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value != nil {
		n.Valid = true
		n.String = *value
	} else {
		n.Valid = false
	}
	return nil
}

// NullTime is a wrapper around sql.NullTime that properly serializes to JSON
type NullTime struct {
	sql.NullTime
}

func (n NullTime) MarshalJSON() ([]byte, error) {
	if n.Valid {
		return json.Marshal(n.Time)
	}
	return json.Marshal(nil)
}

func (n *NullTime) UnmarshalJSON(data []byte) error {
	var value *time.Time
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value != nil {
		n.Valid = true
		n.Time = *value
	} else {
		n.Valid = false
	}
	return nil
}

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Account struct {
	ID           int       `json:"id"`
	UserID       int       `json:"user_id"`
	Name         string    `json:"name"`
	Type         string    `json:"type"`
	Balance      float64   `json:"balance"`
	Currency     string    `json:"currency"`
	Color        string    `json:"color"`
	Icon         string    `json:"icon"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Category struct {
	ID          int            `json:"id"`
	UserID      NullInt64      `json:"user_id"`
	ParentID    NullInt64      `json:"parent_id"`
	Name        string         `json:"name"`
	Icon        string         `json:"icon"`
	Color       string         `json:"color"`
	Type        string         `json:"type"`
	IsSystem    bool           `json:"is_system"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Transaction struct {
	ID              int            `json:"id"`
	UserID          int            `json:"user_id"`
	AccountID       int            `json:"account_id"`
	CategoryID      int            `json:"category_id"`
	Type            string         `json:"type"`
	Amount          float64        `json:"amount"`
	Description     string         `json:"description"`
	Notes           NullString     `json:"notes"`
	Date            time.Time      `json:"date"`
	ToAccountID     NullInt64      `json:"to_account_id"`
	Tags            []string       `json:"tags"`
	IsRecurring     bool           `json:"is_recurring"`
	RecurringID     NullInt64      `json:"recurring_id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

type RecurringTransaction struct {
	ID          int            `json:"id"`
	UserID      int            `json:"user_id"`
	AccountID   int            `json:"account_id"`
	CategoryID  int            `json:"category_id"`
	Type        string         `json:"type"`
	Amount      float64        `json:"amount"`
	Description string         `json:"description"`
	Frequency   string         `json:"frequency"`
	StartDate   time.Time      `json:"start_date"`
	EndDate     NullTime       `json:"end_date"`
	NextDate    time.Time      `json:"next_date"`
	IsActive    bool           `json:"is_active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type Budget struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	CategoryID  int       `json:"category_id"`
	Month       time.Time `json:"month"`
	Allocated   float64   `json:"allocated"`
	Spent       float64   `json:"spent"`
	Available   float64   `json:"available"`
	Rollover    float64   `json:"rollover"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Goal struct {
	ID              int            `json:"id"`
	UserID          int            `json:"user_id"`
	Name            string         `json:"name"`
	TargetAmount    float64        `json:"target_amount"`
	CurrentAmount   float64        `json:"current_amount"`
	TargetDate      NullTime       `json:"target_date"`
	MonthlyRequired float64        `json:"monthly_required"`
	Icon            string         `json:"icon"`
	Color           string         `json:"color"`
	IsCompleted     bool           `json:"is_completed"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

type AIInsight struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Severity  string    `json:"severity"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

type ChatMessage struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type TransactionWithDetails struct {
	Transaction
	AccountName  string `json:"account_name"`
	CategoryName string `json:"category_name"`
	CategoryIcon string `json:"category_icon"`
	CategoryColor string `json:"category_color"`
}

type BudgetWithDetails struct {
	Budget
	CategoryName string `json:"category_name"`
	CategoryIcon string `json:"category_icon"`
	CategoryColor string `json:"category_color"`
	ParentCategoryID NullInt64 `json:"parent_category_id"`
}

type DashboardStats struct {
	TotalBalance    float64            `json:"total_balance"`
	MonthlyIncome   float64            `json:"monthly_income"`
	MonthlyExpenses float64            `json:"monthly_expenses"`
	NetSavings      float64            `json:"net_savings"`
	AccountBalances []AccountBalance   `json:"account_balances"`
	CategorySpending []CategorySpending `json:"category_spending"`
	RecentTransactions []TransactionWithDetails `json:"recent_transactions"`
}

type AccountBalance struct {
	AccountID   int     `json:"account_id"`
	AccountName string  `json:"account_name"`
	Balance     float64 `json:"balance"`
	Type        string  `json:"type"`
}

type CategorySpending struct {
	CategoryID    int     `json:"category_id"`
	CategoryName  string  `json:"category_name"`
	CategoryIcon  string  `json:"category_icon"`
	CategoryColor string  `json:"category_color"`
	Total         float64 `json:"total"`
	Percentage    float64 `json:"percentage"`
}
