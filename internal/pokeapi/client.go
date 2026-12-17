package pokeapi

import (
	"github.com/madnanrizqu/pokedexcli/internal/pokecache"
	"net/http"
	"time"
)

type Client struct {
	// baseURL is a field rather than a package const so tests can point a
	// client at an httptest server instead of the real PokeAPI.
	baseURL    string
	httpClient http.Client
	cache      pokecache.Cache
}

func NewClient(timeout, cacheInterval time.Duration) *Client {
	return &Client{
		baseURL: defaultBaseURL,
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(cacheInterval),
	}
}
