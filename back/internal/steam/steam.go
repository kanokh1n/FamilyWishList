package steam

import (
	"FamilyWishList/internal/model"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

func GetGameInfo(url string) (model.GameInfo, error) {
	var result model.SteamResponse

	id, err := ExtractAppID(url)
	if err != nil {
		return model.GameInfo{}, err
	}

	resp, err := http.Get("https://store.steampowered.com/api/appdetails?appids=" + id + "&cc=kz")
	defer resp.Body.Close()
	if err != nil {
		return model.GameInfo{}, err
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return model.GameInfo{}, err
	}

	err = json.Unmarshal(body, &result)
	if err != nil {
		return model.GameInfo{}, err
	}

	appData, ok := result[id]
	if !ok {
		return model.GameInfo{}, errors.New("game not found")
	}

	return model.GameInfo{
		Name:     appData.Data.Name,
		Price:    appData.Data.PriceOverview.FinalFormatted,
		Discount: appData.Data.PriceOverview.DiscountPercent,
	}, nil

}

func ExtractAppID(steamUrl string) (string, error) {
	parts := strings.Split(steamUrl, "/")
	for i, part := range parts {
		if part == "app" && i+1 < len(parts) {
			return parts[i+1], nil
		}
	}

	return "", errors.New("invalid steam url")
}
