package services

import (
	"finance-analyzer/internal/database"
	"finance-analyzer/internal/models"
	"fmt"
	"time"

	"github.com/lib/pq"
)

type TransactionService struct{}

func NewTransactionService() *TransactionService {
	return &TransactionService{}
}

func (s *TransactionService) Create(tx *models.Transaction) error {
	query := `
		INSERT INTO transactions (user_id, account_id, category_id, type, amount, description,
			notes, date, to_account_id, tags, is_recurring, recurring_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at
	`

	err := database.DB.QueryRow(
		query,
		tx.UserID, tx.AccountID, tx.CategoryID, tx.Type, tx.Amount,
		tx.Description, tx.Notes, tx.Date, tx.ToAccountID,
		pq.Array(tx.Tags), tx.IsRecurring, tx.RecurringID,
	).Scan(&tx.ID, &tx.CreatedAt, &tx.UpdatedAt)

	if err != nil {
		return fmt.Errorf("error creating transaction: %w", err)
	}

	return s.updateAccountBalance(tx)
}

func (s *TransactionService) GetByID(id, userID int) (*models.TransactionWithDetails, error) {
	query := `
		SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount,
			t.description, t.notes, t.date, t.to_account_id, t.tags,
			t.is_recurring, t.recurring_id, t.created_at, t.updated_at,
			a.name as account_name, c.name as category_name, c.icon as category_icon,
			c.color as category_color
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id
		JOIN categories c ON t.category_id = c.id
		WHERE t.id = $1 AND t.user_id = $2
	`

	var tx models.TransactionWithDetails
	var tags pq.StringArray

	err := database.DB.QueryRow(query, id, userID).Scan(
		&tx.ID, &tx.UserID, &tx.AccountID, &tx.CategoryID, &tx.Type, &tx.Amount,
		&tx.Description, &tx.Notes, &tx.Date, &tx.ToAccountID, &tags,
		&tx.IsRecurring, &tx.RecurringID, &tx.CreatedAt, &tx.UpdatedAt,
		&tx.AccountName, &tx.CategoryName, &tx.CategoryIcon, &tx.CategoryColor,
	)

	if err != nil {
		return nil, fmt.Errorf("error getting transaction: %w", err)
	}

	tx.Tags = tags
	return &tx, nil
}

