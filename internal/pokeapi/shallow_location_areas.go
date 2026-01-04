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

	var data ShallowLocationAreasResponse

	// Check if entry in cache
	cachedData, ok := c.cache.Get(url)
	if ok {
		if err := json.Unmarshal(cachedData, &data); err == nil {
			return data, nil
		}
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

	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&data); err != nil {
		return ShallowLocationAreasResponse{}, err
	}

	if data, err := json.Marshal(data); err == nil {
		c.cache.Add(url, data)
	}

	return data, nil
}
