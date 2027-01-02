package proxmox

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ListVMs returns all QEMU virtual machines hosted on node via GET /nodes/{node}/qemu.
func (c *Client) ListVMs(ctx context.Context, node string) ([]VMSummary, error) {
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	var vms []VMSummary
	path := "/nodes/" + url.PathEscape(node) + "/qemu"
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &vms); err != nil {
		return nil, err
	}
	return vms, nil
}

// GetVMStatus retrieves live runtime status of a QEMU VM via GET /nodes/{node}/qemu/{vmid}/status/current.
func (c *Client) GetVMStatus(ctx context.Context, node string, vmid int) (*VMStatus, error) {
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	if err := validateVMID(vmid); err != nil {
		return nil, err
	}
	var st VMStatus
	path := fmt.Sprintf("/nodes/%s/qemu/%d/status/current", url.PathEscape(node), vmid)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// StartVM dispatches POST /nodes/{node}/qemu/{vmid}/status/start and returns the Proxmox UPID.
func (c *Client) StartVM(ctx context.Context, node string, vmid int) (string, error) {
	return c.vmPowerAction(ctx, node, vmid, "start", nil)
}

// StopVM performs an immediate power-off via POST /nodes/{node}/qemu/{vmid}/status/stop and returns the UPID.
func (c *Client) StopVM(ctx context.Context, node string, vmid int) (string, error) {
	return c.vmPowerAction(ctx, node, vmid, "stop", nil)
}

// ShutdownVM sends a graceful ACPI/Guest-Agent shutdown via POST /nodes/{node}/qemu/{vmid}/status/shutdown and returns the UPID.
func (c *Client) ShutdownVM(ctx context.Context, node string, vmid int, opts *ShutdownOptions) (string, error) {
	var form url.Values
	if opts != nil {
		form = make(url.Values)
		if opts.TimeoutSeconds > 0 {
			form.Set("timeout", strconv.Itoa(opts.TimeoutSeconds))
		}
		if opts.ForceStop {
			form.Set("forceStop", "1")
		}
		if opts.KeepActive {
			form.Set("keepActive", "1")
		}
		if opts.SkipLock {
			form.Set("skiplock", "1")
		}
	}
	return c.vmPowerAction(ctx, node, vmid, "shutdown", form)
}

// RebootVM dispatches POST /nodes/{node}/qemu/{vmid}/status/reboot and returns the UPID.
func (c *Client) RebootVM(ctx context.Context, node string, vmid int) (string, error) {
	return c.vmPowerAction(ctx, node, vmid, "reboot", nil)
}

func (c *Client) vmPowerAction(ctx context.Context, node string, vmid int, action string, form url.Values) (string, error) {
	if err := validateSegment("node", node); err != nil {
		return "", err
	}
	if err := validateVMID(vmid); err != nil {
		return "", err
	}
	var upid string
	path := fmt.Sprintf("/nodes/%s/qemu/%d/status/%s", url.PathEscape(node), vmid, action)
	if err := c.doJSON(ctx, http.MethodPost, path, nil, form, &upid); err != nil {
		return "", err
	}
	return upid, nil
}

// CloneVM clones source VM vmid into req.NewID via POST /nodes/{node}/qemu/{vmid}/clone and returns the UPID.
func (c *Client) CloneVM(ctx context.Context, node string, vmid int, req CloneVMRequest) (string, error) {
	if err := validateSegment("node", node); err != nil {
		return "", err
	}
	if err := validateVMID(vmid); err != nil {
		return "", err
	}
	if err := validateVMID(req.NewID); err != nil {
		return "", err
	}
	if req.TargetNode != "" {
		if err := validateSegment("target", req.TargetNode); err != nil {
			return "", err
		}
	}
	if req.Storage != "" {
		if err := validateSegment("storage", req.Storage); err != nil {
			return "", err
		}
	}
	if req.SnapName != "" {
		if err := validateSegment("snapname", req.SnapName); err != nil {
			return "", err
		}
	}

	form := make(url.Values)
	form.Set("newid", strconv.Itoa(req.NewID))
	if req.Name != "" {
		form.Set("name", req.Name)
	}
	if req.Description != "" {
		form.Set("description", req.Description)
	}
	if req.TargetNode != "" {
		form.Set("target", req.TargetNode)
	}
	if req.Storage != "" {
		form.Set("storage", req.Storage)
	}
	if req.Format != "" {
		form.Set("format", req.Format)
	}
	if req.Pool != "" {
		form.Set("pool", req.Pool)
	}
	if req.SnapName != "" {
		form.Set("snapname", req.SnapName)
	}
	if req.Full {
		form.Set("full", "1")
	} else {
		form.Set("full", "0")
	}

	var upid string
	path := fmt.Sprintf("/nodes/%s/qemu/%d/clone", url.PathEscape(node), vmid)
	if err := c.doJSON(ctx, http.MethodPost, path, nil, form, &upid); err != nil {
		return "", err
	}
	return upid, nil
}

// ResizeDisk resizes disk (e.g. "scsi0", "virtio0") by size (e.g. "+20G" or "50G")
// via PUT /nodes/{node}/qemu/{vmid}/resize. Some Proxmox versions complete synchronously
// while others return a UPID; ResizeDisk returns any UPID emitted by the server.
func (c *Client) ResizeDisk(ctx context.Context, node string, vmid int, disk, size string) (string, error) {
	if err := validateSegment("node", node); err != nil {
		return "", err
	}
	if err := validateVMID(vmid); err != nil {
		return "", err
	}
	if err := validateSegment("disk", disk); err != nil {
		return "", err
	}
	trimmedSize := strings.TrimSpace(size)
	if trimmedSize == "" {
		return "", fmt.Errorf("%w: size must not be empty", ErrInvalidIdentifier)
	}

	form := make(url.Values)
	form.Set("disk", disk)
	form.Set("size", trimmedSize)

	var upid string
	path := fmt.Sprintf("/nodes/%s/qemu/%d/resize", url.PathEscape(node), vmid)
	if err := c.doJSON(ctx, http.MethodPut, path, nil, form, &upid); err != nil {
		return "", err
	}
	return upid, nil
}

// SetCloudInit updates Cloud-Init parameters on a QEMU VM via PUT /nodes/{node}/qemu/{vmid}/config.
// Per Proxmox VE convention, `sshkeys` is percent-encoded prior to form encoding.
func (c *Client) SetCloudInit(ctx context.Context, node string, vmid int, cfg CloudInitConfig) error {
	if err := validateSegment("node", node); err != nil {
		return err
	}
	if err := validateVMID(vmid); err != nil {
		return err
	}

	form := make(url.Values)
	if cfg.CIUser != "" {
		form.Set("ciuser", cfg.CIUser)
	}
	if cfg.CIPassword != "" {
		form.Set("cipassword", cfg.CIPassword)
	}
	if cfg.CIType != "" {
		form.Set("citype", cfg.CIType)
	}
	if cfg.CIUpgrade != nil {
		if *cfg.CIUpgrade {
			form.Set("ciupgrade", "1")
		} else {
			form.Set("ciupgrade", "0")
		}
	}
	if cfg.SSHKeys != "" {
		encodedKeys := strings.ReplaceAll(url.QueryEscape(strings.TrimSpace(cfg.SSHKeys)), "+", "%20")
		form.Set("sshkeys", encodedKeys)
	}
	if cfg.IPConfig0 != "" {
		form.Set("ipconfig0", cfg.IPConfig0)
	}
	if cfg.IPConfig1 != "" {
		form.Set("ipconfig1", cfg.IPConfig1)
	}
	if cfg.Nameserver != "" {
		form.Set("nameserver", cfg.Nameserver)
	}
	if cfg.SearchDomain != "" {
		form.Set("searchdomain", cfg.SearchDomain)
	}
	if cfg.CICustom != "" {
		form.Set("cicustom", cfg.CICustom)
	}
	if len(form) == 0 {
		return fmt.Errorf("%w: at least one CloudInitConfig field must be set", ErrInvalidConfig)
	}

	path := fmt.Sprintf("/nodes/%s/qemu/%d/config", url.PathEscape(node), vmid)
	return c.doJSON(ctx, http.MethodPut, path, nil, form, nil)
}

// ListLXCs lists all LXC containers on node via GET /nodes/{node}/lxc.
func (c *Client) ListLXCs(ctx context.Context, node string) ([]LXCSummary, error) {
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	var lxcs []LXCSummary
	path := "/nodes/" + url.PathEscape(node) + "/lxc"
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &lxcs); err != nil {
		return nil, err
	}
	return lxcs, nil
}

// StartLXC starts LXC container vmid via POST /nodes/{node}/lxc/{vmid}/status/start and returns the UPID.
func (c *Client) StartLXC(ctx context.Context, node string, vmid int) (string, error) {
	return c.lxcPowerAction(ctx, node, vmid, "start")
}

// StopLXC stops LXC container vmid via POST /nodes/{node}/lxc/{vmid}/status/stop and returns the UPID.
func (c *Client) StopLXC(ctx context.Context, node string, vmid int) (string, error) {
	return c.lxcPowerAction(ctx, node, vmid, "stop")
}

func (c *Client) lxcPowerAction(ctx context.Context, node string, vmid int, action string) (string, error) {
	if err := validateSegment("node", node); err != nil {
		return "", err
	}
	if err := validateVMID(vmid); err != nil {
		return "", err
	}
	var upid string
	path := fmt.Sprintf("/nodes/%s/lxc/%d/status/%s", url.PathEscape(node), vmid, action)
	if err := c.doJSON(ctx, http.MethodPost, path, nil, nil, &upid); err != nil {
		return "", err
	}
	return upid, nil
}
