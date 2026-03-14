package main

import (
	"fmt"
	"os"
)

// main is the entry point of the program.
// Its only job is to orchestrate the other functions:
// read input → get coordinates → get weather → display.
// All the real logic lives in geo.go, weather.go, and display.go.
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <city>")
		os.Exit(1)
	}

	city := os.Args[1]

	// Step 1: geo.go — convert city name to coordinates
	lat, lon, fullName, err := getCoordinates(city)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	// Step 2: weather.go — fetch weather data for those coordinates
	data, err := getWeather(lat, lon)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	// Step 3: display.go — print the result
	printWeather(fullName, data)
}