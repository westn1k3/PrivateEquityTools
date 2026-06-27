package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository talks to the database for users.
type Repository struct {
	db *pgxpool.Pool
}

// NewRepository wires a Repository to a connection pool.
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// CreateUser inserts a user and returns it with its new database ID filled in.
func (r *Repository) CreateUser(ctx context.Context, u User) (User, error) {
	const query = `
		INSERT INTO users (name)
		VALUES ($1)
		RETURNING id`

	err := r.db.QueryRow(ctx, query, u.Name).Scan(&u.ID)
	if err != nil {
		return User{}, fmt.Errorf("error creating user: %w", err)
	}

	return u, nil
}

// CreatePreferences inserts a user preference and returns it.
func (r *Repository) CreatePreferences(ctx context.Context, p Preferences) (Preferences, error) {
	const query = `
		INSERT INTO preferences (user_id, strategies, asset_classes, industries, geographic_focus, 
		    vintage_year_min, vintage_year_max, fund_size_min, fund_size_max)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id) DO UPDATE SET
		    strategies = EXCLUDED.strategies,
		    asset_classes = EXCLUDED.asset_classes,
		    industries = EXCLUDED.industries,
		    geographic_focus = EXCLUDED.geographic_focus,
		    vintage_year_min = EXCLUDED.vintage_year_min,
		    vintage_year_max = EXCLUDED.vintage_year_max,
		    fund_size_min = EXCLUDED.fund_size_min,
		    fund_size_max = EXCLUDED.fund_size_max
		RETURNING user_id`

	err := r.db.QueryRow(ctx, query, p.UserID, p.Strategies, p.AssetClasses, p.Industries, p.GeographicFocus,
		p.VintageYearMin, p.VintageYearMax, p.FundSizeMin, p.FundSizeMax).Scan(&p.UserID)
	if err != nil {
		return Preferences{}, fmt.Errorf("error creating preferences: %w", err)
	}

	return p, nil
}

var ErrNotFound = errors.New("preferences not found")

// GetPreferencesByID returns a Preferences struct from the database using user id.
func (r *Repository) GetPreferencesByID(ctx context.Context, id int) (Preferences, error) {
	const query = `
		SELECT user_id, strategies, asset_classes, industries, geographic_focus, 
		    vintage_year_min, vintage_year_max, fund_size_min, fund_size_max
		FROM preferences
		WHERE user_id = $1`

	var p Preferences
	err := r.db.QueryRow(ctx, query, id).Scan(&p.UserID, &p.Strategies, &p.AssetClasses, &p.Industries,
		&p.GeographicFocus, &p.VintageYearMin, &p.VintageYearMax, &p.FundSizeMin, &p.FundSizeMax)
	if errors.Is(err, pgx.ErrNoRows) {
		return Preferences{}, ErrNotFound
	}
	if err != nil {
		return Preferences{}, fmt.Errorf("error getting preferences: %w", err)
	}
	return p, nil
}
