package post

import (
	"Twitter/internal/model"
	"context"
)

func (r *postRepository) CreatePost(ctx context.Context, model *model.PostModel) (int64, error) {
	query := `INSERT INTO posts (user_id, title, content)
	          VALUES (?, ?, ?)`

	result, err := r.db.ExecContext(ctx, query,
		model.UserId,
		model.Title,
		model.Content,
	)

	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return 0, err
	}

	return id, nil
}
