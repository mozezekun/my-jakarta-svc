# my-jakarta-svc

Go backend API for the My Jakarta application.

## Tech Stack

- Go 1.23, Chi v5
- MongoDB Atlas (mongo-driver v2)
- GeoJSON static data

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/stories` | Portal stories |
| GET | `/api/v1/destinations` | Portal destinations |
| GET | `/api/v1/map/boundaries` | Jakarta boundary GeoJSON |
| GET | `/api/v1/map/landmarks` | Landmarks GeoJSON |
| GET | `/health` | Health check |

## Running

```bash
export MONGO_URI="your-mongodb-uri"
go run cmd/server/main.go
```

Listens on port `9090`.
