package customersvc

import (
	"errors"
	"rubicon/models"
	"rubicon/util/hashing"
	"rubicon/util/token"

	"github.com/jmoiron/sqlx"
)

type Authentication struct {
	db *sqlx.DB 
}

func NewAuthentication (db *sqlx.DB) *Authentication {
	return &Authentication{db: db}
}

func (a *Authentication) RegisterCustomer(customer *models.Customer) (string, *models.Customer, error) {
	if customer.Username == "" || customer.Email == "" || customer.Password == "" {
		return "", nil, errors.New("missing required fields")
	}

	hashedPassword, err := hashing.HashPassword(customer.PasswordHash)
	if err != nil {
		return "", nil, err
	}
	customer.PasswordHash = hashedPassword
	customer.IsActive = true
	customer.Password = ""

	insertCustomerQuery := `
		INSERT INTO customers (username, email, password_hash, is_active)
		VALUES($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	err = a.db.QueryRowx(insertCustomerQuery, customer.Username, customer.Email, customer.PasswordHash, customer.IsActive).Scan(&customer.ID, &customer.CreatedAt, &customer.UpdatedAt)
	if err != nil {
		return "", nil, err
	}

	token, err := token.CreateCustomerToken(customer.ID, customer.Username)
	if err != nil {
		return "", nil, err
	}

	return token, customer, nil
}

func (a *Authentication) LoginCustomer(username string, password string) (string, *models.Customer, error) {
	var customer models.Customer
	query := `
		SELECT id, username, email, password_hash, is_active, email_verified_at, created_at, updated_at
		FROM customers 
		WHERE username = $1 AND is_active = TRUE
	`
	err := a.db.Get(&customer, query, username)
	if err != nil {
		return "", nil, errors.New("customer not found")
	}

	if !hashing.VerifyPassword(password, customer.PasswordHash) {
		return "", nil, errors.New("invalid password")
	}

	token, err := token.CreateCustomerToken(customer.ID, customer.Username)
	if err != nil {
		return "", nil, err
	}

	return token, &customer, nil
}

func (a *Authentication) GetCustomerByID(customerID int) (*models.Customer, error) {
	var customer models.Customer
	query := `
		SELECT id, username, email, is_active, email_verified_at, created_at, updated_at
		FROM customers
		WHERE id = $1
	`
	err := a.db.Get(&customer, query, customerID)
	if err != nil {
		return nil, err
	}

	return &customer, nil
}

func (a *Authentication) GetCustomerByEmail(email string) (*models.Customer, error) {
	var customer models.Customer
	query := `
		SELECT id, username, email, is_active, email_verified_at, created_at, updated_at
		FROM customers
		WHERE email = $1
	`
	err := a.db.Get(&customer, query, email)
	if err != nil {
		return nil, err
	}

	return &customer, nil
}

func (a *Authentication) GetCustomerByUsername(username string) (*models.Customer, error) {
	var customer models.Customer
	query := `
		SELECT id, username, email, is_active, email_verified_at, created_at, updated_at
		FROM customers
		WHERE username = $1
	`
	err := a.db.Get(&customer, query, username)
	if err != nil {
		return nil, err
	}

	return &customer, nil
}

func (a *Authentication) CreateProfile(profile *models.CustomerProfile) (*models.CustomerProfile, error) {
	insertProfileQuery := `
		INSERT INTO customer_profiles (customer_id, firstname, lastname, phone, address)
		VALUES($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	err := a.db.QueryRowx(insertProfileQuery, profile.CustomerID, profile.Firstname, profile.Lastname, profile.Phone, profile.Address).Scan(&profile.ID, &profile.CreatedAt, &profile.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

func (a *Authentication) GetProfile(customerID int) (*models.CustomerProfile, error) {
	var profile models.CustomerProfile
	query := `
		SELECT id, customer_id, firstname, lastname, phone, address, created_at, updated_at
		FROM customer_profiles
		WHERE customer_id = $1
	`
	err := a.db.Get(&profile, query, customerID)
	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func (a *Authentication) GetCustomerWithProfile(customerID int) (*models.Customer, *models.CustomerProfile, error) {
	customer, err := a.GetCustomerByID(customerID)
	if err != nil {
		return nil, nil, err
	}

	profile, err := a.GetProfile(customerID)
	if err != nil {
		// Profile might not exist, return customer with nil profile
		return customer, nil, nil
	}

	return customer, profile, nil
}

func (a *Authentication) EditProfile(profile *models.CustomerProfile) (*models.CustomerProfile, error) {
	updateProfileQuery := `
		UPDATE customer_profiles
		SET firstname = $1, lastname = $2, phone = $3, address = $4, updated_at = CURRENT_TIMESTAMP
		WHERE customer_id = $5
		RETURNING updated_at
	`
	err := a.db.QueryRowx(updateProfileQuery, profile.Firstname, profile.Lastname, profile.Phone, profile.Address, profile.CustomerID).Scan(&profile.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

func (a *Authentication) VerifyEmail(customerID int) error {
	query := `
		UPDATE customers
		SET email_verified_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	result, err := a.db.Exec(query, customerID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("customer not found")
	}

	return nil
}

func (a *Authentication) ResetPassword(customerID int, newPassword string) error {
	hashedPassword, err := hashing.HashPassword(newPassword)
	if err != nil {
		return err
	}

	updatePasswordQuery := `
		UPDATE customers
		SET password_hash = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`
	result, err := a.db.Exec(updatePasswordQuery, hashedPassword, customerID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("customer not found")
	}

	return nil
}
