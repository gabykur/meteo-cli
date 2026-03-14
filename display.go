package main

import "fmt"

// weatherDescription converts a WMO weather code (integer) into a human-readable string.
// WMO codes are a standard used by Open-Meteo: 0 = clear sky, 95+ = thunderstorm, etc.
func weatherDescription(code int) string {
	switch {
	case code == 0:
		return "Clear sky"
	case code <= 3:
		return "Cloudy"
	case code <= 67:
		return "Rain"
	case code <= 77:
		return "Snow"
	case code <= 99:
		return "Thunderstorm"
	default:
		return "Unknown"
	}
}

// printWeather formats and prints the weather report to the terminal.
// It takes the full city name and a WeatherData struct (defined in weather.go).
// Notice: WeatherData is defined in another file, but since both files share
// "package main", this function can use it directly — no import needed.
func printWeather(fullName string, data WeatherData) {
	fmt.Printf("\n--- Weather for %s ---\n", fullName)
	fmt.Printf("Conditions : %s\n", weatherDescription(data.Current.WeatherCode))
	fmt.Printf("Temperature: %.1f C\n", data.Current.Temperature)
	fmt.Printf("Wind       : %.1f km/h\n\n", data.Current.WindSpeed)
}