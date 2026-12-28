package metrictest

import (
	"math"
	"testing"

	"go.withmatt.com/metrics"
)

func TestParseAndLookup(t *testing.T) {
	w := metrics.NewTestingExpfmtWriter("env", "test")
	w.WriteLazyMetricUint64("foo", 1)
	w.WriteLazyMetricFloat64("bar", 2.5, "a", "1", "b", "2")

	snap, err := Parse(w.Buffer().Bytes())
	if err != nil {
		t.Fatal(err)
	}

	// Exact lookups (must include env="test").
	if _, ok := snap.Get("foo", "env", "test"); !ok {
		t.Fatalf("expected exact match for foo{env=\"test\"}")
	}
	if _, ok := snap.Get("bar", "env", "test", "a", "1", "b", "2"); !ok {
		t.Fatalf("expected exact match for bar{env=\"test\",a=\"1\",b=\"2\"}")
	}

	// Subset lookup (omitting constant tags).
	s, err := snap.One("bar", "a", "1")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Float64()
	if err != nil {
		t.Fatal(err)
	}
	if got != 2.5 {
		t.Fatalf("got=%v want=2.5", got)
	}
}

func TestParse_IgnoresCommentsAndBlankLines(t *testing.T) {
	snap, err := Parse([]byte(`# HELP foo halp

# TYPE foo counter
foo{a="b"} 1
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Samples) != 1 {
		t.Fatalf("got=%d want=1", len(snap.Samples))
	}
}

func TestParse_LabelValueEscapesAreNotTerminatingQuotes(t *testing.T) {
	// Value contains an escaped quote sequence (\"), which should not terminate parsing.
	snap, err := Parse([]byte(`foo{a="hello\"world",b="x\\y"} 1`))
	if err != nil {
		t.Fatal(err)
	}
	s, err := snap.One("foo", "b", `x\\y`)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Labels["a"]; got != `hello\"world` {
		t.Fatalf("got=%q want=%q", got, `hello\"world`)
	}
}

func TestSampleFloat64_Special(t *testing.T) {
	for _, tc := range []struct {
		token string
		want  float64
		isNaN bool
	}{
		{"+Inf", math.Inf(1), false},
		{"-Inf", math.Inf(-1), false},
		{"NaN", math.NaN(), true},
	} {
		t.Run(tc.token, func(t *testing.T) {
			got, err := (Sample{Value: tc.token}).Float64()
			if err != nil {
				t.Fatal(err)
			}
			if tc.isNaN {
				if !math.IsNaN(got) {
					t.Fatalf("expected NaN, got=%v", got)
				}
				return
			}
			if got != tc.want {
				t.Fatalf("got=%v want=%v", got, tc.want)
			}
		})
	}
}
