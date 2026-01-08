package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/wagnerbolfe/desafio-weather-api/internal/infra/repo"
	"github.com/wagnerbolfe/desafio-weather-api/internal/infra/web"
	"github.com/wagnerbolfe/desafio-weather-api/internal/infra/web/webserver"
)

func ConfigureServer() *webserver.WebServer {
	err := godotenv.Load("../../.env")
	if err != nil {
		err = godotenv.Load()
		if err != nil {
			log.Println("No .env file found, using system environment variables")
		}
	}

	webserver := webserver.NewWebServer(":8080")

	cepRepo := repo.NewCEPRepository()
	weatherRepo := repo.NewWeatherRepository(&http.Client{})

	weathermap_api_key := os.Getenv("WEATHERMAP_API_KEY")
	if weathermap_api_key == "" {
		log.Fatal("Please, provide the WEATHERMAP_API_KEY environment variable")
	}

	webCEPHandler := web.NewWebCEPHandlerWithDeps(cepRepo, weatherRepo, os.Getenv("WEATHERMAP_API_KEY"))
	webStatusHandler := web.NewWebStatusHandler()

	webserver.AddHandler("GET /cep/{cep}", webCEPHandler.Get)
	webserver.AddHandler("GET /status", webStatusHandler.Get)

	return webserver
}

func main() {
	webserver := ConfigureServer()
	fmt.Println("Starting web server on port", ":8080")
	webserver.Start()
}
