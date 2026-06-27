# Fundmatch

A Go backend service that matches private equity funds to investor preferences
using a weighted, graded scoring model. Funds and user preferences are stored and persisted
in PostgreSQL. The API stores them and computes how well any fund matches given
user's preferences.

## Tech stack

- **Go** (`net/http`)
- **PostgreSQL** via `pgx` connection pooling
- **Docker Compose** for the local database
- **golang-migrate** for schema migrations

## API

| Method & path | Description                                      |
|---|--------------------------------------------------|
| `GET /healthz` | Liveness check                                   |
| `POST /funds` | Create a fund                                    |
| `GET /funds` | List all funds                                   |
| `GET /funds/{id}` | Get one fund (`404` if it doesn't exist)         |
| `POST /users` | Create a user                                    |
| `POST /users/{id}/preferences` | Set a user's investment preferences              |
| `GET /users/{userID}/funds/{fundID}/match` | Score how well a fund fits a user                |
| `POST /score` | Scoring of a fund + preferences sent in the body |

## Project layout

```
fundmatch/
├── cmd/server/         # entry point: HTTP server and route wiring
├── internal/
│   ├── fund/           # Fund model + repository
│   ├── user/           # User/Preferences models + repository
│   └── scoring/        # the weighted match-scoring logic
├── migrations/         # golang-migrate SQL migrations
└── docker-compose.yml  # local PostgreSQL
```

## Prerequisites

- Go 1.26+
- Docker (for PostgreSQL)
- `golang-migrate` CLI (for migrations)

## Getting started

All commands are run from the `fundmatch/` directory.

**1. Start PostgreSQL:**

```bash
docker compose up -d
```

**2. Apply the database migrations:**

```bash
migrate -path migrations \
  -database "postgres://fundmatch:devpassword@localhost:5432/fundmatch?sslmode=disable" up
```

**3. Run the server:**

```bash
go run ./cmd/server
```

The server listens on `http://localhost:8080`. It reads the database connection
string from the `DATABASE_URL` environment variable and falls back to the local
Compose database if it is unset.

## Usage

**Create a user, set their preferences, add a fund, then score the match:**

```bash
# create a user -> {"id":1,"name":"Alice"}
curl -X POST http://localhost:8080/users -d '{"name":"Alice"}'

# set the user's preferences
curl -X POST http://localhost:8080/users/1/preferences -d '{
  "strategies": ["buyout","growth"],
  "asset_classes": ["private-equity"],
  "industries": ["software"],
  "geographic_focus": ["europe"],
  "vintage_year_min": 2018,
  "vintage_year_max": 2022,
  "fund_size_min": 100,
  "fund_size_max": 1000
}'

# create a fund -> {"id":1,...}
curl -X POST http://localhost:8080/funds -d '{
  "name": "Helios IV",
  "vintage_year": 2020,
  "strategy": "buyout",
  "asset_class": "private-equity",
  "industry": "software",
  "fund_size": 500,
  "geographic_focus": "europe"
}'

# score the match
curl http://localhost:8080/users/1/funds/1/match
```

Example response:

```json
{"user_id": 1, "fund_id": 1, "score": 100}
```

## Scoring model

`scoring.Score` returns a value from **0 to 100** representing how well a fund
fits a user's preferences. The total is a weighted sum across six categories:

| Category | Weight |
|---|---:|
| Strategy | 30 |
| Geographic focus | 30 |
| Asset class | 15 |
| Fund size | 15 |
| Industry | 5 |
| Vintage year | 5 |

Each category produces a similarity score in `[0, 1]`, multiplied by its weight;
the weights sum to 100, so the final score is normalized to that range.

- **Categorical fields** (strategy, geographic focus, asset class, industry)
  score `1.0` if the fund's value is in the user's accepted values, else `0.0`.
- **Numeric ranges** (vintage year, fund size) are **graded**: `1.0` inside the
  preferred range, then a **linear falloff** for values outside it, scaled by the
  width of the range, and clamped to `0`. A fund just outside the range scores
  much higher than one far outside.

`Score` returns an error if any fund characteristic or user preference is missing.

## Testing

```bash
go test ./...
```

The scoring logic is covered by table-driven unit tests
(`internal/scoring/score_test.go`).

## License

[MIT](https://choosealicense.com/licenses/mit/)
