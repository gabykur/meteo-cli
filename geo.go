package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// GeoResult maps the JSON response from the geocoding API.
// The outer struct holds a slice of results (we only use the first one).
type GeoResult struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Country   string  `json:"country"`
	} `json:"results"`
}

// getCoordinates takes a city name and returns its lat/lon coordinates.
// It returns 4 values: latitude, longitude, full display name, and an error.
func getCoordinates(city string) (float64, float64, string, error) {
	url := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1", city)

	resp, err := http.Get(url)
	if err != nil {
		return 0, 0, "", err
	}
	defer resp.Body.Close()

	var geo GeoResult
	json.NewDecoder(resp.Body).Decode(&geo)

	if len(geo.Results) == 0 {
		return 0, 0, "", fmt.Errorf("city not found: %s", city)
	}

	r := geo.Results[0]
	return r.Latitude, r.Longitude, r.Name + ", " + r.Country, nil
}