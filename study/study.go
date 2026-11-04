// Package study owns source interpretation, evaluation, and semantic verification.
package study

import (
	"encoding/json"
	"fmt"
	"path"
	"research-platform/seal"
	"sort"
	"strings"
	"time"
)

type Evaluation struct {
	Outcome seal.TerminalOutcome
	Payload []byte
}
type Verification struct {
	Status string `json:"status"`
	Notes  string `json:"notes"`
}
type SourceCoverage struct {
	Path           string       `json:"path"`
	Month          string       `json:"month"`
	Rows           DecodeReport `json:"rows"`
	MissingMinutes int          `json:"missing_minutes"`
}
type HourExclusion struct {
	Start  time.Time `json:"start"`
	Reason string    `json:"reason"`
}
type Result struct {
	Version       string           `json:"version"`
	Sources       []SourceCoverage `json:"sources"`
	SourceRows    int              `json:"source_rows"`
	AcceptedRows  int              `json:"accepted_rows"`
	MalformedRows int              `json:"malformed_rows"`
	EligibleHours int              `json:"eligible_hours"`
	ExcludedHours []HourExclusion  `json:"excluded_hours"`
	HourCounts    [24]int          `json:"hour_counts"`
	Profile       [60]float64      `json:"profile"`
	ByHour        [24][60]float64  `json:"by_hour"`
	Inference     *BootstrapResult `json:"inference"`
	Verdict       string           `json:"verdict"`
}

// Evaluate uses declared monthly archive names as release identities: Binance
// specifies milliseconds before 2025 and microseconds from 2025 onward.
func Evaluate(in Inputs) (Evaluation, error) {
	fail := func(e error) (Evaluation, error) {
		b, _ := json.Marshal(struct {
			Error string `json:"error"`
		}{e.Error()})
		return Evaluation{Outcome: seal.TechnicalFailure, Payload: b}, nil
	}
	if len(in.Sources) == 0 || len(in.Sources) > 100 {
		return fail(fmt.Errorf("invalid number of source archives"))
	}
	refs := append([]seal.ArtifactRef(nil), in.Sources...)
	sort.Slice(refs, func(i, j int) bool { return path.Base(refs[i].Path) < path.Base(refs[j].Path) })
	var all []Candle
	var out Result
	out.Version = "intrahour-result/v1"
	out.Sources = []SourceCoverage{}
	out.ExcludedHours = []HourExclusion{}
	var start, end time.Time
	for i, ref := range refs {
		name := path.Base(ref.Path)
		if !strings.HasPrefix(name, "BTCUSDT-1m-") || !strings.HasSuffix(name, ".zip") {
			return fail(fmt.Errorf("invalid monthly archive name: %s", name))
		}
		month, err := time.Parse("2006-01", strings.TrimSuffix(strings.TrimPrefix(name, "BTCUSDT-1m-"), ".zip"))
		if err != nil || month.Year() < 2017 || month.Year() > 2100 {
			return fail(fmt.Errorf("invalid archive month: %s", name))
		}
		if i == 0 {
			start = month
		} else if !month.Equal(end) {
			return fail(fmt.Errorf("duplicate or nonconsecutive archive month: %s", name))
		}
		end = month.AddDate(0, 1, 0)
		c, d, err := ReadArchive(in, ref, month.Year() >= 2025)
		if err != nil {
			return fail(fmt.Errorf("%s: %w", name, err))
		}
		if c[0].Time.Before(month) || !c[len(c)-1].Time.Before(end) {
			return fail(fmt.Errorf("%s: candle outside source month", name))
		}
		for _, defect := range d.Excluded {
			if defect.Time.Before(month) || !defect.Time.Before(end) {
				return fail(fmt.Errorf("%s: excluded row outside source month", name))
			}
		}
		missing := int(end.Sub(month)/time.Minute) - d.Total
		if missing < 0 {
			return fail(fmt.Errorf("%s: too many rows", name))
		}
		out.Sources = append(out.Sources, SourceCoverage{ref.Path, month.Format("2006-01"), d, missing})
		out.SourceRows += d.Total
		out.AcceptedRows += d.Accepted
		out.MalformedRows += len(d.Excluded)
		all = append(all, c...)
	}
	h, _, err := Profiles(all)
	if err != nil {
		return fail(err)
	}
	out.EligibleHours = len(h)
	valid := make(map[time.Time]bool, len(h))
	available := make(map[time.Time]bool, len(all))
	for _, c := range all {
		available[c.Time] = true
	}
	for _, p := range h {
		valid[p.Start] = true
		hour := p.Start.Hour()
		out.HourCounts[hour]++
		for j, v := range p.Values {
			out.Profile[j] += v
			out.ByHour[hour][j] += v
		}
	}
	for t := start; t.Before(end); t = t.Add(time.Hour) {
		if valid[t] {
			continue
		}
		reason := "zero_denominator"
		if !available[t.Add(-time.Minute)] {
			reason = "missing_preceding_close"
		} else {
			for j := 0; j < 60; j++ {
				if !available[t.Add(time.Duration(j)*time.Minute)] {
					reason = "missing_candle"
					break
				}
			}
		}
		out.ExcludedHours = append(out.ExcludedHours, HourExclusion{t, reason})
	}
	if len(h) > 0 {
		for j := 0; j < 60; j++ {
			out.Profile[j] /= float64(len(h))
			for k := 0; k < 24; k++ {
				if out.HourCounts[k] > 0 {
					out.ByHour[k][j] /= float64(out.HourCounts[k])
				}
			}
		}
	}
	out.Verdict = "incomplete"
	outcome := seal.Incomplete
	completeGroups := true
	for _, n := range out.HourCounts {
		if n == 0 {
			completeGroups = false
		}
	}
	if len(h) > 0 && completeGroups {
		b, e := WeekBootstrap(h)
		if e == nil {
			out.Inference = &b
			out.Verdict = "insufficient_evidence"
			if b.Lower95 > 0 {
				out.Verdict = "positive_evidence"
			}
			outcome = seal.Complete
		}
	}
	payload, err := json.Marshal(out)
	if err != nil {
		return fail(err)
	}
	return Evaluation{Outcome: outcome, Payload: payload}, nil
}
