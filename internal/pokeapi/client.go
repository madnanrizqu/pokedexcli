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

// Option customises a Client at construction time.
type Option func(*Client)

// WithBaseURL overrides the API root. This is how tests point a client at an
// httptest server instead of the real PokeAPI — the alternative, a mutable
// package-level variable, would make tests interfere with each other.
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = url }
}

func NewClient(timeout, cacheInterval time.Duration, opts ...Option) *Client {
	c := &Client{
		baseURL: defaultBaseURL,
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(cacheInterval),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}
