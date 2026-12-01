package store

import (
	"testing"
	"time"

	"github.com/mafeko/ladegast/internal/evcc"
)

func TestSamplesRoundTripRange(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		if err := st.AddSample(evcc.Sample{Time: base.Add(time.Duration(i) * time.Minute), BatterySoc: float64(i), PrioritySoc: 80,
			ChargePowerW: map[string]float64{"v": 1000}}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := st.Samples(base.Add(time.Minute), base.Add(3*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].BatterySoc != 1 || got[2].BatterySoc != 3 || got[0].ChargePowerW["v"] != 1000 {
		t.Fatalf("got %+v", got)
	}
}
