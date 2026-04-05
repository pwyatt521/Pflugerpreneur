package service

import (
	"context"
	"database/sql"
)

type UserService struct {
	db *sql.DB
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) Register(ctx context.Context, email, password, name string) error {
	return nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, error) {
	return "", nil
}

func (s *UserService) GetProfile(ctx context.Context, userID string) (interface{}, error) {
	return nil, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID, name, bio string) error {
	return nil
}
