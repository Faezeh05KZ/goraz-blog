package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"goraz/db"
	"goraz/middleware"
)

type CommentHandler struct {
	DB *sql.DB
}

func NewCommentHandler(conn *sql.DB) *CommentHandler {
	return &CommentHandler{DB: conn}
}

func (h *CommentHandler) HandleCreateComment(c echo.Context) error {
	boardID, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		return c.String(http.StatusBadRequest, "Invalid post ID")
	}

	authorID := middleware.CurrentUserID(c)
	content := strings.TrimSpace(c.FormValue("content"))

	if content == "" {
		return c.Redirect(http.StatusSeeOther, fmt.Sprintf("/weblog/%d", boardID))
	}

	_, err = db.GetBoardByID(h.DB, boardID, authorID)
	if err != nil {

		if err == db.ErrBoardNotFound {

			return c.String(http.StatusNotFound, "This post does not exist")
		}
		
		if err == db.ErrForbidden {
			return c.String(http.StatusForbidden, "You do not have permission to comment on this post")
		}

		return c.String(http.StatusInternalServerError, "Error checking access")
	}

	if err := db.CreateComment(h.DB, boardID, authorID, content); err != nil {
		
		return c.String(http.StatusInternalServerError, "Error creating comment")
	}

	return c.Redirect(http.StatusSeeOther, fmt.Sprintf("/weblog/%d", boardID))
}