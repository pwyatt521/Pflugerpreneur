package repository

import (
	"context"
)

type UserRepository interface {
	Create(ctx context.Context, email, password, name string) error
	GetByEmail(ctx context.Context, email string) (interface{}, error)
	GetByID(ctx context.Context, id string) (interface{}, error)
	Update(ctx context.Context, id, name, bio string) error
}

type IdeaRepository interface {
	Create(ctx context.Context, userID, title, description string) error
	GetByID(ctx context.Context, id string) (interface{}, error)
	List(ctx context.Context, limit, offset int) ([]interface{}, error)
	AddVote(ctx context.Context, ideaID, userID string, direction int) error
	RemoveVote(ctx context.Context, ideaID, userID string) error
	Report(ctx context.Context, ideaID, userID, reason string) error
}
