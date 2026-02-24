# Rick and Morty Analytics API

Backend service in Go that consumes the public Rick and Morty API (https://rickandmortyapi.com/documentation) and exposes:
- `GET /search`
- `GET /top-pairs`

## Tech stack
- Go `1.25.6`
- Standard library HTTP server (`net/http`)
- Docker 

## Requirements covered
- Combined search by term across characters, locations and episodes.
- Top character pairs ranked by number of shared episodes.
- Query filtering (`term`, `min`, `max`, `limit`).
- JSON responses with stable schema.
- Unit tests. 
- Dockerized runtime.

## Run locally
```bash
go run ./cmd/server
```

Optional env variables:
- `HOST` (default empty, server binds all interfaces)
- `PORT` (default `8080`)

Example:
```bash
HOST=127.0.0.1 PORT=8888 go run ./cmd/server
```

## Run tests
```bash
go test ./...
```

## Build and run with Docker
```bash
docker build -t rick-and-morty-api .
docker run -p 8080:8080 rick-and-morty-api
```

## API

### `GET /search`
Combined search for `character`, `location`, `episode` by name.

Query params:
- `term` (required)
- `limit` (optional, positive integer)

Example:
```bash
curl "http://localhost:8080/search?term=rick&limit=5"
```

Response (example):
```json
[
  {
    "name": "Rick Sanchez",
    "type": "character",
    "url": "https://rickandmortyapi.com/api/character/1"
  }
]
```

### `GET /top-pairs`
Returns character pairs sorted by number of shared episodes (descending).

Query params:
- `min` (optional, positive integer)
- `max` (optional, positive integer)
- `limit` (optional, positive integer, default `20`)

Example:
```bash
curl "http://localhost:8080/top-pairs?min=10&max=60&limit=10"
```

Response (example):
```json
[
  {
    "character1": {
      "name": "Rick Sanchez",
      "url": "https://rickandmortyapi.com/api/character/1"
    },
    "character2": {
      "name": "Morty Smith",
      "url": "https://rickandmortyapi.com/api/character/2"
    },
    "episodes": 51
  }
]
```
