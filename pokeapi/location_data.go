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

func (c *PokeAPIClient) GetLocationAreas(paginatedURL *string) (ShallowLocationAreasResponse, error) {
	url := BASE_URL + "/location-area/"
	if paginatedURL != nil {
		url = *paginatedURL
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ShallowLocationAreasResponse{}, err
	}

	res, err := c.httpClient.Do(req)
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
