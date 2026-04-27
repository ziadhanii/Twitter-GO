package post

import (
	"Twitter/internal/model"
	"context"
	"database/sql"
	"errors"
)

func (r *postRepository) GetPostById(ctx context.Context, id int64) (*model.PostModel, error) {
	query := `SELECT id, user_id, title, content, created_at, updated_at 
	          FROM posts
	          WHERE id = ? AND deleted_at IS NULL`

	post := &model.PostModel{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&post.Id,
		&post.UserId,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
		&post.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("post not found")
		}
		return nil, err
	}

	return post, nil
}
