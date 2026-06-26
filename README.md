# PrivateEquityTools

Fundmatch is a Go backend service for matching private equity funds to investor preferences using a weighted scoring system.

## Installation

```bash
go get github.com/westn1k3/fundmatch
```

## Usage
Running the server:

```bash
docker compose up
```

Start the server:

```bash
go run ./cmd/server/main.go
```

Compute a match score example:

```bash
curl -X POST http://localhost:8080/score \
  -H "Content-Type: application/json" \
  -d '{
    "fund": {
      "id": 1,
      "name": "Example Fund",
      "vintage_year": 2021,
      "strategy": "venture",
      "asset_class": "private-equity",
      "industry": "software",
      "fund_size": 350000000,
      "geographic_focus": "north-america"
    },
    "preferences": {
      "user_id": 1,
      "strategies": ["venture"],
      "asset_classes": ["private-equity"],
      "industries": ["software"],
      "geographic_focus": ["north-america"],
      "vintage_year_min": 2018,
      "vintage_year_max": 2024,
      "fund_size_min": 100000000,
      "fund_size_max": 500000000
    }
  }'
```

Example response:

```bash
{"score": 95}
```

Scoring Logic:

The ```bash scoring.Score``` function returns a value between 0 and 100. It evaluates how well a fund matches user preferences across different categories (strategy, geographic focus, asset class, industry, vintage year, and fund size).

Each category contributes a weighted portion of the total score. A category scores 1.0 if it matches the user's preferences, otherwise 0.0. The service returns an error if any of the fund characteristics or investment preferences are incomplete.

## License

[MIT](https://choosealicense.com/licenses/mit/)
