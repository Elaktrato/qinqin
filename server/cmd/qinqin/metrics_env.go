package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"qinqin/internal/backup"
	"qinqin/internal/mail"
	"qinqin/internal/metrics"
	"qinqin/internal/pack"
)

// minMetricsToken is the shortest bearer token the metrics listener accepts.
const minMetricsToken = 32

// metricsConfig is the metrics listener (#158): off unless Addr is set.
type metricsConfig struct {
	Addr  string // host:port of the separate listener; "" = off
	Token string // bearer token; required unless Addr is a loopback address
}

func (c metricsConfig) on() bool { return c.Addr != "" }

// metricsFromEnv reads QINQIN_METRICS_ADDR and QINQIN_METRICS_TOKEN or
// QINQIN_METRICS_TOKEN_FILE. Metrics are off without an address. A listener
// on anything but loopback needs a token, and a token must be at least 32
// printable characters. Errors never show the token.
func metricsFromEnv(getenv func(string) string, readFile func(string) ([]byte, error)) (metricsConfig, error) {
	addr := strings.TrimSpace(getenv("QINQIN_METRICS_ADDR"))
	if addr == "" {
		return metricsConfig{}, nil
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return metricsConfig{}, fmt.Errorf("QINQIN_METRICS_ADDR: want host:port such as 127.0.0.1:9090, got %q", addr)
	}
	if n, err := strconv.Atoi(port); err != nil || n < 0 || n > 65535 {
		return metricsConfig{}, fmt.Errorf("QINQIN_METRICS_ADDR: %q is not a port number", port)
	}
	cfg := metricsConfig{Addr: addr}

	token, file := getenv("QINQIN_METRICS_TOKEN"), getenv("QINQIN_METRICS_TOKEN_FILE")
	switch {
	case token != "" && file != "":
		return metricsConfig{}, errors.New("QINQIN_METRICS_TOKEN and QINQIN_METRICS_TOKEN_FILE: set one, not both")
	case file != "":
		b, err := readFile(file)
		if err != nil {
			return metricsConfig{}, fmt.Errorf("QINQIN_METRICS_TOKEN_FILE: cannot read %s", file)
		}
		token = strings.TrimRight(string(b), "\r\n")
	}
	if token != "" || file != "" {
		if len(token) < minMetricsToken {
			return metricsConfig{}, fmt.Errorf("the metrics token must be at least %d characters (generate one with: head -c 32 /dev/urandom | base64)", minMetricsToken)
		}
		for _, r := range token {
			if r <= ' ' || r > '~' {
				return metricsConfig{}, errors.New("the metrics token must be printable ASCII without spaces")
			}
		}
		cfg.Token = token
	}
	if cfg.Token == "" && !loopbackHost(host) {
		return metricsConfig{}, fmt.Errorf("QINQIN_METRICS_ADDR %q is reachable from the network: set QINQIN_METRICS_TOKEN or QINQIN_METRICS_TOKEN_FILE, or listen on 127.0.0.1", addr)
	}
	return cfg, nil
}

// loopbackHost reports whether host names only this machine: "localhost" or
// a loopback IP. An empty host (all interfaces) is not.
func loopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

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
