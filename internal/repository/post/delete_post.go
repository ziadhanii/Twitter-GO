package post

import (
	"context"
	"errors"
)

func (r *postRepository) DeletePost(ctx context.Context, id int64) error {

	query := `
	UPDATE posts
	SET deleted_at = CURRENT_TIMESTAMP
	WHERE id = ? AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, id)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("tweet not found")
	}

	return nil
}
