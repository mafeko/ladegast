package evcc

import (
	"math"
	"testing"
	"time"
)

func TestAdjustForBatteryPriority(t *testing.T) {
	start := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	pct := 80.0
	sess := Session{Vehicle: "v", Created: start, Finished: start.Add(4 * time.Minute), ChargedEnergy: 3, SolarPercentage: &pct}
	mk := func(min int, soc float64) Sample {
		return Sample{Time: start.Add(time.Duration(min) * time.Minute), BatterySoc: soc, PrioritySoc: 80,
			ChargePowerW: map[string]float64{"v": 3000}}
	}
	maxGap := 2 * time.Minute

	t.Run("half below priority halves solar", func(t *testing.T) {
		got := AdjustForBatteryPriority([]Session{sess}, []Sample{mk(0, 50), mk(1, 50), mk(2, 90), mk(3, 90)}, maxGap)
		if math.Abs(*got[0].SolarPercentage-40) > 1e-9 {
			t.Fatalf("solar = %v, want 40", *got[0].SolarPercentage)
		}
		if *sess.SolarPercentage != 80 {
			t.Fatal("input session mutated")
		}
	})
	t.Run("battery above priority unchanged", func(t *testing.T) {
		got := AdjustForBatteryPriority([]Session{sess}, []Sample{mk(0, 95), mk(1, 95)}, maxGap)
		if *got[0].SolarPercentage != 80 {
			t.Fatalf("solar = %v, want 80", *got[0].SolarPercentage)
		}
	})
	t.Run("always below priority is all grid", func(t *testing.T) {
		got := AdjustForBatteryPriority([]Session{sess}, []Sample{mk(0, 10), mk(1, 10)}, maxGap)
		if *got[0].SolarPercentage != 0 {
			t.Fatalf("solar = %v, want 0", *got[0].SolarPercentage)
		}
	})
	t.Run("no samples unchanged", func(t *testing.T) {
		got := AdjustForBatteryPriority([]Session{sess}, nil, maxGap)
		if *got[0].SolarPercentage != 80 {
			t.Fatalf("solar = %v, want 80", *got[0].SolarPercentage)
		}
	})
	t.Run("other vehicle samples ignored", func(t *testing.T) {
		other := mk(0, 10)
		other.ChargePowerW = map[string]float64{"x": 3000}
		got := AdjustForBatteryPriority([]Session{sess}, []Sample{other}, maxGap)
		if *got[0].SolarPercentage != 80 {
			t.Fatalf("solar = %v, want 80", *got[0].SolarPercentage)
		}
	})
}
