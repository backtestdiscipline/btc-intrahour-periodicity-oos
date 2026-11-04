package study

import (
	"math"
	"testing"
	"time"
)

func TestWeekBootstrap(t *testing.T) {
	var hours []HourProfile
	for i := 0; i < 3; i++ {
		h := HourProfile{Start: time.Date(2025, 1, 1+i*7, 0, 0, 0, 0, time.UTC)}
		for j := range h.Values {
			h.Values[j] = 1
		}
		hours = append(hours, h)
	}
	a, e := WeekBootstrap(hours)
	if e != nil || a.Estimate != 0 || a.Lower95 != 0 || a.Weeks != 3 {
		t.Fatal(a, e)
	}
	b, e := WeekBootstrap(hours)
	if e != nil || a != b {
		t.Fatal("non-deterministic", a, b, e)
	}
}
func TestWeekBootstrapHourWeight(t *testing.T) {
	var hours []HourProfile
	for i := 0; i < 3; i++ {
		h := HourProfile{Start: time.Date(2024, 12, 30, 0, 0, 0, 0, time.UTC).Add(time.Duration(i) * time.Hour)}
		for j := range h.Values {
			h.Values[j] = 1
		}
		hours = append(hours, h)
	}
	h := HourProfile{Start: time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)}
	for j := range h.Values {
		h.Values[j] = 59. / 60
	}
	h.Values[0] = 119. / 60
	hours = append(hours, h)
	v, e := WeekBootstrap(hours)
	if e != nil || v.Weeks != 2 || math.Abs(v.Estimate-0.25) > 1e-12 {
		t.Fatal(v, e)
	}
}
func TestWeekBootstrapRejectsInvalid(t *testing.T) {
	h := HourProfile{Start: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}
	if _, e := WeekBootstrap([]HourProfile{h}); e == nil {
		t.Fatal("invalid profile accepted")
	}
}
func TestISOWeekBoundaryAndPercentile(t *testing.T) {
	makeHour := func(ti time.Time, first float64) HourProfile {
		h := HourProfile{Start: ti}
		h.Values[0] = first
		for j := 1; j < 60; j++ {
			h.Values[j] = (60 - first) / 59
		}
		return h
	}
	h := []HourProfile{makeHour(time.Date(2024, 12, 30, 0, 0, 0, 0, time.UTC), 1), makeHour(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), 1), makeHour(time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC), 2)}
	v, e := WeekBootstrap(h)
	if e != nil || v.Weeks != 2 || v.Hours != 3 || math.Abs(v.Lower95) > 1e-12 {
		t.Fatal(v, e)
	}
}
