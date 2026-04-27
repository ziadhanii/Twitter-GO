package post

import (
	"Twitter/internal/dto"
	"Twitter/internal/model"
	"context"
	"errors"
	"net/http"
)

func (s *postService) UpdatePost(
	ctx context.Context,
	request *dto.CreateOrUpdatePostRequest,
	postID int64,
	userID int64,
) (int, error) {

	post, err := s.repo.GetPostById(ctx, postID)
	if err != nil {
		return http.StatusNotFound, err
	}

	if post.UserId != userID {
		return http.StatusForbidden, errors.New("user not authorized to update this post")
	}

	err = s.repo.UpdatePost(ctx, postID, &model.PostModel{
		Title:   request.Title,
		Content: request.Content,
	})

	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusOK, nil
}
