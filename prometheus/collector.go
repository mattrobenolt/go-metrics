package prometheus

import (
	"bytes"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
	"go.withmatt.com/metrics"
)

// Collector is a wrapper around a Prometheus Gatherer that
// satisfies the [metrics.Collector] interface.
type Collector struct {
	g    prometheus.Gatherer
	keep bool
}

// KeepAnnotations sets the Collector to HELP and TYPE
// annotations. By default, they are removed.
func (c *Collector) KeepAnnotations() {
	c.keep = true
}

func (c *Collector) Collect(w metrics.ExpfmtWriter) {
	mfs, _ := c.g.Gather()
	if len(mfs) == 0 {
		return
	}

	var tmp bytes.Buffer
	for _, mf := range mfs {
		tmp.Reset()
		if _, err := expfmt.MetricFamilyToText(&tmp, mf); err != nil {
			return
		}

		for {
			line, err := tmp.ReadBytes('\n')
			if err != nil {
				break
			}
			if len(line) == 0 {
				continue
			}

			if !c.keep && line[0] == '#' {
				continue
			}
			w.WriteLine(line)
		}
	}
}

// NewCollector creates a new Collector that wraps the given Prometheus Gatherer.
func NewCollector(g prometheus.Gatherer) *Collector {
	return &Collector{g, false}
}
