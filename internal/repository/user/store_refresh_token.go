package user

import (
	"Twitter/internal/model"
	"context"
)

func (r *userRepository) StoreRefreshToken(ctx context.Context, token *model.RefreshTokenModel) error {
	query := `
	INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
	VALUES (?, ?, ?)	`

	_, err := r.db.Exec(query, token.UserID, token.RefreshToken, token.ExpiredAt)

	return err

}
