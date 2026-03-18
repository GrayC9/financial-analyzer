package services

import (
	"finance-analyzer/internal/database"
	"finance-analyzer/internal/models"
	"fmt"
	"time"
)

type BudgetService struct{}

func NewBudgetService() *BudgetService {
	return &BudgetService{}
}

func (s *BudgetService) CreateOrUpdate(budget *models.Budget) error {
	budget.Available = budget.Allocated + budget.Rollover - budget.Spent

	query := `
		INSERT INTO budgets (user_id, category_id, month, allocated, spent, available, rollover)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, category_id, month)
		DO UPDATE SET
			allocated = EXCLUDED.allocated,
			available = EXCLUDED.available,
			rollover = EXCLUDED.rollover,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, created_at, updated_at
	`

	err := database.DB.QueryRow(
		query,
		budget.UserID, budget.CategoryID, budget.Month, budget.Allocated,
		budget.Spent, budget.Available, budget.Rollover,
	).Scan(&budget.ID, &budget.CreatedAt, &budget.UpdatedAt)

	if err != nil {
		return fmt.Errorf("error creating/updating budget: %w", err)
	}

	return nil
}

func (s *BudgetService) GetByMonth(userID int, month time.Time) ([]models.BudgetWithDetails, error) {
	query := `
		SELECT b.id, b.user_id, b.category_id, b.month, b.allocated, b.spent,
			b.available, b.rollover, b.created_at, b.updated_at,
			c.name as category_name, c.icon as category_icon,
			c.color as category_color, c.parent_id as parent_category_id
		FROM budgets b
		JOIN categories c ON b.category_id = c.id
		WHERE b.user_id = $1 AND b.month = $2
		ORDER BY c.type DESC, c.name ASC
	`

	rows, err := database.DB.Query(query, userID, month)
	if err != nil {
		return nil, fmt.Errorf("error getting budgets: %w", err)
	}
	defer rows.Close()

	var budgets []models.BudgetWithDetails
	for rows.Next() {
		var b models.BudgetWithDetails
		err := rows.Scan(
			&b.ID, &b.UserID, &b.CategoryID, &b.Month, &b.Allocated, &b.Spent,
			&b.Available, &b.Rollover, &b.CreatedAt, &b.UpdatedAt,
			&b.CategoryName, &b.CategoryIcon, &b.CategoryColor, &b.ParentCategoryID,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning budget: %w", err)
		}
		budgets = append(budgets, b)
	}

	return budgets, nil
}

func (s *BudgetService) UpdateSpent(userID, categoryID int, month time.Time) error {
	startOfMonth := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, month.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0).Add(-time.Second)

	query := `
		SELECT COALESCE(SUM(amount), 0)
		FROM transactions
		WHERE user_id = $1 AND category_id = $2 AND type = 'expense'
			AND date >= $3 AND date <= $4
	`

	var spent float64
	err := database.DB.QueryRow(query, userID, categoryID, startOfMonth, endOfMonth).Scan(&spent)
	if err != nil {
		return fmt.Errorf("error calculating spent amount: %w", err)
	}

	updateQuery := `
		UPDATE budgets
		SET spent = $1, available = allocated + rollover - $1, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2 AND category_id = $3 AND month = $4
	`

	_, err = database.DB.Exec(updateQuery, spent, userID, categoryID, startOfMonth)
	if err != nil {
		return fmt.Errorf("error updating budget spent: %w", err)
	}

	return nil
}

func (s *BudgetService) GetToBeBudgeted(userID int, month time.Time) (float64, error) {
	startOfMonth := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, month.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0).Add(-time.Second)

	incomeQuery := `
		SELECT COALESCE(SUM(amount), 0)
		FROM transactions
		WHERE user_id = $1 AND type = 'income'
			AND date >= $2 AND date <= $3
	`

	var income float64
	err := database.DB.QueryRow(incomeQuery, userID, startOfMonth, endOfMonth).Scan(&income)
	if err != nil {
		return 0, fmt.Errorf("error calculating income: %w", err)
	}

	allocatedQuery := `
		SELECT COALESCE(SUM(allocated), 0)
		FROM budgets
		WHERE user_id = $1 AND month = $2
	`

	var allocated float64
	err = database.DB.QueryRow(allocatedQuery, userID, startOfMonth).Scan(&allocated)
	if err != nil {
		return 0, fmt.Errorf("error calculating allocated: %w", err)
	}

	return income - allocated, nil
}

func (s *BudgetService) MoveMoney(userID, fromCategoryID, toCategoryID int, amount float64, month time.Time) error {
	tx, err := database.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		UPDATE budgets
		SET allocated = allocated - $1, available = available - $1
		WHERE user_id = $2 AND category_id = $3 AND month = $4
	`, amount, userID, fromCategoryID, month)
	if err != nil {
		return fmt.Errorf("error reducing source budget: %w", err)
	}

	_, err = tx.Exec(`
		UPDATE budgets
		SET allocated = allocated + $1, available = available + $1
		WHERE user_id = $2 AND category_id = $3 AND month = $4
	`, amount, userID, toCategoryID, month)
	if err != nil {
		return fmt.Errorf("error increasing destination budget: %w", err)
	}

	return tx.Commit()
}

func (s *BudgetService) CarryOverUnspent(userID int, currentMonth time.Time) error {
	nextMonth := currentMonth.AddDate(0, 1, 0)

	query := `
		INSERT INTO budgets (user_id, category_id, month, allocated, spent, available, rollover)
		SELECT user_id, category_id, $1, 0, 0, available, available
		FROM budgets
		WHERE user_id = $2 AND month = $3 AND available > 0
		ON CONFLICT (user_id, category_id, month)
		DO UPDATE SET rollover = EXCLUDED.rollover, available = budgets.allocated + EXCLUDED.rollover
	`

	_, err := database.DB.Exec(query, nextMonth, userID, currentMonth)
	if err != nil {
		return fmt.Errorf("error carrying over budget: %w", err)
	}

	return nil
}
