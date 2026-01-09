# Desafio Weather API

This project is a weather API service written in Go. It provides endpoints to retrieve weather information.

## Prerequisites

*   [Go](https://go.dev/dl/) 1.22+
*   [Docker](https://www.docker.com/)
*   [Google Cloud SDK](https://cloud.google.com/sdk/docs/install) (for deployment)
*   An API Key from [WeatherAPI](https://www.weatherapi.com/)

## Configuration

1.  Copy the example environment file:
    ```bash
    cp .env.example .env
    ```

2.  Open `.env` and set your WeatherMap API key:
    ```env
    WEATHERMAP_API_KEY=your_api_key_here
    ```

## Local Development

### Running Tests

To run the unit tests and generate a coverage report:

```bash
make test
```

### Running Locally (Go)

To run the application directly using Go:

```bash
make serve
```

### Running with Docker Compose

To start the application using Docker Compose:

```bash
make up
```

To stop the containers:

```bash
make down
```

## Deployment to Google Cloud Run

Before deploying, ensure you have authenticated with Google Cloud and set your project ID. You may need to update the image tag in the `Makefile` (currently `gcr.io/go-expert/desafio-weather-api:v1`) to match your Google Cloud Project ID.

1.  **Build the Docker Image**

    ```bash
    make build
    ```

2.  **Push the Image to Registry**

    Push the built image to the Google Container Registry (GCR):

    ```bash
    make push
    ```

3.  **Deploy to Cloud Run**

    Deploy the service to Google Cloud Run. This command will automatically set the `WEATHERMAP_API_KEY` environment variable from your local `.env` file.

    ```bash
    make deploy
    ```

4. **Public URL for tests**

    ```bash
   https://desafio-weather-api-840499008518.us-central1.run.app/status
   ```

    ```bash
   https://desafio-weather-api-840499008518.us-central1.run.app/cep/95096390
   ```
    
