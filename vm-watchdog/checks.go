package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
)

func tcpProbe(ctx context.Context, addr string) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	conn.Close()
	return nil
}

func haProbe(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, loadConfig().haUrl, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status endpoint returned %s", resp.Status)
	}

	var st haStatus
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		return fmt.Errorf("decoding status: %w", err)
	}
	if st.Computed.Flags.BaseStationServiceOffline {
		return fmt.Errorf("base station service offline")
	}
	return nil
}
