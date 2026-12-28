package metrictest

import (
	"math"
	"testing"
)

// RequireOne finds exactly one sample matching name + tag pairs and returns it.
func RequireOne(tb testing.TB, s Snapshot, name string, tags ...string) Sample {
	tb.Helper()
	sample, err := s.One(name, tags...)
	if err != nil {
		tb.Fatal(err)
	}
	return sample
}

// RequireFloat64 asserts that a metric's value matches want.
// It uses Snapshot.One, so tag pairs act as a label subset match (helpful with constant tags).
func RequireFloat64(tb testing.TB, s Snapshot, name string, want float64, tags ...string) {
	tb.Helper()
	sample := RequireOne(tb, s, name, tags...)
	got, err := sample.Float64()
	if err != nil {
		tb.Fatal(err)
	}

	if math.IsNaN(want) && math.IsNaN(got) {
		return
	}
	if got != want {
		tb.Fatalf("metrictest: unexpected value for %s%s: got=%v want=%v", name, formatPairs(tags...), got, want)
	}
}
