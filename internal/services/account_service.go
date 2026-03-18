package services

import (
	"finance-analyzer/internal/database"
	"finance-analyzer/internal/models"
	"fmt"
)

type AccountService struct{}

func NewAccountService() *AccountService {
	return &AccountService{}
}

func (s *AccountService) Create(acc *models.Account) error {
	query := `
		INSERT INTO accounts (user_id, name, type, balance, currency, color, icon, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	err := database.DB.QueryRow(
		query,
		acc.UserID, acc.Name, acc.Type, acc.Balance, acc.Currency,
		acc.Color, acc.Icon, acc.IsActive,
	).Scan(&acc.ID, &acc.CreatedAt, &acc.UpdatedAt)

	if err != nil {
		return fmt.Errorf("error creating account: %w", err)
	}

	return nil
}

func (s *AccountService) GetByID(id, userID int) (*models.Account, error) {
	query := `
		SELECT id, user_id, name, type, balance, currency, color, icon,
			is_active, created_at, updated_at
		FROM accounts
		WHERE id = $1 AND user_id = $2
	`

	var acc models.Account
	err := database.DB.QueryRow(query, id, userID).Scan(
		&acc.ID, &acc.UserID, &acc.Name, &acc.Type, &acc.Balance,
		&acc.Currency, &acc.Color, &acc.Icon, &acc.IsActive,
		&acc.CreatedAt, &acc.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("error getting account: %w", err)
	}

	return &acc, nil
}

func (s *AccountService) GetAll(userID int) ([]models.Account, error) {
	query := `
		SELECT id, user_id, name, type, balance, currency, color, icon,
			is_active, created_at, updated_at
		FROM accounts
		WHERE user_id = $1 AND is_active = true
		ORDER BY created_at ASC
	`

	rows, err := database.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("error getting accounts: %w", err)
	}
	defer rows.Close()

	var accounts []models.Account
	for rows.Next() {
		var acc models.Account
		err := rows.Scan(
			&acc.ID, &acc.UserID, &acc.Name, &acc.Type, &acc.Balance,
			&acc.Currency, &acc.Color, &acc.Icon, &acc.IsActive,
			&acc.CreatedAt, &acc.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning account: %w", err)
		}
		accounts = append(accounts, acc)
	}

	return accounts, nil
}

func (s *AccountService) Update(acc *models.Account) error {
	query := `
		UPDATE accounts
		SET name = $1, type = $2, currency = $3, color = $4, icon = $5,
			is_active = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $7 AND user_id = $8
	`

	_, err := database.DB.Exec(
		query,
		acc.Name, acc.Type, acc.Currency, acc.Color, acc.Icon,
		acc.IsActive, acc.ID, acc.UserID,
	)

	if err != nil {
		return fmt.Errorf("error updating account: %w", err)
	}

	return nil
}

func (s *AccountService) Delete(id, userID int) error {
	query := `UPDATE accounts SET is_active = false WHERE id = $1 AND user_id = $2`
	_, err := database.DB.Exec(query, id, userID)
	if err != nil {
		return fmt.Errorf("error deleting account: %w", err)
	}

	return nil
}

func (s *AccountService) GetTotalBalance(userID int) (float64, error) {
	query := `SELECT COALESCE(SUM(balance), 0) FROM accounts WHERE user_id = $1 AND is_active = true`

	var total float64
	err := database.DB.QueryRow(query, userID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("error getting total balance: %w", err)
	}

	return total, nil
}
