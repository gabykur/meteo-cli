Voici le README complet à copier-coller :

```markdown
# meteo-cli

A command-line weather tool written in Go. Type a city name, get the current weather instantly — no API key, no account, no setup.

```
$ go run . Paris

--- Weather for Paris, France ---
Conditions : Cloudy
Temperature: 14.2 C
Wind       : 18.5 km/h
```

---

## Why this project exists

This project was built to learn Go by doing something real and useful. It covers the core concepts of the language: structs, JSON decoding, HTTP requests, error handling, and splitting code across multiple files in the same package.

It uses [Open-Meteo](https://open-meteo.com/), a free and open-source weather API — no registration required.

---

## Project structure

```
meteo-cli/
├── main.go       # entry point — reads CLI args and calls the other functions
├── geo.go        # converts a city name to lat/lon coordinates
├── weather.go    # fetches weather data from the Open-Meteo API
└── display.go    # formats and prints the result in the terminal
```

Each file has one responsibility. They all share `package main`, so they can call each other's functions directly — no imports needed between them.

---

## Requirements

- [Go](https://go.dev/dl/) 1.21 or later
- An internet connection (the app calls two external APIs)

Check your Go version with:

```bash
go version
```

---

## Installation

Clone the repository and enter the project folder:

```bash
git clone https://github.com/your-username/meteo-cli.git
cd meteo-cli
```

No dependencies to install — this project uses only Go's standard library.

---

## How to run

```bash
go run . <city>
```

Examples:

```bash
go run . Paris
go run . Tokyo
go run . "New York"
go run . London
```

For city names with spaces, wrap them in quotes.

---

## How it works

1. **geo.go** calls the Open-Meteo geocoding API to convert the city name into GPS coordinates (latitude and longitude).
2. **weather.go** calls the Open-Meteo forecast API with those coordinates and gets back a JSON response with temperature, wind speed, and a weather condition code.
3. **display.go** translates the condition code into plain English and prints everything to the terminal.

All of this is orchestrated by the `main()` function in **main.go**, which reads the city name from the command-line arguments.

---

## Error handling

If you type a city that doesn't exist:

```bash
go run . Azkaban
Error: city not found: Azkaban
```

If the API is unreachable (no internet, server down):

```bash
Error: Get "https://geocoding-api.open-meteo.com/...": dial tcp: no route to host
```

---

## Build a binary (optional)

Instead of using `go run .` every time, you can compile a standalone binary:

```bash
go build -o meteo .
./meteo Paris
```

This creates an executable file called `meteo` in the current folder. You can move it anywhere on your system.

---

## What you learn building this

| Concept | Where |
|---|---|
| Structs and JSON tags | `geo.go`, `weather.go` |
| HTTP requests with `net/http` | `geo.go`, `weather.go` |
| Multiple return values + error handling | all files |
| `defer` for cleanup | `geo.go`, `weather.go` |
| CLI arguments with `os.Args` | `main.go` |
| Splitting code across files in one package | the whole project |

---

## APIs used

| API | Purpose | Docs |
|---|---|---|
| Open-Meteo Geocoding | City name → coordinates | [open-meteo.com](https://open-meteo.com/en/docs/geocoding-api) |
| Open-Meteo Forecast | Coordinates → weather data | [open-meteo.com](https://open-meteo.com/en/docs) |

Both are free, open-source, and require no API key.

---

## License

MIT
```