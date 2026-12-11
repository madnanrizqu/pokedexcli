package main

import (
	"net/http"
	"io"
	"fmt"
	"encoding/json"
)

type LocationAreaResponse struct {
	Count    int    `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type Urls struct {
	nextUrl *string
	prevUrl *string
}

type LocationAndUrls struct {
	LocationAreas []string
	Urls Urls
}

func getLocationAreas(overrideUrl *string) (LocationAndUrls, error) {
	url := "https://pokeapi.co/api/v2/location-area"
	if overrideUrl != nil {
		url = *overrideUrl
	}
	
	res, err := http.Get(url)
	if err != nil {
		return LocationAndUrls{}, err
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		return LocationAndUrls{}, fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		return LocationAndUrls{}, err
	}

	var raw LocationAreaResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return LocationAndUrls{}, err
	}
	var locationAreas []string
	for _, r := range raw.Results {
		locationAreas = append(locationAreas, r.Name)
	}

	return LocationAndUrls{
		LocationAreas: locationAreas,
		Urls: Urls{
			nextUrl: raw.Next,
			prevUrl: raw.Previous,
		},
	}, nil
}