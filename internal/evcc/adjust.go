package evcc

import (
	"sort"
	"time"
)

// Sample is a stored Snapshot, used to correct a session's solar share.
type Sample = Snapshot

// AdjustForBatteryPriority lowers each session's SolarPercentage by the
// share of its charging energy that happened while the house battery was
// below EVCC's prioritySoc. In that state EVCC sends PV surplus to the
// battery first, so energy EVCC books as "solar" for the car would have
// filled the battery and must be bought back from the grid later - for
// guest billing it counts as grid energy.
//
// Per sample, the car's energy is approximated by chargePower × time to the
// next sample (capped at maxGap so missed samples don't stretch). Sessions
// without usable samples keep EVCC's value unchanged. samples must be
// sorted by Time ascending.
func AdjustForBatteryPriority(sessions []Session, samples []Sample, maxGap time.Duration) []Session {
	out := make([]Session, len(sessions))
	copy(out, sessions)
	for i, s := range out {
		if s.SolarPercentage == nil || *s.SolarPercentage <= 0 {
			continue
		}
		lo := sort.Search(len(samples), func(j int) bool { return !samples[j].Time.Before(s.Created) })
		var total, blocked float64
		for j := lo; j < len(samples) && !samples[j].Time.After(s.Finished); j++ {
			end := s.Finished
			if j+1 < len(samples) && samples[j+1].Time.Before(end) {
				end = samples[j+1].Time
			}
			dt := end.Sub(samples[j].Time)
			if dt > maxGap {
				dt = maxGap
			}
			w := samples[j].ChargePowerW[s.Vehicle] * dt.Seconds()
			if w <= 0 {
				continue
			}
			total += w
			if samples[j].BatterySoc < samples[j].PrioritySoc {
				blocked += w
			}
		}
		if total == 0 || blocked == 0 {
			continue
		}
		adj := *s.SolarPercentage * (1 - blocked/total)
		out[i].SolarPercentage = &adj
	}
	return out
}
