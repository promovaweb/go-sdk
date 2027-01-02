// Package docker provides a pure standard-library client for the Docker Engine
// and Docker Swarm REST API over Unix domain sockets (/var/run/docker.sock) or
// HTTP/TLS endpoints.
//
// Use [NewUnixClient] to connect to a local Docker daemon socket or
// [NewHTTPClient] to communicate over TCP or mutual TLS with negotiable API
// versions (defaulting to [DefaultAPIVersion], "v1.45").
//
// The package covers container lifecycle operations ([Client.ListContainers],
// [Client.CreateContainer], [Client.StartContainer], [Client.StopContainer],
// [Client.RestartContainer], [Client.RemoveContainer], [Client.InspectContainer]),
// 8-byte multiplexed log frame demultiplexing ([Client.ContainerLogs],
// [Client.ServiceLogs], [DemuxLogs]), host resources ([Client.ListImages],
// [Client.ListNetworks], [Client.ListVolumes], [Client.SystemInfo]), and Docker
// Swarm orchestration ([Client.SwarmInfo], [Client.ListNodes],
// [Client.ListServices], [Client.InspectService], [Client.ScaleService],
// [Client.ListTasks]).
package docker
