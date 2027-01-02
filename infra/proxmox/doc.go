// Package proxmox provides a pure standard-library REST API client for
// Proxmox Virtual Environment (Proxmox VE `/api2/json`).
//
// It covers cluster and node inspection, UPID task polling ([Client.WaitTask]),
// QEMU virtual machines (lifecycle, cloning, disk resize, Cloud-Init), LXC
// containers, VM snapshots, `vzdump` backups, storage inspection, and node or
// cluster firewall rules.
//
// Authentication uses Proxmox API tokens (`Authorization: PVEAPIToken=<TokenID>=<TokenSecret>`).
// The client automatically redacts [Config.TokenSecret] from [*APIError] values,
// transport errors, and optional diagnostic log callbacks so secrets never leak
// into error returns or logs, even on HTTP 401 or 500 failures.
//
// All dynamic URL path segments (`node`, `storage`, `snapname`) are strictly
// validated against path traversal and control characters before requests are
// dispatched.
package proxmox
