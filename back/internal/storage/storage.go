package storage

import (
	"FamilyWishList/internal/model"
	"context"
)

type UserStorage interface {
	CreateUser(ctx context.Context, username string, password string) (model.User, error)
	Login(ctx context.Context, username string) (model.User, error)
	GetUserByUsername(ctx context.Context, username string) (bool, error)
}

type GameStorage interface {
	CreateGame(ctx context.Context, game model.Game) (model.Game, error)
	GetGameByUrl(ctx context.Context, url string) (bool, error)
	GetGameById(ctx context.Context, id int) (model.Game, error)
	GetAllGames(ctx context.Context) ([]model.Game, error)
	DeleteGame(ctx context.Context, gameId int) error
}

type VoteStorage interface {
	CreateVote(ctx context.Context, gameId int, userId int) error
	DeleteVote(ctx context.Context, gameId int, userId int) error
}
