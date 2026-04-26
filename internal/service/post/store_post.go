package post

import (
	"Twitter/internal/dto"
	"Twitter/internal/model"
	"context"
	"net/http"
)

func (r *postService) StorePost(ctx context.Context, request *dto.CreatePostRequest, userID int64) (int64, int, error) {

	id, err := r.repo.CreatePost(ctx,
		&model.PostModel{
			UserId:  userID,
			Title:   request.Title,
			Content: request.Content,
		})

	if err != nil {
		return 0, http.StatusInternalServerError, err
	}
	return id, http.StatusCreated, nil
}
