package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Comment struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	PageID      int64      `json:"page_id"`
	Body        string     `json:"body"`
	Status      string     `json:"status" db:",default"`
	IPAddress   *string    `json:"-"`
	PublishedAt *time.Time `json:"published_at"`
	ModeratedAt *time.Time `json:"moderated_at"`
	ModeratedBy *int64     `json:"moderated_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	User        *User      `json:"user,omitzero" model:"belongs_to"`
	Page        *Page      `json:"page,omitzero" model:"belongs_to"`
}

func ModerateComment() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == "admin")
	}
}
