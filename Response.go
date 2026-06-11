package main

// StatsResponse is the top-level JSON response.
// Fields are omitted when their collector is disabled.
type StatsResponse struct {
	ServerName  string         `json:"server_name"`
	CollectedAt string         `json:"collected_at"`
	CPU         *CPUStats      `json:"cpu,omitempty"`
	Memory      *MemoryStats   `json:"memory,omitempty"`
	Disks       []DiskStats    `json:"disks,omitempty"`
	Network     []NetworkStats `json:"network,omitempty"`
	Uptime      *UptimeStats   `json:"uptime,omitempty"`
	Docker      *DockerStats   `json:"docker,omitempty"`
}

type CPUStats struct {
	TotalPct  float64   `json:"total_pct"`
	PerCore   []float64 `json:"per_core"`
	LoadAvg1  float64   `json:"load_avg_1"`
	LoadAvg5  float64   `json:"load_avg_5"`
	LoadAvg15 float64   `json:"load_avg_15"`
}

type MemoryStats struct {
	Total   uint64  `json:"total"`
	Used    uint64  `json:"used"`
	Free    uint64  `json:"free"`
	UsedPct float64 `json:"used_pct"`
}

type DiskStats struct {
	Mountpoint string  `json:"mountpoint"`
	Name       string  `json:"name"`
	Total      uint64  `json:"total"`
	Used       uint64  `json:"used"`
	Free       uint64  `json:"free"`
	UsedPct    float64 `json:"used_pct"`
}

type NetworkStats struct {
	Interface  string `json:"interface"`
	SentPerSec uint64 `json:"sent_per_sec"`
	RecvPerSec uint64 `json:"recv_per_sec"`
}

type UptimeStats struct {
	Seconds uint64 `json:"seconds"`
	Format  string `json:"format"`
}

type DockerStats struct {
	Running    int              `json:"running"`
	Containers []ContainerStats `json:"containers"`
}

type ContainerStats struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Image    string  `json:"image"`
	Status   string  `json:"status"`
	CPUPct   float64 `json:"cpu_pct"`
	MemUsed  uint64  `json:"mem_used"`
	MemLimit uint64  `json:"mem_limit"`
	MemPct   float64 `json:"mem_pct"`
}
