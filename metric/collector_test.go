// Copyright (c) 2020 Rakuten, Inc. All rights reserved.
// Licensed under the MIT License.
// License that can be found in the LICENSE file.

package metric

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/rakutentech/passenger-go-exporter/logging"
	"github.com/rakutentech/passenger-go-exporter/passenger"
	"github.com/stretchr/testify/assert"
)

func TestDescribeMock(t *testing.T) {
	factory := &MockServerFactory{Servers: []passenger.Server{MockServer{}}}
	logger := logging.NewLogger("logfmt", "info")

	collector := NewCollector(factory, logger)

	metrics := []*prometheus.Desc{
		WaitListSizeGaugeDesc,
		ProcessCountGaugeDesc,
		ProcessRealMemoryBytesGaugeDesc,
		ProcessProcessedCounterDesc,
	}

	descch := make(chan *prometheus.Desc, len(metrics))
	collector.Describe(descch)

	for _, metric := range metrics {
		msg := <-descch
		assert.Equal(t, msg, metric)
	}
}

func TestCollectMock(t *testing.T) {
	factory := &MockServerFactory{Servers: []passenger.Server{MockServer{}}}
	logger := logging.NewLogger("logfmt", "info")

	collector := NewCollector(factory, logger)

	metrics := []*prometheus.Desc{
		WaitListSizeGaugeDesc,
		ProcessCountGaugeDesc,
		ProcessRealMemoryBytesGaugeDesc,
		ProcessProcessedCounterDesc,
	}

	metricch := make(chan prometheus.Metric, len(metrics))
	collector.Collect(metricch)
	close(metricch)

	count := 0
	for range metricch {
		count++
	}
	assert.Equal(t, 4, count)
}

func TestCollectError(t *testing.T) {
	factory := &MockServerFactory{Servers: []passenger.Server{ErrorMockServer{}}}
	logger := logging.NewLogger("logfmt", "info")

	collector := NewCollector(factory, logger)

	metrics := []*prometheus.Desc{
		WaitListSizeGaugeDesc,
		ProcessCountGaugeDesc,
		ProcessRealMemoryBytesGaugeDesc,
		ProcessProcessedCounterDesc,
	}

	metricch := make(chan prometheus.Metric, len(metrics))

	defer func() {
		o := recover()
		if o != nil {
			assert.Fail(t, "unexpected panic", "unexpected panic [%+v]", o)
		}
	}()

	collector.Collect(metricch)
	close(metricch)

	count := 0
	for range metricch {
		count++
	}
	assert.Equal(t, 0, count)
}

func TestCollectMultiInstance(t *testing.T) {
	factory := &MockServerFactory{Servers: []passenger.Server{MockServer{}, MockServer{}}}
	logger := logging.NewLogger("logfmt", "info")

	collector := NewCollector(factory, logger)

	metrics := []*prometheus.Desc{
		WaitListSizeGaugeDesc,
		ProcessCountGaugeDesc,
		ProcessRealMemoryBytesGaugeDesc,
		ProcessProcessedCounterDesc,
	}

	metricch := make(chan prometheus.Metric, len(metrics)*2)
	collector.Collect(metricch)
	close(metricch)

	count := 0
	for range metricch {
		count++
	}
	assert.Equal(t, 8, count)
}

func TestCollectPartialError(t *testing.T) {
	factory := &MockServerFactory{Servers: []passenger.Server{ErrorMockServer{}, MockServer{}}}
	logger := logging.NewLogger("logfmt", "info")

	collector := NewCollector(factory, logger)

	metrics := []*prometheus.Desc{
		WaitListSizeGaugeDesc,
		ProcessCountGaugeDesc,
		ProcessRealMemoryBytesGaugeDesc,
		ProcessProcessedCounterDesc,
	}

	metricch := make(chan prometheus.Metric, len(metrics))
	collector.Collect(metricch)
	close(metricch)

	count := 0
	for range metricch {
		count++
	}
	assert.Equal(t, 4, count)
}
