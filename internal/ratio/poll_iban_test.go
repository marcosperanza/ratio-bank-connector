// Copyright (C) 2026 Marco Speranza.
// SPDX-License-Identifier: AGPL-3.0-only

package ratio

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestMaskIBAN(t *testing.T) {
	cases := map[string]string{
		"IT60X0542811101000000123456":       "****3456",
		"IT60 X054 2811 1010 0000 0123 456": "****3456",
		"123":                               "****",
		"":                                  "",
	}
	for in, want := range cases {
		if got := MaskIBAN(in); got != want {
			t.Errorf("MaskIBAN(%q) = %q, want %q", in, got, want)
		}
	}
}

// The full IBAN of the user's account must never reach Ratio: the report
// carries only its last four characters.
func TestSessionCreatedUpdateNeverSendsTheFullIBAN(t *testing.T) {
	const iban = "IT60X0542811101000000123456"
	upd := SessionCreatedUpdate("acc", "ref", iban, "EUR", time.Now())
	body, err := json.Marshal(map[string]any{"updates": []StatusUpdate{upd}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), iban) || strings.Contains(string(body), "X05428111010") {
		t.Fatalf("report body contains the IBAN: %s", body)
	}
	if upd.IBAN != "****3456" {
		t.Fatalf("IBAN = %q, want ****3456", upd.IBAN)
	}
}
