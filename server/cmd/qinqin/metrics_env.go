package main

import (
	"context"
	"database/sql"
	"net"
	"net/http"
	"strconv"
	"time"

	"qinqin/internal/backup"
	"qinqin/internal/mail"
	"qinqin/internal/metrics"
	"qinqin/internal/pack"
)

// metricsListening is a test seam: it learns the metrics listener's address.
var metricsListening func(net.Addr)

// newMetricsRegistry builds the registry of a serving instance.
func newMetricsRegistry(sqlDB *sql.DB, data string, mailSvc *mail.Service) *metrics.Registry {
	metrics.SetPackTypes(pack.Types())
	b := buildInfo()
	return metrics.NewRegistry(metrics.Options{
		DataDir:   data,
		MailQueue: mailSvc.Pending,
		SchemaVersion: func() (int, bool) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			v, err := strconv.Atoi(backup.SchemaVersion(ctx, sqlDB))
			return v, err == nil
		},
		Build: metrics.Build{Version: b.Version, Commit: b.Commit},
	})
}

// newMetricsServer is the HTTP server of the metrics listener: it serves only
// /metrics, with tight timeouts and small headers (a scrape is one short GET).
func newMetricsServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    8 << 10,
	}
}
