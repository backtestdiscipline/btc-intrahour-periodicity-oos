package study

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"research-platform/seal"
	"research-platform/spec"
	"strings"
	"testing"
	"time"
)

func bound(t *testing.T, root, name string, b []byte) seal.ArtifactRef {
	t.Helper()
	if e := os.WriteFile(filepath.Join(root, name), b, 0600); e != nil {
		t.Fatal(e)
	}
	return seal.ArtifactRef{Path: name, SHA256: spec.SHA256(b), Size: int64(len(b)), Role: "source", MediaType: "application/zip", Producer: "source_manifest"}
}
func TestEvaluateSynthetic(t *testing.T) {
	root := t.TempDir()
	w, e := seal.OpenWorkspace(root)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	name := "BTCUSDT-1m-2020-10.zip"
	var csv strings.Builder
	start := time.Date(2020, 10, 1, 0, 0, 0, 0, time.UTC)
	logp := math.Log(100)
	for i := 0; i < 31*24*60; i++ {
		tm := start.Add(time.Duration(i) * time.Minute)
		if i > 0 {
			if tm.Minute() == 0 {
				logp += .002
			} else {
				logp += .001
			}
		}
		p := math.Exp(logp)
		ts := tm.UnixMilli()
		fmt.Fprintf(&csv, "%d,%.12f,%.12f,%.12f,%.12f,0,%d,0,0,0,0,0\n", ts, p, p, p, p, ts+59999)
	}
	ref := bound(t, root, name, makeArchive(t, strings.TrimSuffix(name, ".zip")+".csv", csv.String()))
	in := NewInputs(w, []seal.ArtifactRef{ref})
	a, e := Evaluate(in)
	if e != nil || a.Outcome != seal.Complete {
		t.Fatal(a.Outcome, string(a.Payload), e)
	}
	b, e := Evaluate(in)
	if e != nil || string(a.Payload) != string(b.Payload) {
		t.Fatal("non deterministic", e)
	}
	var result Result
	if e = json.Unmarshal(a.Payload, &result); e != nil {
		t.Fatal(e)
	}
	if result.EligibleHours != 743 || len(result.Profile) != 60 || len(result.ByHour) != 24 || result.Inference == nil || math.Abs(result.Inference.Estimate-60./61) > 1e-8 {
		t.Fatal(result.EligibleHours, result.Inference)
	}
	for j, v := range result.Profile {
		want := 60. / 61
		if j == 0 {
			want = 120. / 61
		}
		if math.Abs(v-want) > 1e-8 || math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatal("unexpected profile", j, v)
		}
	}
	for k := 0; k < 24; k++ {
		if result.HourCounts[k] == 0 {
			t.Fatal("missing hour group", k)
		}
		for _, v := range result.ByHour[k] {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatal("nonfinite")
			}
		}
	}
	v, e := Verify(in, a.Payload)
	if e != nil || v.Status != "PASS" {
		t.Fatalf("verification: %+v %v", v, e)
	}
	truncated, e := Verify(in, a.Payload[:len(a.Payload)-1])
	if e != nil || truncated.Status != "FAIL" {
		t.Fatal("truncated result accepted", truncated, e)
	}
	v2, e := Verify(in, a.Payload)
	if e != nil || v != v2 {
		t.Fatal("verification not deterministic")
	}
	changes := []func(*Result){func(x *Result) { x.Profile[0] += .1 }, func(x *Result) { x.EligibleHours++ }, func(x *Result) { x.ByHour[17][22] += .1 }, func(x *Result) { x.Inference.Estimate += .1 }, func(x *Result) { x.Inference.Lower95 += .1 }, func(x *Result) { x.Verdict = "incorrect" }, func(x *Result) { x.SourceRows++ }}
	for i, change := range changes {
		var x Result
		if e := json.Unmarshal(a.Payload, &x); e != nil {
			t.Fatal(e)
		}
		change(&x)
		data, e := json.Marshal(x)
		if e != nil {
			t.Fatal(e)
		}
		v, e := Verify(in, data)
		if e != nil || v.Status != "FAIL" {
			t.Fatalf("mutation %d accepted: %+v %v", i, v, e)
		}
	}
	if e = os.WriteFile(filepath.Join(root, name), []byte("altered"), 0600); e != nil {
		t.Fatal(e)
	}
	v, e = Verify(in, a.Payload)
	if e != nil || v.Status != "FAIL" {
		t.Fatal("invalid source verified", v, e)
	}
	bad, e := Evaluate(in)
	if e != nil || bad.Outcome != seal.TechnicalFailure {
		t.Fatal("changed source accepted", bad, e)
	}
}
func TestEvaluateMalformedSource(t *testing.T) {
	root := t.TempDir()
	w, e := seal.OpenWorkspace(root)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	name := "BTCUSDT-1m-2020-10.zip"
	r := bound(t, root, name, makeArchive(t, strings.TrimSuffix(name, ".zip")+".csv", "not,candle\n"))
	v, e := Evaluate(NewInputs(w, []seal.ArtifactRef{r}))
	if e != nil || v.Outcome != seal.TechnicalFailure {
		t.Fatal(v, e)
	}
}
func TestHistoricalIntegration(t *testing.T) {
	root := ".."
	if _, e := os.Stat(filepath.Join(root, "data/BTCUSDT-1m-2020-10.zip")); e != nil {
		t.Skip("historical files unavailable")
	}
	w, e := seal.OpenWorkspace(root)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	var refs []seal.ArtifactRef
	for y, m := 2020, 10; y < 2021 || m <= 5; {
		n := fmt.Sprintf("BTCUSDT-1m-%04d-%02d.zip", y, m)
		p := "data/historical/" + n
		if y == 2020 && m == 10 {
			p = "data/" + n
		}
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		refs = append(refs, seal.ArtifactRef{Path: p, SHA256: spec.SHA256(b), Size: int64(len(b)), Role: "source", MediaType: "application/zip", Producer: "source_manifest"})
		m++
		if m == 13 {
			y++
			m = 1
		}
	}
	eval, e := Evaluate(NewInputs(w, refs))
	if e != nil || eval.Outcome != seal.Complete {
		t.Fatal(eval.Outcome, string(eval.Payload), e)
	}
	verification, e := Verify(NewInputs(w, refs), eval.Payload)
	if e != nil || verification.Status != "PASS" {
		t.Fatal("historical semantic verification", verification, e)
	}
	var actual Result
	if e = json.Unmarshal(eval.Payload, &actual); e != nil {
		t.Fatal(e)
	}
	var expected struct {
		Profile [60]float64     `json:"profile"`
		ByHour  [24][60]float64 `json:"by_hour"`
	}
	b, e := os.ReadFile(filepath.Join(root, "explore/historical-profile.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &expected); e != nil {
		t.Fatal(e)
	}
	if actual.SourceRows != 348967 || actual.MalformedRows != 3 || actual.EligibleHours != 5809 || len(actual.ExcludedHours) != 23 {
		t.Fatal("coverage mismatch", actual.SourceRows, actual.MalformedRows, actual.EligibleHours, len(actual.ExcludedHours))
	}
	for j := 0; j < 60; j++ {
		if math.Abs(actual.Profile[j]-expected.Profile[j]) > 1e-12 {
			t.Fatal("profile", j)
		}
		for h := 0; h < 24; h++ {
			if math.Abs(actual.ByHour[h][j]-expected.ByHour[h][j]) > 1e-12 {
				t.Fatal("hour profile", h, j)
			}
		}
	}
}
