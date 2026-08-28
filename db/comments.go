package db

import (
	"database/sql"

	"goraz/models"
)

func CreateComment(conn *sql.DB, boardID, authorID int, content string) error {

	query := `INSERT INTO comments (board_id, author_id, content) VALUES ($1, $2, $3)`
	_, err := conn.Exec(query, boardID, authorID, content)

	return err
}

func GetCommentsForBoard(conn *sql.DB, boardID int) ([]models.Comment, error) {

	query := `
		SELECT c.id, c.board_id, c.author_id, u.username, c.content, c.created_at
		FROM comments c
		JOIN users u ON u.id = c.author_id
		WHERE c.board_id = $1
		ORDER BY c.created_at ASC`

	rows, err := conn.Query(query, boardID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	comments := make([]models.Comment, 0)

	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.BoardID, &c.AuthorID, &c.AuthorUsername, &c.Content, &c.CreatedAt); err != nil {

			return nil, err
		}
		
		comments = append(comments, c)
	}

	return comments, rows.Err()
}