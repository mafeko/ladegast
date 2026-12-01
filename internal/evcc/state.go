package evcc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Snapshot is the part of EVCC's GET /api/state Ladegast needs to decide
// whether PV power went into the house battery or the car.
type Snapshot struct {
	Time        time.Time
	BatterySoc  float64 // percent
	PrioritySoc float64 // percent: below this SoC EVCC prefers charging the battery
	// ChargePowerW maps EVCC vehicle name to current charge power in watts.
	ChargePowerW map[string]float64
}

// State fetches a Snapshot. ok is false when the site has no battery (no
// SoC reported), in which case there is nothing to correct.
func (c *Client) State(ctx context.Context) (snap Snapshot, ok bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/state", nil)
	if err != nil {
		return Snapshot{}, false, err
	}
	resp, err := c.do(req)
	if err != nil {
		return Snapshot{}, false, err
	}
	defer resp.Body.Close()

	var raw struct {
		PrioritySoc float64         `json:"prioritySoc"`
		BatterySoc  *float64        `json:"batterySoc"`
		Battery     json.RawMessage `json:"battery"`
		Loadpoints  []struct {
			VehicleName string  `json:"vehicleName"`
			ChargePower float64 `json:"chargePower"`
		} `json:"loadpoints"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return Snapshot{}, false, fmt.Errorf("decode state response: %w", err)
	}
	// EVCC versions differ: top-level batterySoc, or battery.soc (object),
	// or battery[].soc (array of devices).
	soc := raw.BatterySoc
	if soc == nil && len(raw.Battery) > 0 {
		var obj struct {
			Soc *float64 `json:"soc"`
		}
		if json.Unmarshal(raw.Battery, &obj) == nil {
			soc = obj.Soc
		} else {
			var arr []struct {
				Soc *float64 `json:"soc"`
			}
			if json.Unmarshal(raw.Battery, &arr) == nil && len(arr) > 0 {
				soc = arr[0].Soc
			}
		}
	}
	if soc == nil {
		return Snapshot{}, false, nil
	}
	snap = Snapshot{
		Time:         time.Now(),
		BatterySoc:   *soc,
		PrioritySoc:  raw.PrioritySoc,
		ChargePowerW: map[string]float64{},
	}
	for _, lp := range raw.Loadpoints {
		if lp.VehicleName != "" && lp.ChargePower > 0 {
			snap.ChargePowerW[lp.VehicleName] += lp.ChargePower
		}
	}
	return snap, true, nil
}
