package pokeapi

import (
	"encoding/json"
	"net/http"
)

type ShallowLocationAreasResponse struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func GetLocationAreas(paginatedURL *string) (ShallowLocationAreasResponse, error) {
	url := BASE_URL + "/location-area/"
	if paginatedURL != nil {
		url = *paginatedURL
	}

	res, err := http.Get(url)
	if err != nil {
		return ShallowLocationAreasResponse{}, err
	}

	defer res.Body.Close()

	var data ShallowLocationAreasResponse
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&data); err != nil {
		return ShallowLocationAreasResponse{}, err
	}

	return data, nil
}
