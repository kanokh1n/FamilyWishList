package storage

import (
	"context"
)

func (s *PostgresStorage) CreateVote(ctx context.Context, userId int, gameId int) error {
	tx, err := s.db.Begin(ctx)

	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "INSERT INTO users_votes (user_id, game_id) VALUES ($1, $2)", userId, gameId)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "UPDATE games SET votes_count = votes_count + 1 WHERE game_id = &1", gameId)
	if err != nil {
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (s *PostgresStorage) DeleteVote(ctx context.Context, userId int, gameId int) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "DELETE FROM votes_users WHERE user_id = $1 AND game_id = $2", userId, gameId)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "UPDATE games SET votes_count = votes_count - 1 WHERE id = $1", gameId)
	if err != nil {
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return err
	}
	return nil
}
