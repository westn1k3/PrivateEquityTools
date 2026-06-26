package fund

// Fund represents a fund in the system.
type Fund struct {
	ID              int      `json:"id"`
	Name            string   `json:"name"`
	VintageYear     *int     `json:"vintage_year,omitempty"`
	Strategy        *string  `json:"strategy,omitempty"`
	AssetClass      *string  `json:"asset_class,omitempty"`
	Industry        *string  `json:"industry,omitempty"`
	FundSize        *float64 `json:"fund_size,omitempty"`
	GeographicFocus *string  `json:"geographic_focus,omitempty"`
}
