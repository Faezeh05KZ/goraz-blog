package db

import (
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"goraz/models"
)

var ErrUsernameTaken = errors.New("this username is already taken")

var ErrUserNotFound = errors.New("user not found")

func CreateUser(conn *sql.DB, username, passwordHash string) (int, error) {
	var newUserID int

	query := `INSERT INTO users (username, password_hash) VALUES ($1, $2) RETURNING id`
	err := conn.QueryRow(query, username, passwordHash).Scan(&newUserID)

	if err != nil {
		if isUniqueViolation(err) {
			return 0, ErrUsernameTaken
		}

		return 0, err
	}

	return newUserID, nil
}

func GetUserByUsername(conn *sql.DB, username string) (models.User, error) {
	var user models.User

	query := `SELECT id, username, password_hash, created_at FROM users WHERE username = $1`
	err := conn.QueryRow(query, username).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return user, ErrUserNotFound
		}

		return user, err
	}

	return user, nil
}

func GetUserByID(conn *sql.DB, id int) (models.User, error) {
	var user models.User

	query := `SELECT id, username, password_hash, created_at FROM users WHERE id = $1`

	err := conn.QueryRow(query, id).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {

			return user, ErrUserNotFound
		}

		return user, err
	}

	return user, nil
}

func GetUserIDByUsername(conn *sql.DB, username string) (int, error) {
	var id int

	query := `SELECT id FROM users WHERE username = $1`
	err := conn.QueryRow(query, username).Scan(&id)

	if err != nil {
		if err == sql.ErrNoRows {

			return 0, ErrUserNotFound
		}

		return 0, err
	}

	return id, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	
	return false
}