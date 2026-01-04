package pokeapi

import (
	"net/http"
	"time"

	"github.com/sh4r10/pokedexcli/internal/pokecache"
)

var BASE_URL = "https://pokeapi.co/api/v2"
var CACHE_INTERVAL = 5 * time.Second

type PokeAPIConfig struct {
	Client              PokeAPIClient
	Pokedex             map[string]Pokemon
	LocationAreaNextURL *string
	LocationAreaPrevURL *string
}

type PokeAPIClient struct {
	cache      pokecache.Cache
	httpClient http.Client
}

func CreateClient() PokeAPIClient {
	return PokeAPIClient{
		httpClient: http.Client{},
		cache:      *pokecache.NewCache(CACHE_INTERVAL),
	}
}

func InitConfig() PokeAPIConfig {
	return PokeAPIConfig{
		Client:  CreateClient(),
		Pokedex: make(map[string]Pokemon),
	}
}
