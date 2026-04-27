package post

import (
	"Twitter/internal/model"
	"context"
	"errors"
)

func (r *postRepository) UpdatePost(ctx context.Context, id int64, post *model.PostModel) error {
	query := `
	UPDATE posts
	SET title = ?, content = ?, updated_at = CURRENT_TIMESTAMP
	WHERE id = ? AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, post.Title, post.Content, id)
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
