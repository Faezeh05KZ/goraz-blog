package middleware

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

const sessionName = "goraz-session"
const sessionUserIDKey = "user_id"

var store *sessions.CookieStore

func InitSessionStore(secret string) {

	store = sessions.NewCookieStore([]byte(secret))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   7 * 24 * 60 * 60,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

func SetLoggedInUser(c echo.Context, userID int) error {

	session, err := store.Get(c.Request(), sessionName)

	if err != nil {
		return err
	}
	
	session.Values[sessionUserIDKey] = userID
	return session.Save(c.Request(), c.Response())
}

func ClearSession(c echo.Context) error {

	session, err := store.Get(c.Request(), sessionName)
	if err != nil {
		return err
	}

	session.Values[sessionUserIDKey] = nil
	session.Options.MaxAge = -1
	return session.Save(c.Request(), c.Response())
}

func GetLoggedInUserID(c echo.Context) int {

	session, err := store.Get(c.Request(), sessionName)
	if err != nil {
		return 0
	}

	userID, ok := session.Values[sessionUserIDKey].(int)
	if !ok {
		return 0
	}
	
	return userID
}