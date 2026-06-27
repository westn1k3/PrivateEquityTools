package scoring

import (
	"fmt"
	"math"

	"github.com/westn1k3/fundmatch/internal/fund"
	"github.com/westn1k3/fundmatch/internal/user"
)

// Weights used for the match score algorithm
type Weights struct {
	Strategy        float64
	GeographicFocus float64
	AssetClass      float64
	Industry        float64
	VintageYear     float64
	FundSize        float64
}

func DefaultWeights() Weights {
	return Weights{
		Strategy:        30,
		GeographicFocus: 30,
		AssetClass:      15,
		Industry:        5,
		VintageYear:     5,
		FundSize:        15,
	}
}

func Score(f fund.Fund, p user.Preferences) (float64, error) {
	if !allPreferencesAreSet(p) {
		return 0, fmt.Errorf("incomplete preferences: user must set at least one value for every category")
	}
	if !allFundCharacteristicsAreSet(f) {
		return 0, fmt.Errorf("fund is missing at least one characteristic")
	}

	w := DefaultWeights()
	var score float64

	// Strategy score
	score += categoryScore(*f.Strategy, p.Strategies) * w.Strategy

	// Geographic Focus score
	score += categoryScore(*f.GeographicFocus, p.GeographicFocus) * w.GeographicFocus

	// Asset Class score
	score += categoryScore(*f.AssetClass, p.AssetClasses) * w.AssetClass

	// Industry score
	score += categoryScore(*f.Industry, p.Industries) * w.Industry

	// Vintage Year score
	score += rangeScore(convertVintageToFloats(f.VintageYear, p.VintageYearMin, p.VintageYearMax)) * w.VintageYear

	// Fund Size score
	score += rangeScore(*f.FundSize, *p.FundSizeMin, *p.FundSizeMax) * w.FundSize

	return math.Round(score*100) / 100, nil
}

func allFundCharacteristicsAreSet(f fund.Fund) bool {
	if f.VintageYear == nil ||
		f.Strategy == nil ||
		f.AssetClass == nil ||
		f.Industry == nil ||
		f.FundSize == nil ||
		f.GeographicFocus == nil {
		return false
	}
	return true
}

func allPreferencesAreSet(p user.Preferences) bool {
	if len(p.Strategies) == 0 {
		return false
	}
	if len(p.AssetClasses) == 0 {
		return false
	}
	if len(p.Industries) == 0 {
		return false
	}
	if len(p.GeographicFocus) == 0 {
		return false
	}

	if p.VintageYearMin == nil {
		return false
	}
	if p.VintageYearMax == nil {
		return false
	}
	if p.FundSizeMin == nil {
		return false
	}
	if p.FundSizeMax == nil {
		return false
	}

	return true
}

// Converts *int into float64. Assumes non-nil pointers.
func convertVintageToFloats(fundValue, min, max *int) (float64, float64, float64) {
	var fFund, fMin, fMax float64

	fFund = float64(*fundValue)
	fMin = float64(*min)
	fMax = float64(*max)

	return fFund, fMin, fMax
}

func categoryScore(fundValue string, userValues []string) float64 {
	for _, userValue := range userValues {
		if userValue == fundValue {
			return 1.0
		}
	}
	return 0.0
}

func rangeScore(fundValue, minValue, maxValue float64) float64 {
	if minValue <= fundValue && fundValue <= maxValue {
		return 1.0
	}
	window := maxValue - minValue
	distance := min(math.Abs(minValue-fundValue), math.Abs(maxValue-fundValue))
	if window != 0 {
		return max(0.0, min(1-distance/window, 1.0))
	}
	return 0.0
}
