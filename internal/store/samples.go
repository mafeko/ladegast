package store

import (
	"encoding/binary"
	"encoding/json"
	"time"

	bolt "go.etcd.io/bbolt"

	"github.com/mafeko/ladegast/internal/evcc"
)

// sampleKey is the big-endian unix-nano timestamp, so bbolt's key order is
// chronological.
func sampleKey(t time.Time) []byte {
	k := make([]byte, 8)
	binary.BigEndian.PutUint64(k, uint64(t.UnixNano()))
	return k
}

type sampleJSON struct {
	Time         time.Time          `json:"t"`
	BatterySoc   float64            `json:"soc"`
	PrioritySoc  float64            `json:"prio"`
	ChargePowerW map[string]float64 `json:"p"`
}

// AddSample stores one EVCC state sample.
func (s *Store) AddSample(sm evcc.Sample) error {
	data, err := json.Marshal(sampleJSON{sm.Time, sm.BatterySoc, sm.PrioritySoc, sm.ChargePowerW})
	if err != nil {
		return err
	}
	return s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket([]byte(bucketSamples)).Put(sampleKey(sm.Time), data)
	})
}

// Samples returns stored samples with from <= Time <= to, oldest first.
func (s *Store) Samples(from, to time.Time) ([]evcc.Sample, error) {
	var out []evcc.Sample
	err := s.db.View(func(tx *bolt.Tx) error {
		c := tx.Bucket([]byte(bucketSamples)).Cursor()
		end := sampleKey(to)
		for k, v := c.Seek(sampleKey(from)); k != nil && string(k) <= string(end); k, v = c.Next() {
			var j sampleJSON
			if err := json.Unmarshal(v, &j); err != nil {
				return err
			}
			out = append(out, evcc.Sample{Time: j.Time, BatterySoc: j.BatterySoc, PrioritySoc: j.PrioritySoc, ChargePowerW: j.ChargePowerW})
		}
		return nil
	})
	return out, err
}
