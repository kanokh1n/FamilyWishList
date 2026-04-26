package model

type Game struct {
	Id         int    `json:"id"`
	UserId     int    `json:"user_id"`
	Name       string `json:"name"`
	Url        string `json:"url"`
	Price      string `json:"price"`
	Discount   int    `json:"discount"`
	Rating     int    `json:"rating"`
	VotesCount int    `json:"votes_count"`
	CreatedAt  string `json:"created_at"`
}

type CreateGameRequest struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type GameInfo struct {
	Price    string `json:"price"`
	Name     string `json:"name"`
	Discount int    `json:"discount"`
}

type SteamResponse map[string]SteamAppData

type SteamAppData struct {
	Data SteamData `json:"data"`
}

type SteamData struct {
	Name          string        `json:"name"`
	PriceOverview PriceOverview `json:"price_overview"`
}

type PriceOverview struct {
	FinalFormatted  string `json:"final_formatted"`
	DiscountPercent int    `json:"discount_percent"`
}
