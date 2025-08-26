package adminsvc

import (
	"errors"
	"rubicon/models"

	"github.com/jmoiron/sqlx"
)

type CategoryService struct {
	db *sqlx.DB 
}

func NewCategoryService (db *sqlx.DB) *CategoryService {
	return &CategoryService{db: db} 
} 

func (s *CategoryService) CreateCategory (category *models.Category) (*models.Category, error) {
	if category.Name == "" {
		return nil, errors.New("missing name")
	}

	query := `
		INSERT INTO categories (name)
		VALUES ($1)
		RETURNING id
	`
	
	err := s.db.QueryRowx(query, category.Name).Scan(&category.ID)
	if err != nil {
		return nil, err 
	}

	return category, nil 
}

func (s *CategoryService) GetCategoryById (id int) (*models.Category, error) {
	var category models.Category
	
	query := `
		SELECT *
		FROM categories
		WHERE id = $1
	`
	
	err := s.db.Get(&category, query, id) 
	if err != nil {
		return nil, err
	}
	
	return &category, nil 
}

func (s *CategoryService) GetAllCategories () ([]*models.Category, error) {
	var categories []*models.Category 
	
	query := `
		SELECT *
		FROM categories
	` 
	
	err := s.db.Select(&categories, query)
	if err != nil {
		return nil, err 
	}
	
	return categories, nil
}

func (s *CategoryService) UpdateCategory (id int, name string) error {
	if name == "" || id == 0 {
		return  errors.New("missing required field")
	}

	query := `
		UPDATE categories
		SET name = $1
		WHERE id = $2
	`

	_, err := s.db.Exec(query, name, id)
	if err != nil {
		return err
	}

	return nil
}

func (s *CategoryService) DeleteCategory (id int) error {
	if id == 0 {
		return  errors.New("missing required field")
	}

	query := `
		DELETE FROM categories
		WHERE id = $1
	`

	_, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}