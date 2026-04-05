package postgres

import (
	"context"
	"database/sql"
)

type PostgresRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateUser(ctx context.Context, email, password, name string) error {
	return nil
}

func (r *PostgresRepository) GetUserByEmail(ctx context.Context, email string) (interface{}, error) {
	return nil, nil
}

func (r *PostgresRepository) GetUserByID(ctx context.Context, id string) (interface{}, error) {
	return nil, nil
}

func (r *PostgresRepository) UpdateUser(ctx context.Context, id, name, bio string) error {
	return nil
}

func (r *PostgresRepository) CreateIdea(ctx context.Context, userID, title, description string) error {
	return nil
}

func (r *PostgresRepository) GetIdeaByID(ctx context.Context, id string) (interface{}, error) {
	return nil, nil
}

func (r *PostgresRepository) ListIdeas(ctx context.Context, limit, offset int) ([]interface{}, error) {
	return nil, nil
}

func (r *PostgresRepository) AddVote(ctx context.Context, ideaID, userID string, direction int) error {
	return nil
}

func (r *PostgresRepository) RemoveVote(ctx context.Context, ideaID, userID string) error {
	return nil
}

func (r *PostgresRepository) ReportIdea(ctx context.Context, ideaID, userID, reason string) error {
	return nil
}
