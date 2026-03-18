package services

import (
	"finance-analyzer/internal/database"
	"finance-analyzer/internal/models"
	"fmt"
	"time"
)

type DashboardService struct {
	accountService     *AccountService
	transactionService *TransactionService
}

func NewDashboardService() *DashboardService {
	return &DashboardService{
		accountService:     NewAccountService(),
		transactionService: NewTransactionService(),
	}
}

func (s *DashboardService) GetStats(userID int) (*models.DashboardStats, error) {
	stats := &models.DashboardStats{}

	totalBalance, err := s.accountService.GetTotalBalance(userID)
	if err != nil {
		return nil, err
	}
	stats.TotalBalance = totalBalance

	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0).Add(-time.Second)

	incomeQuery := `
		SELECT COALESCE(SUM(amount), 0)
		FROM transactions
		WHERE user_id = $1 AND type = 'income'
			AND date >= $2 AND date <= $3
	`
	err = database.DB.QueryRow(incomeQuery, userID, startOfMonth, endOfMonth).Scan(&stats.MonthlyIncome)
	if err != nil {
		return nil, fmt.Errorf("error getting monthly income: %w", err)
	}

	expenseQuery := `
		SELECT COALESCE(SUM(amount), 0)
		FROM transactions
		WHERE user_id = $1 AND type = 'expense'
			AND date >= $2 AND date <= $3
	`
	err = database.DB.QueryRow(expenseQuery, userID, startOfMonth, endOfMonth).Scan(&stats.MonthlyExpenses)
	if err != nil {
		return nil, fmt.Errorf("error getting monthly expenses: %w", err)
	}

	stats.NetSavings = stats.MonthlyIncome - stats.MonthlyExpenses

	accounts, err := s.accountService.GetAll(userID)
	if err != nil {
		return nil, err
	}

	for _, acc := range accounts {
		stats.AccountBalances = append(stats.AccountBalances, models.AccountBalance{
			AccountID:   acc.ID,
			AccountName: acc.Name,
			Balance:     acc.Balance,
			Type:        acc.Type,
		})
	}

	categoryQuery := `
		SELECT c.id, c.name, c.icon, c.color, COALESCE(SUM(t.amount), 0) as total
		FROM categories c
		LEFT JOIN transactions t ON c.id = t.category_id
			AND t.user_id = $1 AND t.type = 'expense'
			AND t.date >= $2 AND t.date <= $3
		WHERE (c.is_system = true OR c.user_id = $1) AND c.type = 'expense'
		GROUP BY c.id, c.name, c.icon, c.color
		HAVING SUM(t.amount) > 0
		ORDER BY total DESC
		LIMIT 10
	`

	rows, err := database.DB.Query(categoryQuery, userID, startOfMonth, endOfMonth)
	if err != nil {
		return nil, fmt.Errorf("error getting category spending: %w", err)
	}
	defer rows.Close()

	var totalSpending float64
	var categorySpending []models.CategorySpending

	for rows.Next() {
		var cs models.CategorySpending
		err := rows.Scan(&cs.CategoryID, &cs.CategoryName, &cs.CategoryIcon, &cs.CategoryColor, &cs.Total)
		if err != nil {
			return nil, fmt.Errorf("error scanning category spending: %w", err)
		}
		categorySpending = append(categorySpending, cs)
		totalSpending += cs.Total
	}

	for i := range categorySpending {
		if totalSpending > 0 {
			categorySpending[i].Percentage = (categorySpending[i].Total / totalSpending) * 100
		}
	}

	stats.CategorySpending = categorySpending

	recentTransactions, err := s.transactionService.GetAll(userID, 10, 0)
	if err != nil {
		return nil, err
	}
	stats.RecentTransactions = recentTransactions

	return stats, nil
}

func (s *DashboardService) GetSpendingTrend(userID int, months int) ([]map[string]interface{}, error) {
	query := `
		SELECT
			DATE_TRUNC('month', date) as month,
			SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END) as income,
			SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END) as expense
		FROM transactions
		WHERE user_id = $1 AND date >= NOW() - INTERVAL '1 month' * $2
		GROUP BY DATE_TRUNC('month', date)
		ORDER BY month ASC
	`

	rows, err := database.DB.Query(query, userID, months)
	if err != nil {
		return nil, fmt.Errorf("error getting spending trend: %w", err)
	}
	defer rows.Close()

	var trend []map[string]interface{}
	for rows.Next() {
		var month time.Time
		var income, expense float64

		err := rows.Scan(&month, &income, &expense)
		if err != nil {
			return nil, fmt.Errorf("error scanning trend: %w", err)
		}

		trend = append(trend, map[string]interface{}{
			"month":   month.Format("Jan 2006"),
			"income":  income,
			"expense": expense,
			"net":     income - expense,
		})
	}

	return trend, nil
}
