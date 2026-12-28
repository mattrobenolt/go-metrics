package prometheus

import (
	"bytes"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"go.withmatt.com/metrics"
	"go.withmatt.com/metrics/internal/assert"
)

type fakeCollector struct{}

func (fakeCollector) Describe(c chan<- *prometheus.Desc) {}

func (fakeCollector) Collect(c chan<- prometheus.Metric) {
	c <- prometheus.MustNewConstMetric(
		prometheus.NewDesc(
			"foo", "halp",
			[]string{"label1"},
			prometheus.Labels{"x": "y"},
		),
		prometheus.CounterValue,
		10,
		"value1",
	)
	c <- prometheus.MustNewConstMetric(
		prometheus.NewDesc(
			"foo2", "halp",
			[]string{"label1"},
			prometheus.Labels{"x": "y"},
		),
		prometheus.CounterValue,
		5,
		"value1",
	)
	c <- prometheus.MustNewConstMetric(
		prometheus.NewDesc(
			"simple", "x", nil, nil,
		),
		prometheus.UntypedValue,
		0,
	)
}

func TestCollector(t *testing.T) {
	reg := prometheus.NewRegistry()
	reg.Register(fakeCollector{})

	set := metrics.NewSet()

	c := NewCollector(reg)
	set.RegisterCollector(c)

	var bb bytes.Buffer
	set.WritePrometheus(&bb)

	assert.Equal(t, bb.String(), `foo{label1="value1",x="y"} 10
foo2{label1="value1",x="y"} 5
simple 0
`)

	c.KeepAnnotations()
	bb.Reset()
	set.WritePrometheus(&bb)

	assert.Equal(t, bb.String(), `# HELP foo halp
# TYPE foo counter
foo{label1="value1",x="y"} 10
# HELP foo2 halp
# TYPE foo2 counter
foo2{label1="value1",x="y"} 5
# HELP simple x
# TYPE simple untyped
simple 0
`)
}

func TestCollectorWithConstantTags(t *testing.T) {
	reg := prometheus.NewRegistry()
	reg.Register(fakeCollector{})

	set := metrics.NewSet("foo", "bar")

	c := NewCollector(reg)
	set.RegisterCollector(c)

	var bb bytes.Buffer
	set.WritePrometheus(&bb)

	assert.Equal(t, bb.String(), `foo{foo="bar",label1="value1",x="y"} 10
foo2{foo="bar",label1="value1",x="y"} 5
simple{foo="bar"} 0
`)

	c.KeepAnnotations()
	bb.Reset()
	set.WritePrometheus(&bb)

	assert.Equal(t, bb.String(), `# HELP foo halp
# TYPE foo counter
foo{foo="bar",label1="value1",x="y"} 10
# HELP foo2 halp
# TYPE foo2 counter
foo2{foo="bar",label1="value1",x="y"} 5
# HELP simple x
# TYPE simple untyped
simple{foo="bar"} 0
`)
}
