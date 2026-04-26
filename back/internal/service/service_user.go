package service

import (
	"FamilyWishList/internal/model"
	"FamilyWishList/internal/passwords"
	"FamilyWishList/internal/storage"
	"FamilyWishList/internal/token"
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	storage storage.UserStorage
}

func NewUserService(storage storage.UserStorage) *UserService {
	return &UserService{
		storage: storage,
	}
}

func (s *UserService) CreateUser(ctx context.Context, username string, password string) (model.User, error) {
	var user model.User
	var passwordHash string
	var jwtToken string

	isUserExists, err := s.storage.GetUserByUsername(ctx, username)
	if err != nil {
		return model.User{}, err
	}
	if isUserExists == true {
		return model.User{}, errors.New("user already exists")
	}

	passwordHash, err = passwords.HashPassword(password)
	if err != nil {
		return model.User{}, err
	}

	user, err = s.storage.CreateUser(ctx, username, passwordHash)
	if err != nil {
		return model.User{}, err
	}

	jwtToken, err = token.GenerateToken(user.Id)

	if err != nil {
		return model.User{}, err
	}

	user.Token = jwtToken

	return user, nil
}

func (s *UserService) Login(ctx context.Context, username string, password string) (model.User, error) {
	var user model.User
	isUserExists, err := s.storage.GetUserByUsername(ctx, username)
	if err != nil {
		return model.User{}, err
	}
	if isUserExists == false {
		return model.User{}, errors.New("user does not exists")
	}

	user, err = s.storage.Login(ctx, username)
	if err != nil {
		return model.User{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return model.User{}, errors.New("invalid password")
	}

	user.Token, err = token.GenerateToken(user.Id)
	if err != nil {
		return model.User{}, err
	}

	return user, nil
}
