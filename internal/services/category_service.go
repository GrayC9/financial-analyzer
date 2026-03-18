package services

import (
	"finance-analyzer/internal/database"
	"finance-analyzer/internal/models"
	"fmt"
)

type CategoryService struct{}

func NewCategoryService() *CategoryService {
	return &CategoryService{}
}

func (s *CategoryService) Create(cat *models.Category) error {
	query := `
		INSERT INTO categories (user_id, parent_id, name, icon, color, type, is_system)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	err := database.DB.QueryRow(
		query,
		cat.UserID, cat.ParentID, cat.Name, cat.Icon, cat.Color, cat.Type, cat.IsSystem,
	).Scan(&cat.ID, &cat.CreatedAt)

	if err != nil {
		return fmt.Errorf("error creating category: %w", err)
	}

	return nil
}

func (s *CategoryService) GetByID(id int) (*models.Category, error) {
	query := `
		SELECT id, user_id, parent_id, name, icon, color, type, is_system, created_at
		FROM categories
		WHERE id = $1
	`

	var cat models.Category
	err := database.DB.QueryRow(query, id).Scan(
		&cat.ID, &cat.UserID, &cat.ParentID, &cat.Name, &cat.Icon,
		&cat.Color, &cat.Type, &cat.IsSystem, &cat.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("error getting category: %w", err)
	}

	return &cat, nil
}

func (s *CategoryService) GetAll(userID int) ([]models.Category, error) {
	query := `
		SELECT id, user_id, parent_id, name, icon, color, type, is_system, created_at
		FROM categories
		WHERE is_system = true OR user_id = $1
		ORDER BY type, name ASC
	`

	rows, err := database.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("error getting categories: %w", err)
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var cat models.Category
		err := rows.Scan(
			&cat.ID, &cat.UserID, &cat.ParentID, &cat.Name, &cat.Icon,
			&cat.Color, &cat.Type, &cat.IsSystem, &cat.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning category: %w", err)
		}
		categories = append(categories, cat)
	}

	return categories, nil
}

func (s *CategoryService) GetByType(userID int, catType string) ([]models.Category, error) {
	query := `
		SELECT id, user_id, parent_id, name, icon, color, type, is_system, created_at
		FROM categories
		WHERE (is_system = true OR user_id = $1) AND type = $2
		ORDER BY name ASC
	`

	rows, err := database.DB.Query(query, userID, catType)
	if err != nil {
		return nil, fmt.Errorf("error getting categories by type: %w", err)
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var cat models.Category
		err := rows.Scan(
			&cat.ID, &cat.UserID, &cat.ParentID, &cat.Name, &cat.Icon,
			&cat.Color, &cat.Type, &cat.IsSystem, &cat.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning category: %w", err)
		}
		categories = append(categories, cat)
	}

	return categories, nil
}

func (s *CategoryService) Update(cat *models.Category) error {
	query := `
		UPDATE categories
		SET parent_id = $1, name = $2, icon = $3, color = $4, type = $5
		WHERE id = $6 AND user_id = $7 AND is_system = false
	`

	_, err := database.DB.Exec(
		query,
		cat.ParentID, cat.Name, cat.Icon, cat.Color, cat.Type,
		cat.ID, cat.UserID,
	)

	if err != nil {
		return fmt.Errorf("error updating category: %w", err)
	}

	return nil
}

func (s *CategoryService) Delete(id, userID int) error {
	query := `DELETE FROM categories WHERE id = $1 AND user_id = $2 AND is_system = false`
	_, err := database.DB.Exec(query, id, userID)
	if err != nil {
		return fmt.Errorf("error deleting category: %w", err)
	}

	return nil
}
