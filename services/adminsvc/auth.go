package adminsvc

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

func NewAuthentication(db *sqlx.DB) *Authentication {
	return &Authentication{db: db}
}

func (a *Authentication) RegisterAdmin(admin *models.Admin) (string, *models.Admin, error) {
	if admin.Username == "" || admin.Email == "" || admin.Password == "" {
		return "", nil, errors.New("missing required fields")
	}

	hashedPassword, err := hashing.HashPassword(admin.Password)
	if err != nil {
		return "", nil, err
	}
	admin.PasswordHash = hashedPassword
	admin.IsActive = true
	admin.Password = ""

	insertAdminQuery := `
		INSERT INTO admins (username, email, password_hash, is_active)
		VALUES($1, $2, $3, $4)
		RETURNING id
	`
	err = a.db.QueryRowx(insertAdminQuery, admin.Username, admin.Email, admin.PasswordHash, admin.IsActive).Scan(&admin.ID)
	if err != nil {
		return "",nil, err
	}

	token, err := token.CreateAdminToken(admin.ID, admin.Username)
	if err != nil {
		return "", nil, err
	}

	return token, admin, nil
}

func (a *Authentication) LoginAdmin(username string, password string) (string, *models.Admin, error) {
	var admin models.Admin
	getAdminQuery := `
		SELECT id, username, email, password_hash, is_active
		FROM admins
		WHERE username = $1
	`
	err := a.db.Get(&admin, getAdminQuery, username)
	if err != nil {
		return "", nil, err
	}

	if !hashing.VerifyPassword(password, admin.PasswordHash) {
		return "", nil, errors.New("invalid password")
	}

	token, err := token.CreateAdminToken(admin.ID, admin.Username)
	if err != nil {
		return "", nil, err
	}

	return token, &admin, nil
}
