package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// WeatherData maps the JSON response from the weather API.
// We use a nested struct because the API wraps current data inside a "current" key.
type WeatherData struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		WindSpeed   float64 `json:"wind_speed_10m"`
		WeatherCode int     `json:"weather_code"`
	} `json:"current"`
}

// getWeather takes coordinates and returns the current weather data.
// It calls the Open-Meteo forecast API — no API key required.
func getWeather(lat, lon float64) (WeatherData, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,wind_speed_10m,weather_code",
		lat, lon,
	)

	resp, err := http.Get(url)
	if err != nil {
		// Return an empty WeatherData{} as the zero value when there's an error.
		// This is idiomatic Go: always return a zero value alongside a non-nil error.
		return WeatherData{}, err
	}
	defer resp.Body.Close()

	var data WeatherData
	json.NewDecoder(resp.Body).Decode(&data)
	return data, nil
}