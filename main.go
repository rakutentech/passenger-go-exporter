// Copyright (c) 2020 Rakuten, Inc. All rights reserved.
// Licensed under the MIT License.
// License that can be found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"net/http"
	"time"

	"github.com/go-kit/log/level"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rakutentech/passenger-go-exporter/logging"
	"github.com/rakutentech/passenger-go-exporter/metric"
	"github.com/rakutentech/passenger-go-exporter/passenger"
)

var (
	listenPort = flag.Int("port", 9768, "Listening port number.")
	logfmt     = flag.String("logfmt", "logfmt", "PromLogFormat[logfmt|json].")
	loglevel   = flag.String("loglevel", "info", "PromLogLevel[debug, info, warn, error].")
)

func main() {
	flag.Parse()

	logger := logging.NewLogger(*logfmt, *loglevel)

	// Search passenger instances.
	_ = level.Info(logger).Log(logging.Msg("Searching passenger instances."))
	c := passenger.Context{}
	factory := passenger.CreateFactory(c)
	var servers []passenger.Server
	for i := 0; i < 20; i++ {
		servers = factory.FindInstances()
		if len(servers) > 0 {
			break
		}
		_ = level.Info(logger).Log(logging.Msg("passenger not found. wait 200ms."))
		time.Sleep(time.Millisecond * 200)
	}
	if len(servers) == 0 {
		_ = level.Error(logger).Log(logging.Msg("passenger not found."))
		return
	}
	_ = level.Info(logger).Log(logging.Msgf("Found %d passenger instance(s).", len(servers)))

	// Collector setup.
	collector := metric.NewCollector(factory, servers, logger)
	prometheus.MustRegister(collector)
	_ = level.Info(logger).Log(logging.Msgf("Starting passenger-go-exporter[port %d]", *listenPort))

	// HTTP Server setup.
	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		allEnabled := true
		for _, server := range servers {
			if !server.IsEnabled() {
				allEnabled = false
				break
			}
		}
		if allEnabled {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})
	err := http.ListenAndServe(fmt.Sprintf(":%d", *listenPort), nil)
	if err != nil {
		_ = level.Error(logger).Log(logging.Err(&err))
	}
}
