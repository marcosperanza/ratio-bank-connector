// Copyright (C) 2026 Marco Speranza.
// SPDX-License-Identifier: AGPL-3.0-only

package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/marcosperanza/ratio-bank-connector/v4/internal/status"
)

func get(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestHandlerIsOKWhileTheHeartbeatIsFresh(t *testing.T) {
	now := time.Date(2026, 11, 17, 8, 0, 0, 0, time.UTC)
	s := status.Status{Version: "4.1.0", UpdatedAt: now.Add(-30 * time.Second), Bank: status.Cycle{At: now, OK: false, Error: "secret detail"}}
	h := Handler(func() status.Status { return s }, func() time.Time { return now })

	rec := get(t, h, http.MethodGet, Path)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret detail") {
		t.Fatalf("the error text must not be served: %s", rec.Body)
	}
	var out response
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Status != "ok" || out.BankOK == nil || *out.BankOK || out.PricesOK != nil {
		t.Fatalf("%+v", out)
	}
}

func TestHandlerIsUnavailableWhenStaleOrStopped(t *testing.T) {
	now := time.Date(2026, 11, 17, 8, 0, 0, 0, time.UTC)
	for name, s := range map[string]status.Status{
		"stale":   {UpdatedAt: now.Add(-3 * time.Minute)},
		"stopped": {UpdatedAt: now, Stopped: true},
	} {
		h := Handler(func() status.Status { return s }, func() time.Time { return now })
		if rec := get(t, h, http.MethodGet, Path); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: status %d", name, rec.Code)
		}
	}
}

func TestHandlerAnswersOnlyItsRouteAndMethods(t *testing.T) {
	now := time.Now()
	h := Handler(func() status.Status { return status.Status{UpdatedAt: now} }, func() time.Time { return now })
	if rec := get(t, h, http.MethodGet, "/"); rec.Code != http.StatusNotFound {
		t.Errorf("/: %d", rec.Code)
	}
	if rec := get(t, h, http.MethodPost, Path); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: %d", rec.Code)
	}
	if rec := get(t, h, http.MethodHead, Path); rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Errorf("HEAD: %d %q", rec.Code, rec.Body)
	}
}
