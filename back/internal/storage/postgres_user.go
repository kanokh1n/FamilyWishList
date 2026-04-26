package storage

import (
	"FamilyWishList/internal/model"
	"context"

	"github.com/jackc/pgx/v5"
)

func (s *PostgresStorage) CreateUser(ctx context.Context, username string, password string) (model.User, error) {
	var user model.User

	row := s.db.QueryRow(ctx,
		"INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id, username",
		username, password,
	)

	err := row.Scan(
		&user.Id,
		&user.Username,
	)
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (s *PostgresStorage) GetUserByUsername(ctx context.Context, username string) (bool, error) {
	var userId int

	row := s.db.QueryRow(ctx,
		"SELECT id FROM users WHERE username = $1",
		username,
	)
	err := row.Scan(&userId)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return true, nil
}

func (s *PostgresStorage) Login(ctx context.Context, username string) (model.User, error) {
	var user model.User

	row := s.db.QueryRow(ctx,
		"SELECT id, username, password FROM users WHERE username = $1",
		username,
	)
	err := row.Scan(
		&user.Id,
		&user.Username,
		&user.Password)
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}
