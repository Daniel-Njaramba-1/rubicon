package adminhdl

import (
	"net/http"
	"rubicon/models"
	"rubicon/services/adminsvc"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	authentication *adminsvc.Authentication
}

func NewAuthHandler(authentication *adminsvc.Authentication) *AuthHandler {
    return &AuthHandler{authentication: authentication}
}

// Register handles admin registration
func (h *AuthHandler) Register(c echo.Context) error {
    var admin models.Admin
    if err := c.Bind(&admin); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid input"})
    }

    token, user, err := h.authentication.RegisterAdmin(&admin)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
    }

    return c.JSON(http.StatusOK, map[string]interface{}{
		"token": token, 
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})
}

// Login handles admin login
func (h *AuthHandler) Login(c echo.Context) error {
    var credentials struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }

    if err := c.Bind(&credentials); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid input"})
    }

    token, user, err := h.authentication.LoginAdmin(credentials.Username, credentials.Password)
    if err != nil {
        return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
    }
    return c.JSON(http.StatusOK, map[string]interface{}{
		"token": token,
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})
}