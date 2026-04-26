package post

import (
	"Twitter/internal/config"
	"Twitter/internal/dto"
	"Twitter/internal/repository/post"
	"context"
)

type PostService interface {
	StorePost(ctx context.Context, request *dto.CreatePostRequest, userID int64) (int64, int, error)
}

type postService struct {
	cfg  *config.Config
	repo post.PostRepository
}

func NewPostService(cfg *config.Config, repo post.PostRepository) PostService {
	return &postService{
		cfg:  cfg,
		repo: repo,
	}
}
