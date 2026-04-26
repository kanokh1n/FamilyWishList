package service

import (
	"FamilyWishList/internal/model"
	"FamilyWishList/internal/steam"
	"FamilyWishList/internal/storage"
	"context"
	"errors"
)

type GameService struct {
	storage storage.GameStorage
}

func NewGameService(storage storage.GameStorage) *GameService {
	return &GameService{
		storage: storage,
	}
}

func (s *GameService) CreateGame(ctx context.Context, userId int, url string) (model.Game, error) {
	var game model.Game
	var gameInfo model.GameInfo

	isExist, err := s.storage.GetGameByUrl(ctx, url)
	if err != nil {
		return game, err
	}
	if isExist {
		return model.Game{}, errors.New("game already exists")
	}

	gameInfo, err = steam.GetGameInfo(url)
	if err != nil {
		return game, err
	}

	game.UserId = userId
	game.Name = gameInfo.Name
	game.Url = url
	game.Price = gameInfo.Price
	game.Discount = gameInfo.Discount

	game, err = s.storage.CreateGame(ctx, game)
	if err != nil {
		return model.Game{}, err
	}

	return game, nil
}

func (s *GameService) GetGameById(ctx context.Context, id int) (model.Game, error) {
	game, err := s.storage.GetGameById(ctx, id)
	if err != nil {
		return model.Game{}, err
	}
	return game, nil
}

func (s *GameService) GetAllGames(ctx context.Context) ([]model.Game, error) {
	games, err := s.storage.GetAllGames(ctx)
	if err != nil {
		return nil, err
	}
	return games, nil
}

func (s *GameService) DeleteGame(ctx context.Context, userId int) error {
	err := s.storage.DeleteGame(ctx, userId)
	if err != nil {
		return err
	}
	return nil
}
