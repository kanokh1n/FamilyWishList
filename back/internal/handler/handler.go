package handler

import (
	"FamilyWishList/internal/service"
)

type Handler struct {
	userService *service.UserService
	gameService *service.GameService
}

func NewHandler(userService *service.UserService, gameService *service.GameService) *Handler {
	return &Handler{
		userService: userService,
		gameService: gameService,
	}
}
