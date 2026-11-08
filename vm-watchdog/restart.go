package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

func restartVM(ctx context.Context, vm VM, cfg config) error {
	var url string
	if vm.Backend == "proxmox" {
		url = fmt.Sprintf("%s/proxmox-vms/vms/%d/restart", cfg.apiURL, vm.ID)
	} else {
		url = fmt.Sprintf("%s/vms/%d/restart", cfg.apiURL, vm.ID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: cfg.restartHTTPTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("restart endpoint returned %s: %s", resp.Status, string(body))
	}
	return nil
}
