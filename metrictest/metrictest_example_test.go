package metrictest_test

import (
	"fmt"

	"go.withmatt.com/metrics"
	"go.withmatt.com/metrics/metrictest"
)

func ExampleCollect() {
	c := metrics.CollectorFunc(func(w metrics.ExpfmtWriter) {
		w.WriteLazyMetricUint64("requests_total", 3, "code", "200")
	})

	snap, err := metrictest.Collect(c, "service", "api")
	if err != nil {
		panic(err)
	}

	s, err := snap.One("requests_total", "code", "200")
	if err != nil {
		panic(err)
	}

	fmt.Println(s.Name)
	fmt.Println(s.Labels["service"], s.Labels["code"])
	fmt.Println(s.Value)

	// Output:
	// requests_total
	// api 200
	// 3
}

func ExampleSnapshot_Get() {
	c := metrics.CollectorFunc(func(w metrics.ExpfmtWriter) {
		w.WriteLazyMetricUint64("requests_total", 3, "code", "200")
	})

	snap, err := metrictest.Collect(c, "service", "api")
	if err != nil {
		panic(err)
	}

	s, ok := snap.Get("requests_total", "service", "api", "code", "200")
	fmt.Println(ok, s.Value)

	// Output:
	// true 3
}
