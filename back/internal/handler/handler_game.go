package handler

import (
	"FamilyWishList/internal/model"
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) CreateGame(w http.ResponseWriter, r *http.Request) {
	var req model.CreateGameRequest
	var game model.Game
	var data []byte

	userId := r.Context().Value("user_id").(int)

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	game, err = h.gameService.CreateGame(r.Context(), userId, req.Url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	data, err = json.Marshal(game)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(data)
}

func (h *Handler) GetGameById(w http.ResponseWriter, r *http.Request) {
	var game model.Game
	var data []byte

	gameId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	game, err = h.gameService.GetGameById(r.Context(), gameId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	data, err = json.Marshal(game)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func (h *Handler) GetAllGames(w http.ResponseWriter, r *http.Request) {
	var data []byte

	games, err := h.gameService.GetAllGames(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	data, err = json.Marshal(games)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func (h *Handler) DeleteGameById(w http.ResponseWriter, r *http.Request) {
	gameId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.gameService.DeleteGame(r.Context(), gameId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
