package scoring

import (
	"math"
	"testing"
)

func TestRangeScore(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		min, max float64
		want     float64
	}{
		{"inside range", 2018, 2015, 2020, 1.0},
		{"outside range", 2014, 2020, 2023, 0.0},
		{"one year above", 2013, 2010, 2012, 0.5},
		{"two years below", 2017, 2019, 2021, 0.0},
		{"far below", 1990, 2015, 2025, 0.0},
		{"zero width range, hit", 2007, 2007, 2007, 1.0},
		{"zero width range, one year above", 2009, 2008, 2008, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rangeScore(tt.value, tt.min, tt.max)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("RangeScore() got = %v, want %v", got, tt.want)
			}
		})
	}
}
