package proxmox

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ListSnapshots lists all snapshots of QEMU VM vmid via GET /nodes/{node}/qemu/{vmid}/snapshot.
func (c *Client) ListSnapshots(ctx context.Context, node string, vmid int) ([]SnapshotSummary, error) {
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	if err := validateVMID(vmid); err != nil {
		return nil, err
	}
	var snaps []SnapshotSummary
	path := fmt.Sprintf("/nodes/%s/qemu/%d/snapshot", url.PathEscape(node), vmid)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &snaps); err != nil {
		return nil, err
	}
	return snaps, nil
}

// CreateSnapshot creates a new QEMU VM snapshot via POST /nodes/{node}/qemu/{vmid}/snapshot and returns the UPID.
func (c *Client) CreateSnapshot(ctx context.Context, node string, vmid int, req CreateSnapshotRequest) (string, error) {
	if err := validateSegment("node", node); err != nil {
		return "", err
	}
	if err := validateVMID(vmid); err != nil {
		return "", err
	}
	if err := validateSegment("snapname", req.Name); err != nil {
		return "", err
	}

	form := make(url.Values)
	form.Set("snapname", req.Name)
	if req.Description != "" {
		form.Set("description", req.Description)
	}
	if req.VMState {
		form.Set("vmstate", "1")
	} else {
		form.Set("vmstate", "0")
	}

	var upid string
	path := fmt.Sprintf("/nodes/%s/qemu/%d/snapshot", url.PathEscape(node), vmid)
	if err := c.doJSON(ctx, http.MethodPost, path, nil, form, &upid); err != nil {
		return "", err
	}
	return upid, nil
}

// RollbackSnapshot rolls QEMU VM vmid back to snapname via POST /nodes/{node}/qemu/{vmid}/snapshot/{snapname}/rollback.
func (c *Client) RollbackSnapshot(ctx context.Context, node string, vmid int, snapname string) (string, error) {
	if err := validateSegment("node", node); err != nil {
		return "", err
	}
	if err := validateVMID(vmid); err != nil {
		return "", err
	}
	if err := validateSegment("snapname", snapname); err != nil {
		return "", err
	}

	var upid string
	path := fmt.Sprintf("/nodes/%s/qemu/%d/snapshot/%s/rollback", url.PathEscape(node), vmid, url.PathEscape(snapname))
	if err := c.doJSON(ctx, http.MethodPost, path, nil, nil, &upid); err != nil {
		return "", err
	}
	return upid, nil
}

// DeleteSnapshot deletes snapshot snapname from QEMU VM vmid via DELETE /nodes/{node}/qemu/{vmid}/snapshot/{snapname}.
func (c *Client) DeleteSnapshot(ctx context.Context, node string, vmid int, snapname string) (string, error) {
	if err := validateSegment("node", node); err != nil {
		return "", err
	}
	if err := validateVMID(vmid); err != nil {
		return "", err
	}
	if err := validateSegment("snapname", snapname); err != nil {
		return "", err
	}

	var upid string
	path := fmt.Sprintf("/nodes/%s/qemu/%d/snapshot/%s", url.PathEscape(node), vmid, url.PathEscape(snapname))
	if err := c.doJSON(ctx, http.MethodDelete, path, nil, nil, &upid); err != nil {
		return "", err
	}
	return upid, nil
}

// CreateBackup starts a `vzdump` backup task via POST /nodes/{node}/vzdump and returns the UPID.
func (c *Client) CreateBackup(ctx context.Context, node string, req BackupRequest) (string, error) {
	if err := validateSegment("node", node); err != nil {
		return "", err
	}
	if err := validateVMID(req.VMID); err != nil {
		return "", err
	}
	if req.Storage != "" {
		if err := validateSegment("storage", req.Storage); err != nil {
			return "", err
		}
	}

	form := make(url.Values)
	form.Set("vmid", strconv.Itoa(req.VMID))
	if req.Storage != "" {
		form.Set("storage", req.Storage)
	}
	if req.Mode != "" {
		form.Set("mode", req.Mode)
	}
	if req.Compress != "" {
		form.Set("compress", req.Compress)
	}
	if req.NotesTemplate != "" {
		form.Set("notes-template", req.NotesTemplate)
	}
	if req.Protected {
		form.Set("protected", "1")
	}
	if req.RemoveOld != nil {
		if *req.RemoveOld {
			form.Set("remove", "1")
		} else {
			form.Set("remove", "0")
		}
	}
	if req.MailTo != "" {
		form.Set("mailto", req.MailTo)
	}
	if req.MailNotification != "" {
		form.Set("mailnotification", req.MailNotification)
	}

	var upid string
	path := "/nodes/" + url.PathEscape(node) + "/vzdump"
	if err := c.doJSON(ctx, http.MethodPost, path, nil, form, &upid); err != nil {
		return "", err
	}
	return upid, nil
}

