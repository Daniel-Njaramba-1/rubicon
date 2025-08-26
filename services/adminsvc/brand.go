package adminsvc

import (
	"errors"
	"rubicon/models"

	"github.com/jmoiron/sqlx"
)

type BrandService struct {
	db *sqlx.DB 
}

func NewBrandService(db *sqlx.DB) *BrandService {
	return &BrandService{db: db} 
}

func (s *BrandService) CreateBrand (brand *models.Brand) (*models.Brand, error) {
	if brand.Name == "" {
		return nil, errors.New("missing name")
	}
	
	query := `
		INSERT INTO brands (name)
		VALUES ($1)
		RETURNING id
	`
	
	err := s.db.QueryRowx(query, brand.Name).Scan(&brand.ID)
	if err != nil {
		return nil, err 
	}

	return brand, nil 
}

func (s *BrandService) GetBrandById (id int) (*models.Brand, error) {
	var brand models.Brand
	
	query := `
		SELECT *
		FROM brands
		WHERE id = $1
	`
	
	err := s.db.Get(&brand, query, id) 
	if err != nil {
		return nil, err
	}
	
	return &brand, nil 
}

func (s *BrandService) GetAllBrands () ([]*models.Brand, error) {
	var brands []*models.Brand 
	
	query := `
		SELECT *
		FROM brands
	` 
	
	err := s.db.Select(&brands, query)
	if err != nil {
		return nil, err 
	}
	
	return brands, nil
}

func (s *BrandService) UpdateBrand (id int, name string) error {
	if name == "" || id == 0 {
		return  errors.New("missing required field")
	}

	query := `
		UPDATE brands
		SET name = $1
		WHERE id = $2
	`

	_, err := s.db.Exec(query, name, id)
	if err != nil {
		return err
	}

	return nil
}

func (s *BrandService) DeleteBrand (id int) error {
	if id == 0 {
		return  errors.New("missing required field")
	}

	query := `
		DELETE FROM brands
		WHERE id = $1
	`

	_, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}