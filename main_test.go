package main

import (
	"testing"
)

func TestParseDurationString(t *testing.T) {
	cases := []struct{
		in string
		want float64
		ok bool
	}{
		{"12.345", 12.345, true},
		{"  0.500 \n", 0.5, true},
		{"", 0, false},
		{"notanumber", 0, false},
	}

	for _, c := range cases {
		got, err := parseDurationString(c.in)
		if c.ok && err != nil {
			t.Fatalf("parseDurationString(%q) unexpected error: %v", c.in, err)
		}
		if !c.ok && err == nil {
			t.Fatalf("parseDurationString(%q) expected error", c.in)
		}
		if c.ok && got != c.want {
			t.Fatalf("parseDurationString(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestCompareSemVer(t *testing.T) {
	cases := []struct{
		a, b string
		want int
	}{
		{"1.2.3", "1.2.3", 0},
		{"1.2.4", "1.2.3", 1},
		{"1.2.3", "1.3.0", -1},
		{"2.0", "1.9.9", 1},
		{"1.2.3-alpha", "1.2.3", 0}, // parser ignores suffix
	}
	for _, c := range cases {
		got := compareSemVer(c.a, c.b)
		if got != c.want {
			t.Fatalf("compareSemVer(%q,%q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
