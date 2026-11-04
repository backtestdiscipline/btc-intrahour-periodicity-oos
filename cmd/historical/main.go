// Historical reconstruction is exploratory and does not evaluate the validation sample.
package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"github.com/backtestdiscipline/btc-intrahour-periodicity-oos/study"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type monthReport struct {
	Archive        string             `json:"archive"`
	Rows           study.DecodeReport `json:"rows"`
	MissingMinutes int                `json:"missing_minutes"`
	EligibleHours  int                `json:"eligible_hours"`
	ExcludedHours  int                `json:"excluded_hours"`
}
type excludedHour struct {
	Start  time.Time `json:"start"`
	Reason string    `json:"reason"`
}
type output struct {
	Months         []monthReport   `json:"months"`
	HourExclusions []excludedHour  `json:"hour_exclusions"`
	Period         string          `json:"period"`
	InputCandles   int             `json:"input_candles"`
	EligibleHours  int             `json:"eligible_hours"`
	ZeroHours      int             `json:"zero_hours"`
	ExcludedHours  int             `json:"excluded_hours"`
	MissingMinutes int             `json:"missing_minutes"`
	HourCounts     [24]int         `json:"hour_counts"`
	Profile        [60]float64     `json:"profile"`
	ByHour         [24][60]float64 `json:"by_hour"`
}

func run() error {
	var candles []study.Candle
	var months []monthReport
	for y, m := 2020, 10; y < 2021 || m <= 5; {
		name := fmt.Sprintf("BTCUSDT-1m-%04d-%02d.zip", y, m)
		p := filepath.Join("data", "historical", name)
		if y == 2020 && m == 10 {
			p = filepath.Join("data", name)
		}
		z, e := zip.OpenReader(p)
		if e != nil {
			return e
		}
		if len(z.File) != 1 || z.File[0].Name != strings.TrimSuffix(name, ".zip")+".csv" || z.File[0].UncompressedSize64 > 10000000 {
			z.Close()
			return fmt.Errorf("unexpected zip structure: %s", name)
		}
		f, e := z.File[0].Open()
		if e != nil {
			z.Close()
			return e
		}
		c, d, e := study.DecodeDetailed(io.LimitReader(f, 10000001), false)
		ce := f.Close()
		ze := z.Close()
		if e != nil {
			return fmt.Errorf("%s: %w", name, e)
		}
		if ce != nil {
			return ce
		}
		if ze != nil {
			return ze
		}
		start := time.Date(y, time.Month(m), 1, 0, 0, 0, 0, time.UTC)
		end := start.AddDate(0, 1, 0)
		if c[0].Time.Before(start) || !c[len(c)-1].Time.Before(end) {
			return fmt.Errorf("%s: incomplete month", name)
		}
		months = append(months, monthReport{Archive: name, Rows: d, MissingMinutes: int(end.Sub(start)/time.Minute) - d.Total})
		candles = append(candles, c...)
		m++
		if m == 13 {
			m = 1
			y++
		}
	}
	h, z, e := study.Profiles(candles)
	if e != nil {
		return e
	}
	o := output{Period: "2020-10-01/2021-05-31 UTC", InputCandles: len(candles), EligibleHours: len(h), ZeroHours: z}
	o.Months = months
	o.MissingMinutes = 243*24*60 - len(candles)
	present := make(map[time.Time]bool, len(candles))
	for _, c := range candles {
		present[c.Time] = true
	}
	valid := make(map[time.Time]bool, len(h))
	for _, v := range h {
		valid[v.Start] = true
	}
	start := time.Date(2020, 10, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2021, 6, 1, 0, 0, 0, 0, time.UTC)
	for t := start; t.Before(end); t = t.Add(time.Hour) {
		idx := int(t.Month()) - 10
		if t.Year() == 2021 {
			idx = int(t.Month()) + 2
		}
		if valid[t] {
			o.Months[idx].EligibleHours++
			continue
		}
		o.Months[idx].ExcludedHours++
		reason := "zero_denominator"
		if !present[t.Add(-time.Minute)] {
			reason = "missing_preceding_close"
		} else {
			for j := 0; j < 60; j++ {
				if !present[t.Add(time.Duration(j)*time.Minute)] {
					reason = "missing_candle"
					break
				}
			}
		}
		o.HourExclusions = append(o.HourExclusions, excludedHour{t, reason})
	}
	o.ExcludedHours = 243*24 - len(h) - z
	for _, v := range h {
		k := v.Start.Hour()
		o.HourCounts[k]++
		for j, x := range v.Values {
			o.Profile[j] += x
			o.ByHour[k][j] += x
		}
	}
	if len(h) == 0 {
		return fmt.Errorf("no eligible hours")
	}
	for j := range o.Profile {
		o.Profile[j] /= float64(len(h))
		for k := range o.ByHour {
			if o.HourCounts[k] == 0 {
				return fmt.Errorf("empty hour group")
			}
			o.ByHour[k][j] /= float64(o.HourCounts[k])
		}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(o)
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