// ListStorages returns all storage pools available on node via GET /nodes/{node}/storage.
func (c *Client) ListStorages(ctx context.Context, node string) ([]StorageSummary, error) {
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	var storages []StorageSummary
	path := "/nodes/" + url.PathEscape(node) + "/storage"
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &storages); err != nil {
		return nil, err
	}
	return storages, nil
}

// ListStorageContent lists volumes, ISOs, templates, or backups inside storage on node
// via GET /nodes/{node}/storage/{storage}/content. An optional contentType (e.g. "backup", "iso", "images")
// filters the result when non-empty.
func (c *Client) ListStorageContent(ctx context.Context, node, storage, contentType string) ([]StorageContentItem, error) {
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	if err := validateSegment("storage", storage); err != nil {
		return nil, err
	}

	var query url.Values
	if trimmed := strings.TrimSpace(contentType); trimmed != "" {
		query = make(url.Values)
		query.Set("content", trimmed)
	}

	var items []StorageContentItem
	path := fmt.Sprintf("/nodes/%s/storage/%s/content", url.PathEscape(node), url.PathEscape(storage))
	if err := c.doJSON(ctx, http.MethodGet, path, query, nil, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ListFirewallRules lists node firewall rules via GET /nodes/{node}/firewall/rules.
func (c *Client) ListFirewallRules(ctx context.Context, node string) ([]FirewallRule, error) {
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	var rules []FirewallRule
	path := "/nodes/" + url.PathEscape(node) + "/firewall/rules"
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &rules); err != nil {
		return nil, err
	}
	return rules, nil
}

// AddFirewallRule appends or inserts a firewall rule on node via POST /nodes/{node}/firewall/rules.
func (c *Client) AddFirewallRule(ctx context.Context, node string, rule FirewallRule) error {
	if err := validateSegment("node", node); err != nil {
		return err
	}
	ruleType := strings.TrimSpace(rule.Type)
	ruleAction := strings.TrimSpace(rule.Action)
	if ruleType == "" || ruleAction == "" {
		return fmt.Errorf("%w: firewall rule Type and Action are required", ErrInvalidConfig)
	}

	form := make(url.Values)
	form.Set("type", ruleType)
	form.Set("action", ruleAction)
	form.Set("enable", strconv.Itoa(rule.Enable))
	if rule.Pos > 0 {
		form.Set("pos", strconv.Itoa(rule.Pos))
	}
	if rule.Proto != "" {
		form.Set("proto", rule.Proto)
	}
	if rule.Source != "" {
		form.Set("source", rule.Source)
	}
	if rule.Dest != "" {
		form.Set("dest", rule.Dest)
	}
	if rule.Sport != "" {
		form.Set("sport", rule.Sport)
	}
	if rule.Dport != "" {
		form.Set("dport", rule.Dport)
	}
	if rule.IFace != "" {
		form.Set("iface", rule.IFace)
	}
	if rule.Macro != "" {
		form.Set("macro", rule.Macro)
	}
	if rule.Log != "" {
		form.Set("log", rule.Log)
	}
	if rule.Comment != "" {
		form.Set("comment", rule.Comment)
	}

	path := "/nodes/" + url.PathEscape(node) + "/firewall/rules"
	return c.doJSON(ctx, http.MethodPost, path, nil, form, nil)
}

// DeleteFirewallRule removes rule at position pos (>= 0) on node via DELETE /nodes/{node}/firewall/rules/{pos}.
func (c *Client) DeleteFirewallRule(ctx context.Context, node string, pos int) error {
	if err := validateSegment("node", node); err != nil {
		return err
	}
	if pos < 0 {
		return fmt.Errorf("%w: firewall rule pos must be >= 0, got %d", ErrInvalidIdentifier, pos)
	}
	path := fmt.Sprintf("/nodes/%s/firewall/rules/%d", url.PathEscape(node), pos)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, nil)
}
