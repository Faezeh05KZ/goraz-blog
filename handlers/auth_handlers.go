package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"

	"goraz/db"
	"goraz/middleware"
)

type AuthHandler struct {
	DB *sql.DB
}

func NewAuthHandler(conn *sql.DB) *AuthHandler {
	return &AuthHandler{DB: conn}
}

func (h *AuthHandler) ShowRegisterPage(c echo.Context) error {

	return c.Render(http.StatusOK, "register", map[string]interface{}{

		"CurrentUsername": middleware.CurrentUsername(c),
		"Error":           "",
	})
}

func (h *AuthHandler) HandleRegister(c echo.Context) error {

	username := strings.TrimSpace(c.FormValue("username"))
	password := c.FormValue("password")
	confirmPassword := c.FormValue("confirm_password")

	renderError := func(message string) error {
		return c.Render(http.StatusOK, "register", map[string]interface{}{

			"CurrentUsername": "",
			"Error":           message,
			"Username":        username,
		})
	}

	if len(username) < 3 {

		return renderError("Username must be at least 3 characters long")
	}

	if len(password) < 6 {
		return renderError("Password must be at least 6 characters long")
	}

	if password != confirmPassword {
		return renderError("Password and confirmation do not match")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return renderError("An error occurred while processing the password, please try again")
	}

	newUserID, err := db.CreateUser(h.DB, username, string(hashedPassword))

	if err != nil {
		if err == db.ErrUsernameTaken {

			return renderError("This username is already taken, please try another one")
		}

		return renderError("An error occurred while creating the account")
	}

	if err := middleware.SetLoggedInUser(c, newUserID); err != nil {

		return renderError("Account created, but automatic login failed. Please log in")
	}

	return c.Redirect(http.StatusSeeOther, "/")
}

func (h *AuthHandler) ShowLoginPage(c echo.Context) error {

	return c.Render(http.StatusOK, "login", map[string]interface{}{

		"CurrentUsername": middleware.CurrentUsername(c),
		"Error":           "",
	})
}

func (h *AuthHandler) HandleLogin(c echo.Context) error {

	username := strings.TrimSpace(c.FormValue("username"))
	password := c.FormValue("password")

	renderError := func(message string) error {

		return c.Render(http.StatusOK, "login", map[string]interface{}{
			"CurrentUsername": "",
			"Error":           message,
			"Username":        username,
		})
	}

	user, err := db.GetUserByUsername(h.DB, username)
	if err != nil {
		return renderError("Incorrect username or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return renderError("Incorrect username or password")
	}

	if err := middleware.SetLoggedInUser(c, user.ID); err != nil {
		return renderError("An error occurred while logging in, please try again")
	}

	return c.Redirect(http.StatusSeeOther, "/")
}

func (h *AuthHandler) HandleLogout(c echo.Context) error {
	
	if err := middleware.ClearSession(c); err != nil {
		return err
	}
	return c.Redirect(http.StatusSeeOther, "/")
}