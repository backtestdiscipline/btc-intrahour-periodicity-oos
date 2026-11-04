package study

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"path"
	"reflect"
	"sort"
	"strings"
	"time"
)

// Verify rereads the bound source archives and independently computes each
// eligible hour, profiles and resampling. Values are compared at absolute
// tolerance 1e-10; identities, counts and classifications must match exactly.
func Verify(in Inputs, payload []byte) (Verification, error) {
	fail := func(s string) (Verification, error) { return Verification{Status: "FAIL", Notes: s}, nil }
	if len(payload) == 0 || len(payload) > 8<<20 {
		return fail("invalid result size")
	}
	var got Result
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&got); err != nil {
		return fail("invalid result JSON")
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return fail("trailing result data")
	}
	canonical, err := json.Marshal(got)
	if err != nil || !bytes.Equal(canonical, payload) {
		return fail("noncanonical result")
	}
	if len(in.Sources) == 0 || len(in.Sources) > 100 {
		return fail("invalid source set")
	}
	refs := make([]struct {
		p string
		i int
	}, 0, len(in.Sources))
	for i, r := range in.Sources {
		refs = append(refs, struct {
			p string
			i int
		}{path.Base(r.Path), i})
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].p < refs[j].p })
	var expected Result
	expected.Version = "intrahour-result/v1"
	expected.Sources = []SourceCoverage{}
	expected.ExcludedHours = []HourExclusion{}
	prices := map[time.Time]float64{}
	var first, end time.Time
	for i, ref := range refs {
		if !strings.HasPrefix(ref.p, "BTCUSDT-1m-") || !strings.HasSuffix(ref.p, ".zip") {
			return fail("invalid source name")
		}
		m, e := time.Parse("2006-01", strings.TrimSuffix(strings.TrimPrefix(ref.p, "BTCUSDT-1m-"), ".zip"))
		if e != nil || m.Year() < 2017 || m.Year() > 2100 {
			return fail("invalid source month")
		}
		if i == 0 {
			first = m
		} else if !m.Equal(end) {
			return fail("nonconsecutive source months")
		}
		end = m.AddDate(0, 1, 0)
		source := in.Sources[ref.i]
		candles, diag, e := ReadArchive(in, source, m.Year() >= 2025)
		if e != nil {
			return fail("source read or decode failed: " + e.Error())
		}
		if len(candles) == 0 || candles[0].Time.Before(m) || !candles[len(candles)-1].Time.Before(end) {
			return fail("source time outside month")
		}
		for _, d := range diag.Excluded {
			if d.Time.Before(m) || !d.Time.Before(end) {
				return fail("excluded source time outside month")
			}
		}
		n := int(end.Sub(m)/time.Minute) - diag.Total
		if n < 0 {
			return fail("excess source rows")
		}
		expected.Sources = append(expected.Sources, SourceCoverage{source.Path, m.Format("2006-01"), diag, n})
		expected.SourceRows += diag.Total
		expected.AcceptedRows += diag.Accepted
		expected.MalformedRows += len(diag.Excluded)
		for _, c := range candles {
			if _, exists := prices[c.Time]; exists {
				return fail("duplicate source time")
			}
			prices[c.Time] = c.Close
		}
	}
	type block struct {
		sum float64
		n   int
	}
	var weeks []block
	var weekID string
	total := 0.0
	for hour := first; hour.Before(end); hour = hour.Add(time.Hour) {
		prev, ok := prices[hour.Add(-time.Minute)]
		reason := ""
		if !ok {
			reason = "missing_preceding_close"
		}
		var a [60]float64
		sum := 0.0
		if reason == "" {
			for j := 0; j < 60; j++ {
				p, exists := prices[hour.Add(time.Duration(j)*time.Minute)]
				if !exists {
					reason = "missing_candle"
					break
				}
				a[j] = math.Abs(math.Log(p) - math.Log(prev))
				sum += a[j]
				prev = p
			}
		}
		if reason == "" && sum == 0 {
			reason = "zero_denominator"
		}
		if reason != "" {
			expected.ExcludedHours = append(expected.ExcludedHours, HourExclusion{hour, reason})
			continue
		}
		if math.IsNaN(sum) || math.IsInf(sum, 0) {
			return fail("nonfinite returns")
		}
		expected.EligibleHours++
		hr := hour.Hour()
		expected.HourCounts[hr]++
		var normalized [60]float64
		sumNormalized := 0.0
		for j := 0; j < 60; j++ {
			normalized[j] = 60 * a[j] / sum
			sumNormalized += normalized[j]
			expected.Profile[j] += normalized[j]
			expected.ByHour[hr][j] += normalized[j]
		}
		contrast := normalized[0] - (sumNormalized-normalized[0])/59
		total += contrast
		y, w := hour.ISOWeek()
		id := fmt.Sprintf("%04d-%02d", y, w)
		if id != weekID {
			weeks = append(weeks, block{})
			weekID = id
		}
		weeks[len(weeks)-1].sum += contrast
		weeks[len(weeks)-1].n++
	}
	if expected.EligibleHours > 0 {
		for j := 0; j < 60; j++ {
			expected.Profile[j] /= float64(expected.EligibleHours)
			for h := 0; h < 24; h++ {
				if expected.HourCounts[h] > 0 {
					expected.ByHour[h][j] /= float64(expected.HourCounts[h])
				}
			}
		}
	}
	expected.Verdict = "incomplete"
	complete := expected.EligibleHours > 0
	for _, n := range expected.HourCounts {
		if n == 0 {
			complete = false
		}
	}
	if complete && len(weeks) >= 2 {
		estimate := total / float64(expected.EligibleHours)
		samples := make([]float64, 10000)
		state := uint64(0x9e3779b97f4a7c15)
		n := uint64(len(weeks))
		threshold := -n % n
		for i := 0; i < len(samples); i++ {
			s := 0.
			count := 0
			for j := 0; j < len(weeks); j++ {
				var v uint64
				for {
					state += 0x9e3779b97f4a7c15
					v = state
					v = (v ^ (v >> 30)) * 0xbf58476d1ce4e5b9
					v = (v ^ (v >> 27)) * 0x94d049bb133111eb
					v ^= v >> 31
					if v >= threshold {
						break
					}
				}
				b := weeks[v%n]
				s += b.sum
				count += b.n
			}
			samples[i] = s / float64(count)
		}
		sort.Float64s(samples)
		expected.Inference = &BootstrapResult{Estimate: estimate, Lower95: samples[499], Weeks: len(weeks), Hours: expected.EligibleHours}
		expected.Verdict = "insufficient_evidence"
		if samples[499] > 0 {
			expected.Verdict = "positive_evidence"
		}
	}
	if got.Version != expected.Version || got.SourceRows != expected.SourceRows || got.AcceptedRows != expected.AcceptedRows || got.MalformedRows != expected.MalformedRows || got.EligibleHours != expected.EligibleHours || got.HourCounts != expected.HourCounts || got.Verdict != expected.Verdict || !reflect.DeepEqual(got.Sources, expected.Sources) || !reflect.DeepEqual(got.ExcludedHours, expected.ExcludedHours) {
		return fail("source coverage, eligibility, or verdict mismatch")
	}
	closeEnough := func(a, b float64) bool { return !math.IsNaN(a) && !math.IsInf(a, 0) && math.Abs(a-b) <= 1e-10 }
	for j := 0; j < 60; j++ {
		if !closeEnough(got.Profile[j], expected.Profile[j]) {
			return fail("overall profile mismatch")
		}
		for h := 0; h < 24; h++ {
			if !closeEnough(got.ByHour[h][j], expected.ByHour[h][j]) {
				return fail("hour-of-day profile mismatch")
			}
		}
	}
	if (got.Inference == nil) != (expected.Inference == nil) {
		return fail("inference presence mismatch")
	}
	if got.Inference != nil {
		a, b := got.Inference, expected.Inference
		if a.Weeks != b.Weeks || a.Hours != b.Hours || !closeEnough(a.Estimate, b.Estimate) || !closeEnough(a.Lower95, b.Lower95) {
			return fail("inference mismatch")
		}
	}
	return Verification{Status: "PASS", Notes: "independent source and scientific reconstruction agrees within 1e-10"}, nil
}
