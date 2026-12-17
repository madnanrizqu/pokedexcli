package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) Location(name string) (RespShallowLocation, error) {
	url := c.baseURL + "/location-area/" + name

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespShallowLocation{}, err
	}

	cacheRes, hit := c.cache.Get(url)
	if hit {
		locationResp := RespShallowLocation{}
		err := json.Unmarshal(cacheRes, &locationResp)
		if err != nil {
			return RespShallowLocation{}, err
		}
		return locationResp, nil
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespShallowLocation{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return RespShallowLocation{}, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespShallowLocation{}, err
	}

	locationResp := RespShallowLocation{}
	err = json.Unmarshal(dat, &locationResp)
	if err != nil {
		return RespShallowLocation{}, err
	}

	c.cache.Add(url, dat)

	return locationResp, nil
}
