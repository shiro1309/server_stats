package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

const dockerSocket = "/var/run/docker.sock"

type Docker struct {
	client *http.Client
}

type ContainerResult struct {
	ID       string
	Name     string
	Image    string
	Status   string
	CPUPct   float64
	MemUsed  uint64
	MemLimit uint64
	MemPct   float64
}

type DockerResult struct {
	Running    int
	Containers []ContainerResult
}

func NewDocker() *Docker {
	return &Docker{
		client: &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					return (&net.Dialer{}).DialContext(ctx, "unix", dockerSocket)
				},
			},
		},
	}
}

func (d *Docker) Collect() (*DockerResult, error) {
	// List running containers
	var containers []struct {
		ID    string   `json:"Id"`
		Names []string `json:"Names"`
		Image string   `json:"Image"`
		State string   `json:"State"`
	}
	if err := d.get("/containers/json", &containers); err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}

	result := &DockerResult{
		Running: len(containers),
	}

	for _, c := range containers {
		name := c.ID[:12]
		if len(c.Names) > 0 {
			name = strings.TrimPrefix(c.Names[0], "/")
		}

		// Per-container stats (non-streaming, one shot)
		var stats struct {
			CPUStats struct {
				CPUUsage struct {
					TotalUsage uint64 `json:"total_usage"`
				} `json:"cpu_usage"`
				SystemCPUUsage uint64 `json:"system_cpu_usage"`
				OnlineCPUs     int    `json:"online_cpus"`
			} `json:"cpu_stats"`
			PreCPUStats struct {
				CPUUsage struct {
					TotalUsage uint64 `json:"total_usage"`
				} `json:"cpu_usage"`
				SystemCPUUsage uint64 `json:"system_cpu_usage"`
			} `json:"precpu_stats"`
			MemoryStats struct {
				Usage uint64 `json:"usage"`
				Limit uint64 `json:"limit"`
			} `json:"memory_stats"`
		}

		if err := d.get("/containers/"+c.ID+"/stats?stream=false", &stats); err != nil {
			continue
		}

		cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage - stats.PreCPUStats.CPUUsage.TotalUsage)
		sysDelta := float64(stats.CPUStats.SystemCPUUsage - stats.PreCPUStats.SystemCPUUsage)
		cpuPct := 0.0
		if sysDelta > 0 {
			cpuPct = (cpuDelta / sysDelta) * float64(stats.CPUStats.OnlineCPUs) * 100.0
		}

		memPct := 0.0
		if stats.MemoryStats.Limit > 0 {
			memPct = float64(stats.MemoryStats.Usage) / float64(stats.MemoryStats.Limit) * 100.0
		}

		result.Containers = append(result.Containers, ContainerResult{
			ID:       c.ID[:12],
			Name:     name,
			Image:    c.Image,
			Status:   c.State,
			CPUPct:   cpuPct,
			MemUsed:  stats.MemoryStats.Usage,
			MemLimit: stats.MemoryStats.Limit,
			MemPct:   memPct,
		})
	}

	return result, nil
}

func (d *Docker) get(path string, out interface{}) error {
	req, err := http.NewRequest("GET", "http://localhost"+path, nil)
	if err != nil {
		return err
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(out)
}
