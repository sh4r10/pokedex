package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type LocationArea struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func (c *PokeAPIClient) GetPokemons(locationArea string) (LocationArea, error) {
	url := BASE_URL + "/location-area/" + locationArea

	var data LocationArea

	// Check if entry in cache
	cachedData, ok := c.cache.Get(url)
	if ok {
		if err := json.Unmarshal(cachedData, &data); err == nil {
			return data, nil
		}
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationArea{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationArea{}, err
	}

	if res.StatusCode != http.StatusOK {
		return LocationArea{}, fmt.Errorf("Invalid location area: %v", locationArea)
	}

	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&data); err != nil {
		return LocationArea{}, err
	}

	if data, err := json.Marshal(data); err == nil {
		c.cache.Add(url, data)
	}

	return data, nil
}
