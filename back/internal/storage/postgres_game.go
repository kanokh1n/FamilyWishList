package storage

import (
	"FamilyWishList/internal/model"
	"context"

	"github.com/jackc/pgx/v5"
)

func (s *PostgresStorage) CreateGame(ctx context.Context, game model.Game) (model.Game, error) {
	row := s.db.QueryRow(ctx,
		"INSERT INTO games (user_id, name, url, price, discount) VALUES ($1, $2, $3, $4, $5) RETURNING id, user_id, name, url, price, discount, votes_count",
		game.UserId,
		game.Name,
		game.Url,
		game.Price,
		game.Discount,
	)

	err := row.Scan(
		&game.Id,
		&game.UserId,
		&game.Name,
		&game.Url,
		&game.Price,
		&game.Discount,
		&game.VotesCount,
	)
	if err != nil {
		return model.Game{}, err
	}
	return game, nil
}

func (s *PostgresStorage) GetGameById(ctx context.Context, id int) (model.Game, error) {
	var game model.Game

	row := s.db.QueryRow(ctx, "SELECT id, user_id, name, url, price, is_discount, rating, votes_count FROM games WHERE id = $1", id)
	err := row.Scan(
		&game.Id,
		&game.UserId,
		&game.Name,
		&game.Url,
		&game.Price,
		&game.Discount,
		&game.VotesCount,
		&game.Rating,
	)
	if err != nil {
		return model.Game{}, err
	}
	return game, nil
}

func (s *PostgresStorage) GetGameByUrl(ctx context.Context, url string) (bool, error) {
	var game model.Game

	row := s.db.QueryRow(ctx,
		"SELECT id, user_id, name, url FROM games WHERE url = $1",
		url,
	)

	err := row.Scan(&game.Id, &game.UserId, &game.Name, &game.Url)

	if err == pgx.ErrNoRows {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func (s *PostgresStorage) GetAllGames(ctx context.Context) ([]model.Game, error) {
	var games []model.Game

	rows, err := s.db.Query(ctx,
		"SELECT id, user_id, name, url, price, rating, votes_count FROM games",
	)

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var game model.Game
		err = rows.Scan(
			&game.Id,
			&game.UserId,
			&game.Name,
			&game.Url,
			&game.Price,
			&game.Rating,
			&game.VotesCount,
		)
		if err != nil {
			return nil, err
		}
		games = append(games, game)
	}

	return games, nil
}

func (s *PostgresStorage) DeleteGame(ctx context.Context, gameId int) error {
	_, err := s.db.Exec(ctx,
		"DELETE FROM games WHERE id = $1",
		gameId,
	)
	if err != nil {
		return err
	}
	return nil
}
