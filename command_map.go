package main

import (
	"errors"
	"fmt"
)

func commandMap(cfg *config) error {
	if cfg.prevUrl != nil && cfg.nextUrl == nil {
		return errors.New("you're on the last page")
	}

	res, err := getLocationAreas(cfg.nextUrl)
	if err != nil {
		return err
	}
	
	for _, locationArea := range res.LocationAreas {
		fmt.Println(locationArea)
	}
	if res.Urls.nextUrl != nil {
		cfg.nextUrl = res.Urls.nextUrl
	}
	if res.Urls.prevUrl != nil {
		cfg.prevUrl = res.Urls.prevUrl
	}

	return nil
}

func commandMapB(cfg *config) error {
	if cfg.prevUrl == nil {
		return errors.New("you're on the first page")
	}

	res, err := getLocationAreas(cfg.prevUrl)
	if err != nil {
		return err
	}
	
	for _, locationArea := range res.LocationAreas {
		fmt.Println(locationArea)
	}
	if res.Urls.nextUrl != nil {
		cfg.nextUrl = res.Urls.nextUrl
	}
	if res.Urls.prevUrl != nil {
		cfg.prevUrl = res.Urls.prevUrl
	}

	return nil
}