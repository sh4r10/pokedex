package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func (c *PokeAPIClient) GetPokemon(name string) (Pokemon, error) {
	url := BASE_URL + "/pokemon/" + name

	var data Pokemon

	// Check if entry in cache
	cachedData, ok := c.cache.Get(url)
	if ok {
		if err := json.Unmarshal(cachedData, &data); err == nil {
			return data, nil
		}
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}

	if res.StatusCode != http.StatusOK {
		return Pokemon{}, fmt.Errorf("Invalid pokemon: %v", name)
	}

	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&data); err != nil {
		return Pokemon{}, err
	}

	if data, err := json.Marshal(data); err == nil {
		c.cache.Add(url, data)
	}

	return data, nil
}
