// Package query reads account rows from the users table.
package query

import (
	"context"
	"database/sql"
)

// User is one signed-in account.
type User struct {
	ID   int64
	Name string
}

// Authenticate returns the account whose name and password match.
// The name and password are bound as values and never become part of the statement.
func Authenticate(ctx context.Context, db *sql.DB, name, password string) (*User, error) {
	const statement = "select id, name from users where name = $1 and password = $2"

	var user User
	if err := db.QueryRowContext(ctx, statement, name, password).Scan(&user.ID, &user.Name); err != nil {
		return nil, err
	}
	return &user, nil
}
