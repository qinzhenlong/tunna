package db

import (
	"database/sql"
	"fmt"
)

// User 表示数据库中的用户
type User struct {
	ID           int    `db:"id"`
	Username     string `db:"username"`
	PasswordHash string `db:"password_hash"`
}

// GetUserByUsername 通过用户名获取用户
func (db *DB) GetUserByUsername(username string) (*User, error) {
	user := &User{}
	query := `SELECT id, username, password_hash FROM users WHERE username = ?`

	err := db.conn.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found: %s", username)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

