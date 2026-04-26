package service

import (
	"FamilyWishList/internal/model"
	"FamilyWishList/internal/storage"
	"context"
	"errors"
)

type VoteService struct {
	storage storage.VoteStorage
}

func NewVoteService(storage storage.VoteStorage) *VoteService {
	return &VoteService{
		storage: storage,
	}
}

func (svc *VoteService) CreateVote(ctx context.Context, vote model.Vote) error {

	if vote.UserId == 0 || vote.GameId == 0 {
		return errors.New("invalid vote")
	}

	err := svc.storage.CreateVote(ctx, vote.UserId, vote.GameId)
	if err != nil {
		return err
	}
	return nil
}

func (svc *VoteService) DeleteVote(ctx context.Context, vote model.Vote) error {

	if vote.UserId == 0 || vote.GameId == 0 {
		return errors.New("invalid vote")
	}

	err := svc.storage.DeleteVote(ctx, vote.UserId, vote.GameId)
	if err != nil {
		return err
	}
	return nil

}
