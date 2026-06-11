package collector

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/host"
)

type Uptime struct{}

type UptimeResult struct {
	Seconds uint64
	Format  string
}

func (u *Uptime) Collect() (*UptimeResult, error) {
	info, err := host.Info()
	if err != nil {
		return nil, fmt.Errorf("uptime: %w", err)
	}

	return &UptimeResult{
		Seconds: info.Uptime,
		Format:  formatUptime(info.Uptime),
	}, nil
}

func formatUptime(s uint64) string {
	d := s / 86400
	h := (s % 86400) / 3600
	m := (s % 3600) / 60

	if d > 0 {
		return fmt.Sprintf("%dd %dh %dm", d, h, m)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}
