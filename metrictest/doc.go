// Package metrictest provides helpers for testing metrics collected with
// go.withmatt.com/metrics.
//
// It parses the Prometheus text exposition format emitted by this module into a
// structured Snapshot, so tests can assert on metric series (name + labels) and
// their values without string parsing.
package metrictest
