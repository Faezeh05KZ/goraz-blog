package middleware

import (
	"database/sql"
	"net/http"

	"github.com/labstack/echo/v4"

	"goraz/db"
)

const (
	ContextKeyUserID   = "current_user_id"
	ContextKeyUsername = "current_username"
)

func LoadCurrentUser(conn *sql.DB) echo.MiddlewareFunc {

	return func(next echo.HandlerFunc) echo.HandlerFunc {

		return func(c echo.Context) error {

			userID := GetLoggedInUserID(c)

			if userID != 0 {
				user, err := db.GetUserByID(conn, userID)

				if err == nil {
					c.Set(ContextKeyUserID, user.ID)
					c.Set(ContextKeyUsername, user.Username)
				}
			}
			return next(c)
		}
	}
}

func RequireAuth(next echo.HandlerFunc) echo.HandlerFunc {

	return func(c echo.Context) error {
		userID, ok := c.Get(ContextKeyUserID).(int)

		if !ok || userID == 0 {
			return c.Redirect(http.StatusSeeOther, "/login")
		}

		return next(c)
	}
}

func CurrentUserID(c echo.Context) int {
	id, ok := c.Get(ContextKeyUserID).(int)
	if !ok {
		return 0
	}

	return id
}

func CurrentUsername(c echo.Context) string {
	name, ok := c.Get(ContextKeyUsername).(string)
	if !ok {
		return ""
	}
	
	return name
}