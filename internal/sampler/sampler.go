// Package sampler periodically records EVCC's battery state while a vehicle
// is charging, so billing can tell PV energy that went to the car from PV
// energy that would otherwise have charged the house battery.
package sampler

import (
	"context"
	"log"
	"time"

	"github.com/mafeko/ladegast/internal/evcc"
)

type StateSource interface {
	State(ctx context.Context) (evcc.Snapshot, bool, error)
}

type SampleSink interface {
	AddSample(evcc.Sample) error
}

// Run samples every interval until ctx is done. Only samples taken while at
// least one vehicle is charging are stored; this keeps the database tiny.
func Run(ctx context.Context, src StateSource, sink SampleSink, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := Once(ctx, src, sink); err != nil {
				log.Printf("sampler: %v", err)
			}
		}
	}
}

// Once takes and (if relevant) stores a single sample.
func Once(ctx context.Context, src StateSource, sink SampleSink) error {
	snap, ok, err := src.State(ctx)
	if err != nil || !ok || len(snap.ChargePowerW) == 0 {
		return err
	}
	return sink.AddSample(snap)
}
