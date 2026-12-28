package metrictest

import "go.withmatt.com/metrics"

// Collect runs c.Collect and returns a parsed [Snapshot].
func Collect(c metrics.Collector, constantTags ...string) (Snapshot, error) {
	w := metrics.NewTestingExpfmtWriter(constantTags...)
	c.Collect(w)
	return Parse(w.Buffer().Bytes())
}
