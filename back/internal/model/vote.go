package model

import "time"

type Vote struct {
	Id        int       `json:"id"`
	UserId    int       `json:"user_id"`
	GameId    int       `json:"game_id"`
	CreatedAt time.Time `json:"created_at"`
}
