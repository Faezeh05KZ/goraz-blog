package db

import (
	"database/sql"
	"errors"

	"goraz/models"
)

var ErrBoardNotFound = errors.New("post not found")

var ErrForbidden = errors.New("you do not have permission to access this section")

func CreateBoard(conn *sql.DB, authorID int, title, content, imagePath, privacyStatus string, sharedUsernames []string) (int, error) {
	tx, err := conn.Begin()
	if err != nil {
		return 0, err
	}

	defer tx.Rollback()

	var newBoardID int
	insertQuery := `
		INSERT INTO boards (title, content, image_path, author_id, privacy_status)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5)
		RETURNING id`
	err = tx.QueryRow(insertQuery, title, content, imagePath, authorID, privacyStatus).Scan(&newBoardID)
	
	if err != nil {
		return 0, err
	}

	if privacyStatus == "private" && len(sharedUsernames) > 0 {
		for _, username := range sharedUsernames {
			
			var sharedUserID int
			lookupErr := tx.QueryRow(`SELECT id FROM users WHERE username = $1`, username).Scan(&sharedUserID)
			
			if lookupErr != nil {
				continue
			}
			_, insertShareErr := tx.Exec(
				`INSERT INTO board_shares (board_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
				newBoardID, sharedUserID,
			)
			
			if insertShareErr != nil {
				return 0, insertShareErr
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	
	return newBoardID, nil
}

func GetFeedBoards(conn *sql.DB, viewerID int) ([]models.Board, error) {

	query := `
		SELECT DISTINCT b.id, b.title, b.content, COALESCE(b.image_path, ''),
		       b.author_id, u.username, b.privacy_status, b.created_at
		FROM boards b
		JOIN users u ON u.id = b.author_id
		LEFT JOIN board_shares s ON s.board_id = b.id
		WHERE b.privacy_status = 'public'
		   OR b.author_id = $1
		   OR s.user_id = $1
		ORDER BY b.created_at DESC`

	rows, err := conn.Query(query, viewerID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	boards := make([]models.Board, 0)

	for rows.Next() {
		var b models.Board

		if err := rows.Scan(&b.ID, &b.Title, &b.Content, &b.ImagePath,
			&b.AuthorID, &b.AuthorUsername, &b.PrivacyStatus, &b.CreatedAt); err != nil {
			return nil, err
		}
		boards = append(boards, b)
	}

	return boards, rows.Err()
}

func GetBoardByID(conn *sql.DB, boardID, viewerID int) (models.Board, error) {

	var b models.Board
	query := `
		SELECT b.id, b.title, b.content, COALESCE(b.image_path, ''),
		       b.author_id, u.username, b.privacy_status, b.created_at
		FROM boards b
		JOIN users u ON u.id = b.author_id
		WHERE b.id = $1`

	err := conn.QueryRow(query, boardID).Scan(&b.ID, &b.Title, &b.Content, &b.ImagePath,
		&b.AuthorID, &b.AuthorUsername, &b.PrivacyStatus, &b.CreatedAt)

	if err != nil {

		if err == sql.ErrNoRows {

			return b, ErrBoardNotFound
		}

		return b, err
	}

	if b.PrivacyStatus == "private" {

		if viewerID == 0 || (viewerID != b.AuthorID && !isSharedWithUser(conn, boardID, viewerID)) {
			return models.Board{}, ErrForbidden
		}
	}

	return b, nil
}

func isSharedWithUser(conn *sql.DB, boardID, userID int) bool {
	var exists bool

	query := `SELECT EXISTS(SELECT 1 FROM board_shares WHERE board_id = $1 AND user_id = $2)`
	
	if err := conn.QueryRow(query, boardID, userID).Scan(&exists); err != nil {
		return false
	}

	return exists
}

func DeleteBoard(conn *sql.DB, boardID, requesterID int) error {

	var authorID int

	err := conn.QueryRow(`SELECT author_id FROM boards WHERE id = $1`, boardID).Scan(&authorID)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrBoardNotFound
		}
		
		return err
	}

	if authorID != requesterID {
		return ErrForbidden
	}

	_, err = conn.Exec(`DELETE FROM boards WHERE id = $1`, boardID)
	return err
}