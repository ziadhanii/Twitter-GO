package post

import (
	"Twitter/internal/config"
	"Twitter/internal/dto"
	"Twitter/internal/repository/post"
	"context"
)

type PostService interface {
	CreatePost(ctx context.Context, request *dto.CreateOrUpdatePostRequest, userID int64) (int64, int, error)
	UpdatePost(ctx context.Context, request *dto.CreateOrUpdatePostRequest, postID int64, userID int64) (int, error)
	DeletePost(ctx context.Context, postID int64, userID int64) (int, error)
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