func (s *TransactionService) GetAll(userID int, limit, offset int) ([]models.TransactionWithDetails, error) {
	query := `
		SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount,
			t.description, t.notes, t.date, t.to_account_id, t.tags,
			t.is_recurring, t.recurring_id, t.created_at, t.updated_at,
			a.name as account_name, c.name as category_name, c.icon as category_icon,
			c.color as category_color
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id
		JOIN categories c ON t.category_id = c.id
		WHERE t.user_id = $1
		ORDER BY t.date DESC, t.id DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := database.DB.Query(query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("error getting transactions: %w", err)
	}
	defer rows.Close()

	var transactions []models.TransactionWithDetails
	for rows.Next() {
		var tx models.TransactionWithDetails
		var tags pq.StringArray

		err := rows.Scan(
			&tx.ID, &tx.UserID, &tx.AccountID, &tx.CategoryID, &tx.Type, &tx.Amount,
			&tx.Description, &tx.Notes, &tx.Date, &tx.ToAccountID, &tags,
			&tx.IsRecurring, &tx.RecurringID, &tx.CreatedAt, &tx.UpdatedAt,
			&tx.AccountName, &tx.CategoryName, &tx.CategoryIcon, &tx.CategoryColor,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning transaction: %w", err)
		}

		tx.Tags = tags
		transactions = append(transactions, tx)
	}

	return transactions, nil
}

func (s *TransactionService) GetByDateRange(userID int, startDate, endDate time.Time) ([]models.TransactionWithDetails, error) {
	query := `
		SELECT t.id, t.user_id, t.account_id, t.category_id, t.type, t.amount,
			t.description, t.notes, t.date, t.to_account_id, t.tags,
			t.is_recurring, t.recurring_id, t.created_at, t.updated_at,
			a.name as account_name, c.name as category_name, c.icon as category_icon,
			c.color as category_color
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id
		JOIN categories c ON t.category_id = c.id
		WHERE t.user_id = $1 AND t.date >= $2 AND t.date <= $3
		ORDER BY t.date DESC, t.id DESC
	`

	rows, err := database.DB.Query(query, userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("error getting transactions by date range: %w", err)
	}
	defer rows.Close()

	var transactions []models.TransactionWithDetails
	for rows.Next() {
		var tx models.TransactionWithDetails
		var tags pq.StringArray

		err := rows.Scan(
			&tx.ID, &tx.UserID, &tx.AccountID, &tx.CategoryID, &tx.Type, &tx.Amount,
			&tx.Description, &tx.Notes, &tx.Date, &tx.ToAccountID, &tags,
			&tx.IsRecurring, &tx.RecurringID, &tx.CreatedAt, &tx.UpdatedAt,
			&tx.AccountName, &tx.CategoryName, &tx.CategoryIcon, &tx.CategoryColor,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning transaction: %w", err)
		}

		tx.Tags = tags
		transactions = append(transactions, tx)
	}

	return transactions, nil
}

func (s *TransactionService) Update(tx *models.Transaction) error {
	oldTx, err := s.GetByID(tx.ID, tx.UserID)
	if err != nil {
		return err
	}

	if err := s.reverseAccountBalance(&oldTx.Transaction); err != nil {
		return err
	}

	query := `
		UPDATE transactions
		SET account_id = $1, category_id = $2, type = $3, amount = $4,
			description = $5, notes = $6, date = $7, to_account_id = $8,
			tags = $9, updated_at = CURRENT_TIMESTAMP
		WHERE id = $10 AND user_id = $11
	`

	_, err = database.DB.Exec(
		query,
		tx.AccountID, tx.CategoryID, tx.Type, tx.Amount, tx.Description,
		tx.Notes, tx.Date, tx.ToAccountID, pq.Array(tx.Tags), tx.ID, tx.UserID,
	)

	if err != nil {
		return fmt.Errorf("error updating transaction: %w", err)
	}

	return s.updateAccountBalance(tx)
}

func (s *TransactionService) Delete(id, userID int) error {
	tx, err := s.GetByID(id, userID)
	if err != nil {
		return err
	}

	if err := s.reverseAccountBalance(&tx.Transaction); err != nil {
		return err
	}

	query := `DELETE FROM transactions WHERE id = $1 AND user_id = $2`
	_, err = database.DB.Exec(query, id, userID)
	if err != nil {
		return fmt.Errorf("error deleting transaction: %w", err)
	}

	return nil
}

func (s *TransactionService) updateAccountBalance(tx *models.Transaction) error {
	var query string

	switch tx.Type {
	case "income":
		query = `UPDATE accounts SET balance = balance + $1 WHERE id = $2`
		_, err := database.DB.Exec(query, tx.Amount, tx.AccountID)
		return err

	case "expense":
		query = `UPDATE accounts SET balance = balance - $1 WHERE id = $2`
		_, err := database.DB.Exec(query, tx.Amount, tx.AccountID)
		return err

	case "transfer":
		query = `UPDATE accounts SET balance = balance - $1 WHERE id = $2`
		if _, err := database.DB.Exec(query, tx.Amount, tx.AccountID); err != nil {
			return err
		}

		if tx.ToAccountID.Valid {
			query = `UPDATE accounts SET balance = balance + $1 WHERE id = $2`
			_, err := database.DB.Exec(query, tx.Amount, tx.ToAccountID.Int64)
			return err
		}
	}

	return nil
}

func (s *TransactionService) reverseAccountBalance(tx *models.Transaction) error {
	var query string

	switch tx.Type {
	case "income":
		query = `UPDATE accounts SET balance = balance - $1 WHERE id = $2`
		_, err := database.DB.Exec(query, tx.Amount, tx.AccountID)
		return err

	case "expense":
		query = `UPDATE accounts SET balance = balance + $1 WHERE id = $2`
		_, err := database.DB.Exec(query, tx.Amount, tx.AccountID)
		return err

	case "transfer":
		query = `UPDATE accounts SET balance = balance + $1 WHERE id = $2`
		if _, err := database.DB.Exec(query, tx.Amount, tx.AccountID); err != nil {
			return err
		}

		if tx.ToAccountID.Valid {
			query = `UPDATE accounts SET balance = balance - $1 WHERE id = $2`
			_, err := database.DB.Exec(query, tx.Amount, tx.ToAccountID.Int64)
			return err
		}
	}

	return nil
}
