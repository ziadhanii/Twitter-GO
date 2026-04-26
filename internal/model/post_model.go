package model

import "time"

type (
	PostModel struct {
		Id        int64
		Title     string
		Content   string
		UserId    int64
		CreatedAt time.Time
		UpdatedAt time.Time
		DeletedAt time.Time
	}
)
