package handlers

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"goraz/db"
	"goraz/middleware"
)

type BoardHandler struct {
	DB        *sql.DB
	UploadDir string
}

func NewBoardHandler(conn *sql.DB, uploadDir string) *BoardHandler {
	return &BoardHandler{DB: conn, UploadDir: uploadDir}
}

func (h *BoardHandler) ShowHomePage(c echo.Context) error {

	viewerID := middleware.CurrentUserID(c)

	boards, err := db.GetFeedBoards(h.DB, viewerID)
	if err != nil {
		return c.String(http.StatusInternalServerError, "Error loading posts")
	}

	return c.Render(http.StatusOK, "home", map[string]interface{}{

		"CurrentUsername": middleware.CurrentUsername(c),
		"Boards":          boards,
	})
}

func (h *BoardHandler) ShowCreateBoardPage(c echo.Context) error {

	return c.Render(http.StatusOK, "create_board", map[string]interface{}{
		"CurrentUsername": middleware.CurrentUsername(c),
		"Error":           "",
	})
}

func (h *BoardHandler) HandleCreateBoard(c echo.Context) error {
	authorID := middleware.CurrentUserID(c)

	title := strings.TrimSpace(c.FormValue("title"))
	content := strings.TrimSpace(c.FormValue("content"))
	privacyStatus := c.FormValue("privacy_status")
	sharedUsernamesRaw := c.FormValue("shared_usernames")

	renderError := func(message string) error {

		return c.Render(http.StatusOK, "create_board", map[string]interface{}{
			"CurrentUsername": middleware.CurrentUsername(c),
			"Error":           message,
			"Title":           title,
			"Content":         content,
		})
	}

	if title == "" || content == "" {
		
		return renderError("Title and content cannot be empty")
	}

	if privacyStatus != "public" && privacyStatus != "private" {
		privacyStatus = "public"
	}

	imagePath, err := h.saveUploadedImage(c)
	if err != nil {
		return renderError(err.Error())
	}

	var sharedUsernames []string

	if privacyStatus == "private" && sharedUsernamesRaw != "" {

		for _, name := range strings.Split(sharedUsernamesRaw, ",") {

			trimmed := strings.TrimSpace(name)

			if trimmed != "" {
				sharedUsernames = append(sharedUsernames, trimmed)
			}
		}
	}

	newBoardID, err := db.CreateBoard(h.DB, authorID, title, content, imagePath, privacyStatus, sharedUsernames)

	if err != nil {
		return renderError("An error occurred while saving the post, please try again")
	}

	return c.Redirect(http.StatusSeeOther, fmt.Sprintf("/weblog/%d", newBoardID))
}

func (h *BoardHandler) saveUploadedImage(c echo.Context) (string, error) {
	fileHeader, err := c.FormFile("image")
	if err != nil {
		return "", nil
	}

	allowedExtensions := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))

	if !allowedExtensions[ext] {
		return "", fmt.Errorf("image format is not allowed. Only jpg, png, gif, or webp are supported")
	}

	const maxFileSize = 5 << 20

	if fileHeader.Size > maxFileSize {
		return "", fmt.Errorf("image size must not exceed 5 MB")
	}

	src, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("error reading uploaded file")
	}
	defer src.Close()

	uniqueFileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	destPath := filepath.Join(h.UploadDir, uniqueFileName)

	dst, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("error saving image on server")
	}

	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("error writing image file")
	}

	return "/" + destPath, nil
}

func (h *BoardHandler) ShowBoardDetail(c echo.Context) error {

	boardID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.String(http.StatusBadRequest, "Invalid post ID")
	}

	viewerID := middleware.CurrentUserID(c)

	board, err := db.GetBoardByID(h.DB, boardID, viewerID)
	if err != nil {
		if err == db.ErrBoardNotFound {
			return c.String(http.StatusNotFound, "This post does not exist")
		}

		if err == db.ErrForbidden {
			return c.String(http.StatusForbidden, "You do not have permission to view this private post")
		}

		return c.String(http.StatusInternalServerError, "Error loading post")
	}

	comments, err := db.GetCommentsForBoard(h.DB, boardID)
	if err != nil {
		return c.String(http.StatusInternalServerError, "Error loading comments")
	}

	return c.Render(http.StatusOK, "board_detail", map[string]interface{}{
		"CurrentUsername": middleware.CurrentUsername(c),
		"CurrentUserID":   viewerID,
		"Board":           board,
		"Comments":        comments,
	})
}

func (h *BoardHandler) HandleDeleteBoard(c echo.Context) error {
	boardID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.String(http.StatusBadRequest, "Invalid post ID")
	}

	requesterID := middleware.CurrentUserID(c)

	err = db.DeleteBoard(h.DB, boardID, requesterID)
	if err != nil {
		if err == db.ErrBoardNotFound {
			return c.String(http.StatusNotFound, "This post does not exist")
		}

		if err == db.ErrForbidden {
			return c.String(http.StatusForbidden, "Only the post owner can delete it")
		}
		
		return c.String(http.StatusInternalServerError, "Error deleting post")
	}

	return c.Redirect(http.StatusSeeOther, "/")
}