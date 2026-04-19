package user

import (
	"Twitter/internal/model"
	"context"
	"database/sql"
	"errors"
)

func (r *userRepository) GetUserByEmailOrUsername(ctx context.Context, email, username string) (*model.UserModel, error) {
	query := `
		SELECT id, email, username, password, created_at, updated_at
		FROM users
		WHERE email = ? OR username = ?
		LIMIT 1
	`

	row := r.db.QueryRowContext(ctx, query, email, username)

	var user model.UserModel

	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}
