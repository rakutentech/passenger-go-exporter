// Copyright (c) 2020 Rakuten, Inc. All rights reserved.
// Licensed under the MIT License.
// License that can be found in the LICENSE file.

package metric

import (
	"strings"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/rakutentech/passenger-go-exporter/logging"
	"github.com/rakutentech/passenger-go-exporter/passenger"
)

// Collector implements the prometheus.Collector interface.
//
// For more details, Please check following site.
//
// https://godoc.org/github.com/prometheus/client_golang/prometheus#Collector
type Collector struct {
	factory    passenger.ServerFactory
	servers    []passenger.Server // list of found instances
	lastUpdate time.Time
	logger     log.Logger
}

// NewCollector creates new Collector instance.
func NewCollector(factory passenger.ServerFactory, logger log.Logger) *Collector {
	return &Collector{
		factory:    factory,
		servers:    factory.FindInstances(),
		lastUpdate: time.Now(),
		logger:     logger,
	}
}

// Describe implements the prometheus.Collector interface.
//
// Send the monitored prometheus.Desc.
func (collector *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- WaitListSizeGaugeDesc
	ch <- ProcessCountGaugeDesc
	ch <- ProcessRealMemoryBytesGaugeDesc
	ch <- ProcessProcessedCounterDesc
}

func (collector *Collector) updateServers() {
	if time.Since(collector.lastUpdate) < 5*time.Minute {
		return
	}
	collector.servers = collector.factory.FindInstances()
	collector.lastUpdate = time.Now()
}

// Collect implements the prometheus.Collector interface.
//
// Get new metrics from passenger,and send them.
func (collector *Collector) Collect(ch chan<- prometheus.Metric) {
	collector.updateServers()
	for _, server := range collector.servers {
		info, err := server.Metrics()
		if err != nil {
			_ = level.Error(collector.logger).Log(logging.Err(&err))
			continue
		}
		instanceID := server.InstanceID()
		for _, sg := range info.SuperGroups {
			shortName := sg.Group.Name
			if i := strings.LastIndex(shortName, "/"); i > 0 {
				shortName = shortName[i+1:]
			}
			ch <- prometheus.MustNewConstMetric(WaitListSizeGaugeDesc, prometheus.GaugeValue, float64(sg.Group.GetWaitListSize), instanceID, shortName)
			ch <- prometheus.MustNewConstMetric(ProcessCountGaugeDesc, prometheus.GaugeValue, float64(len(sg.Group.Processes)), instanceID, shortName)
			for _, p := range sg.Group.Processes {
				ch <- prometheus.MustNewConstMetric(ProcessRealMemoryBytesGaugeDesc, prometheus.GaugeValue, float64(p.RealMemory*1024), instanceID, shortName, p.PID)
				ch <- prometheus.MustNewConstMetric(ProcessProcessedCounterDesc, prometheus.CounterValue, float64(p.Processed), instanceID, shortName, p.PID)
			}
		}
	}
}
