package main

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
)

func TestGatherKeepsEveryMetric(t *testing.T) {
	desc := prometheus.NewDesc("test", "test", nil, nil)
	for range 2000 {
		got := gather(func(ch chan<- prometheus.Metric) {
			for i := range 3 {
				ch <- prometheus.MustNewConstMetric(desc, prometheus.UntypedValue, float64(i))
			}
		})
		assert.Len(t, got, 3)
	}
}
