package user

import (
	"Twitter/internal/model"
	"context"
	"database/sql"
	"errors"
	"time"
)

func (r *userRepository) GetRefreshToken(
	ctx context.Context,
	userID int64,
	now time.Time,
) (*model.RefreshTokenModel, error) {

	query := `
	SELECT id, user_id, token_hash, expires_at
	FROM refresh_tokens
	WHERE user_id = ? AND expires_at > ?
	`

	row := r.db.QueryRowContext(ctx, query, userID, now)

	var result model.RefreshTokenModel

	err := row.Scan(
		&result.ID,
		&result.UserID,
		&result.RefreshToken,
		&result.ExpiredAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &result, nil
}
