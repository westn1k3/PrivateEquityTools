package fund

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository talks to the database for funds.
type Repository struct {
	db *pgxpool.Pool
}

// NewRepository wires a Repository to a connection pool.
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Create inserts a fund and returns it with its new database ID filled in.
func (r *Repository) Create(ctx context.Context, f Fund) (Fund, error) {
	const query = `
		INSERT INTO funds
			(name, vintage_year, strategy, asset_class, industry, fund_size, geographic_focus)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`

	err := r.db.QueryRow(ctx, query, f.Name, f.VintageYear, f.Strategy, f.AssetClass,
		f.Industry, f.FundSize, f.GeographicFocus).Scan(&f.ID)
	if err != nil {
		return Fund{}, fmt.Errorf("error creating fund: %w", err)
	}

	return f, nil
}

func (r *Repository) List(ctx context.Context) ([]Fund, error) {
	const query = `
		SELECT id, name, vintage_year, strategy, asset_class, industry,
		       fund_size, geographic_focus 
		FROM funds
		ORDER BY id ASC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error listing funds: %w", err)
	}
	defer rows.Close()

	var funds []Fund
	for rows.Next() {
		var f Fund

		if err := rows.Scan(&f.ID, &f.Name, &f.VintageYear, &f.Strategy, &f.AssetClass,
			&f.Industry, &f.FundSize, &f.GeographicFocus); err != nil {
			return nil, fmt.Errorf("error scanning row: %w", err)
		}
		funds = append(funds, f)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error scanning rows: %w", err)
	}
	return funds, nil
}
