// Copyright (C) 2026 Marco Speranza.
// SPDX-License-Identifier: AGPL-3.0-only

// Package health serves the daemon's liveness on a local address, so a
// container healthcheck can ask the process itself instead of running a full
// `doctor`, which calls Ratio every time.
package health

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/marcosperanza/ratio-bank-connector/v4/internal/status"
)

// Path is the only route the server answers.
const Path = "/healthz"

type response struct {
	Status    string    `json:"status"`
	Version   string    `json:"version,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
	BankOK    *bool     `json:"bankOk,omitempty"`
	PricesOK  *bool     `json:"pricesOk,omitempty"`
}

// Handler answers 200 while the daemon's heartbeat is fresh and 503 once it is
// not or the daemon is stopping. It reports no error text, only whether the
// last cycles worked, and a failed cycle does not make the daemon unhealthy: the
// process is alive and will retry.
func Handler(snapshot func() status.Status, now func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(Path, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s := snapshot()
		out := response{Status: "ok", Version: s.Version, UpdatedAt: s.UpdatedAt}
		code := http.StatusOK
		if !s.Fresh(now()) {
			out.Status, code = "stale", http.StatusServiceUnavailable
		}
		if !s.Bank.At.IsZero() {
			ok := s.Bank.OK
			out.BankOK = &ok
		}
		if !s.Prices.At.IsZero() {
			ok := s.Prices.OK
			out.PricesOK = &ok
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(code)
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(out)
		}
	})
	return mux
}

// Serve listens on addr until ctx ends. Use a loopback address: the endpoint has no authentication.
func Serve(ctx context.Context, addr string, h http.Handler) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
