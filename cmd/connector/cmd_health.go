// Copyright (C) 2026 Marco Speranza.
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/marcosperanza/ratio-bank-connector/v4/internal/health"
)

// healthAddrEnv names the address the daemon serves /healthz on. Unset, the daemon serves nothing; the container image sets it.
const healthAddrEnv = "BANK_CONNECTOR_HEALTH_ADDR"

// cmdHealth asks the running daemon whether it is alive. It makes no call to Ratio or a bank, so a container can run it often.
func cmdHealth() *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:   "health",
		Short: "Exit 0 if the running daemon answers its health endpoint (for container healthchecks)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if addr == "" {
				addr = os.Getenv(healthAddrEnv)
			}
			if addr == "" {
				return fmt.Errorf("no health address: pass --addr or set %s", healthAddrEnv)
			}
			return checkHealth(&http.Client{Timeout: 5 * time.Second}, addr)
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "", "address of the daemon's health endpoint (or "+healthAddrEnv+")")
	return cmd
}

func checkHealth(hc *http.Client, addr string) error {
	resp, err := hc.Get("http://" + addr + health.Path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("daemon is not healthy: HTTP %d", resp.StatusCode)
	}
	return nil
}
