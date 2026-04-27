package post

import (
	"context"
	"errors"
	"net/http"
)

func (s *postService) DeletePost(ctx context.Context, postID int64, userID int64) (int, error) {

	existingPost, err := s.repo.GetPostById(ctx, postID)
	if err != nil {
		return http.StatusNotFound, err
	}

	if existingPost.UserId != userID {
		return http.StatusForbidden, errors.New("user not authorized to delete this post")
	}

	err = s.repo.DeletePost(ctx, postID)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusOK, nil
}
