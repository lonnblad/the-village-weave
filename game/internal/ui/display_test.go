package ui

import (
	"math"
	"testing"
)

// The design screen scales uniformly to fit the window, and grows in one
// direction when the window's shape differs from 1280×800.
func TestFit(t *testing.T) {
	tests := []struct {
		pw, ph  int
		s, w, h float64
	}{
		{1280, 800, 1, 1280, 800},
		{1920, 1200, 1.5, 1280, 800},         // same shape, bigger
		{2560, 1080, 1.35, 2560 / 1.35, 800}, // wider
		{1024, 1024, 0.8, 1280, 1280},        // taller
	}
	for _, tt := range tests {
		d := fit(tt.pw, tt.ph)
		if math.Abs(d.s-tt.s) > 1e-9 || math.Abs(d.w-tt.w) > 1e-9 || math.Abs(d.h-tt.h) > 1e-9 {
			t.Errorf("fit(%d, %d) = scale %v, %v × %v; want %v, %v × %v", tt.pw, tt.ph, d.s, d.w, d.h, tt.s, tt.w, tt.h)
		}
	}
}
