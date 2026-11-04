package study

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func fixture(boost bool) []Candle {
	c := make([]Candle, 121)
	t := time.Date(2024, 12, 31, 23, 59, 0, 0, time.UTC)
	p := 100.0
	for i := range c {
		if i > 0 {
			step := 0.001
			if boost && t.Minute() == 0 {
				step = 0.01
			}
			p *= math.Exp(step)
		}
		c[i] = Candle{t, p}
		t = t.Add(time.Minute)
	}
	return c
}
func TestProfiles(t *testing.T) {
	for _, boost := range []bool{false, true} {
		h, z, e := Profiles(fixture(boost))
		if e != nil || z != 0 || len(h) != 2 {
			t.Fatalf("%v %d %d", e, z, len(h))
		}
		for _, v := range h {
			s := 0.
			for _, x := range v.Values {
				s += x
				if !boost && math.Abs(x-1) > 1e-10 {
					t.Fatal(x)
				}
			}
			if math.Abs(s-60) > 1e-10 {
				t.Fatal(s)
			}
			if boost && v.Values[0] <= v.Values[1] {
				t.Fatal(v.Values)
			}
		}
	}
}
func TestZeroMissingIncomplete(t *testing.T) {
	c := fixture(false)
	for i := range c {
		c[i].Close = 100
	}
	h, z, e := Profiles(c)
	if e != nil || len(h) != 0 || z != 2 {
		t.Fatal(h, z, e)
	}
	c = fixture(false)
	c[10].Time = c[9].Time
	if _, _, e = Profiles(c); e == nil {
		t.Fatal("duplicate accepted")
	}
	h, _, e = Profiles(fixture(false)[:60])
	if e != nil || len(h) != 0 {
		t.Fatal("incomplete hour accepted")
	}
}
func TestDecodeUnits(t *testing.T) {
	for _, unit := range []int64{1000, 1000000} {
		n := int64(1735689600) * unit
		row := fmt.Sprintf("%d,1,2,1,2,1,%d,1,1,1,1,0\n", n, n+60*unit-1)
		if _, e := DecodeCandles(strings.NewReader(row), unit == 1000000); e != nil {
			t.Fatal(e)
		}
		if _, e := DecodeCandles(strings.NewReader(row+row), unit == 1000000); e == nil {
			t.Fatal("duplicate accepted")
		}
		if _, e := DecodeCandles(strings.NewReader(row), unit != 1000000); e == nil {
			t.Fatal("wrong unit accepted")
		}
	}
}

func TestMissingExcludesAffectedHours(t *testing.T) {
	c := fixture(false)
	c = append(c[:10], c[11:]...)
	h, z, e := Profiles(c)
	if e != nil || z != 0 || len(h) != 1 || h[0].Start.Hour() != 1 {
		t.Fatalf("hours %v zeros %d err %v", h, z, e)
	}
	c = fixture(false)
	c = append(c[:60], c[61:]...)
	h, _, e = Profiles(c)
	if e != nil || len(h) != 0 {
		t.Fatalf("missing predecessor: %v %v", h, e)
	}
}

func TestExcludedCloseTimestamp(t *testing.T) {
	s := "1735689600000,1,2,1,2,1,1735689659998,1,1,1,1,0\n1735689660000,1,2,1,2,1,1735689719999,1,1,1,1,0\n"
	c, d, e := DecodeDetailed(strings.NewReader(s), false)
	if e != nil || len(c) != 1 || d.Total != 2 || d.Accepted != 1 || len(d.Excluded) != 1 || d.Excluded[0].Row != 1 {
		t.Fatalf("%v %+v %v", c, d, e)
	}
	if _, _, e = DecodeDetailed(strings.NewReader(s+s), false); e == nil {
		t.Fatal("duplicate across excluded row accepted")
	}
	if _, _, e = DecodeDetailed(strings.NewReader(strings.Replace(s, "1735689600000", "bad", 1)), false); e == nil {
		t.Fatal("bad open accepted")
	}
}
func TestMissingPositionsNoPeak(t *testing.T) {
	for _, index := range []int{0, 1, 10, 60, 61, 120} {
		c := fixture(false)
		c = append(c[:index], c[index+1:]...)
		h, _, e := Profiles(c)
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range h {
			for _, x := range v.Values {
				if math.Abs(x-1) > 1e-9 {
					t.Fatalf("missing %d creates peak %v", index, x)
				}
			}
		}
	}
}

func TestOrderingAndMidnight(t *testing.T) {
	c := fixture(false)
	if c[1].Time.Hour() != 0 || c[1].Time.Day() != 1 {
		t.Fatal("fixture does not cross midnight")
	}
	c[4], c[5] = c[5], c[4]
	if _, _, e := Profiles(c); e == nil {
		t.Fatal("out of order accepted")
	}
	for _, drop := range []int{0, 1, 60, 61} {
		c = fixture(false)
		c = append(c[:drop], c[drop+1:]...)
		h, _, e := Profiles(c)
		if e != nil {
			t.Fatal(e)
		}
		for _, x := range h {
			for _, v := range x.Values {
				if math.Abs(v-1) > 1e-9 {
					t.Fatal("bridged return", drop)
				}
			}
		}
	}
}
func TestMalformedCloseMicroseconds(t *testing.T) {
	row := "1735689600000000,1,2,1,2,1,1735689659999998,1,1,1,1,0\n"
	_, d, e := DecodeDetailed(strings.NewReader(row), true)
	if e == nil {
		t.Fatal("only excluded rows must not form usable source")
	}
	if d.Total != 1 || len(d.Excluded) != 1 || d.Excluded[0].Expected != 1735689659999999 {
		t.Fatalf("%+v", d)
	}
}
