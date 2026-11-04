package study

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// BootstrapResult summarizes the one-sided cluster bootstrap; it is not a study verdict by itself.
type BootstrapResult struct {
	Estimate float64 `json:"estimate"`
	Lower95  float64 `json:"lower95"`
	Weeks    int     `json:"weeks"`
	Hours    int     `json:"hours"`
}
type weekKey struct{ year, week int }
type weekly struct {
	sum float64
	n   int
}

// WeekBootstrap resamples UTC ISO-week clusters, retaining partial weeks and all
// their hours. The statistic weights eligible hours equally, not weeks equally.
// SplitMix64 is fixed explicitly so replay does not depend on library PRNG changes.
func WeekBootstrap(hours []HourProfile) (BootstrapResult, error) {
	var r BootstrapResult
	blocks := map[weekKey]weekly{}
	order := []weekKey{}
	var last time.Time
	for _, h := range hours {
		if h.Start.Location() != time.UTC || h.Start.Minute() != 0 || h.Start.Second() != 0 || h.Start.Nanosecond() != 0 || (!last.IsZero() && !h.Start.After(last)) {
			return r, fmt.Errorf("hours must be strictly ordered UTC hour starts")
		}
		last = h.Start
		sum := 0.
		for _, v := range h.Values {
			if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
				return r, fmt.Errorf("invalid profile")
			}
			sum += v
		}
		if math.Abs(sum-60) > 1e-9 {
			return r, fmt.Errorf("profile does not sum to 60")
		}
		d := h.Values[0] - (sum-h.Values[0])/59
		y, w := h.Start.ISOWeek()
		k := weekKey{y, w}
		b, ok := blocks[k]
		if !ok {
			order = append(order, k)
		}
		b.sum += d
		b.n++
		blocks[k] = b
		r.Estimate += d
		r.Hours++
	}
	r.Weeks = len(order)
	if r.Hours == 0 || r.Weeks < 2 {
		return r, fmt.Errorf("at least two observed weeks required")
	}
	r.Estimate /= float64(r.Hours)
	var state uint64 = 0x9e3779b97f4a7c15
	next := func() uint64 {
		state += 0x9e3779b97f4a7c15
		z := state
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		return z ^ (z >> 31)
	}
	// Rejection sampling removes modulo bias and fixes the exact stream mapping.
	pick := func(n uint64) uint64 {
		threshold := -n % n
		for {
			x := next()
			if x >= threshold {
				return x % n
			}
		}
	}
	draws := make([]float64, 10000)
	for i := range draws {
		sum := 0.
		n := 0
		for j := 0; j < r.Weeks; j++ {
			b := blocks[order[pick(uint64(r.Weeks))]]
			sum += b.sum
			n += b.n
		}
		draws[i] = sum / float64(n)
	}
	sort.Float64s(draws)
	r.Lower95 = draws[499] // nearest rank ceil(.05*10000), one-based.
	return r, nil
}
