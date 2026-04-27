package post

import (
	"Twitter/internal/model"
	"context"
	"database/sql"
)

type PostRepository interface {
	CreatePost(ctx context.Context, post *model.PostModel) (int64, error)
	GetPostById(ctx context.Context, id int64) (*model.PostModel, error)
	UpdatePost(ctx context.Context, id int64, post *model.PostModel) error
	DeletePost(ctx context.Context, id int64) error
}
type postRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) PostRepository {
	return &postRepository{
		db: db,
	}
}
