package service

import (
	"context"
	"database/sql"
)

type IdeaService struct {
	db *sql.DB
}

func NewIdeaService(db *sql.DB) *IdeaService {
	return &IdeaService{db: db}
}

func (s *IdeaService) CreateIdea(ctx context.Context, userID, title, description string) error {
	return nil
}

func (s *IdeaService) GetFeed(ctx context.Context, limit, offset int) ([]interface{}, error) {
	return nil, nil
}

func (s *IdeaService) GetIdea(ctx context.Context, ideaID string) (interface{}, error) {
	return nil, nil
}

func (s *IdeaService) Vote(ctx context.Context, ideaID, userID string, direction int) error {
	return nil
}

func (s *IdeaService) Report(ctx context.Context, ideaID, userID, reason string) error {
	return nil
}
