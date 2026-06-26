package user

// User represents a person who sets fund preferences.
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Preferences holds the criteria a user is looking for when searching for a fund
type Preferences struct {
	UserID int `json:"user_id"`

	// Multi-value fields
	Strategies      []string `json:"strategies,omitempty"`
	AssetClasses    []string `json:"asset_classes,omitempty"`
	Industries      []string `json:"industries,omitempty"`
	GeographicFocus []string `json:"geographic_focus,omitempty"`

	// Numeric fields that represent ranges
	VintageYearMin *int     `json:"vintage_year_min,omitempty"`
	VintageYearMax *int     `json:"vintage_year_max,omitempty"`
	FundSizeMin    *float64 `json:"fund_size_min,omitempty"`
	FundSizeMax    *float64 `json:"fund_size_max,omitempty"`
}
