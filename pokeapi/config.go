package pokeapi

import "net/http"

var BASE_URL = "https://pokeapi.co/api/v2"

type PokeAPIConfig struct {
	Client              PokeAPIClient
	LocationAreaNextURL *string
	LocationAreaPrevURL *string
}

type PokeAPIClient struct {
	httpClient http.Client
}

func CreateClient() PokeAPIClient {
	return PokeAPIClient{
		httpClient: http.Client{},
	}
}
