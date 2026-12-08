// Copyright (C) 2026 Marco Speranza.
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCheckHealth(t *testing.T) {
	t.Parallel()
	for name, code := range map[string]int{"ok": http.StatusOK, "stale": http.StatusServiceUnavailable} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
		err := checkHealth(&http.Client{Timeout: time.Second}, strings.TrimPrefix(srv.URL, "http://"))
		srv.Close()
		if (err == nil) != (code == http.StatusOK) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := checkHealth(&http.Client{Timeout: time.Second}, "127.0.0.1:1"); err == nil {
		t.Error("expected an error when nothing listens")
	}
}
