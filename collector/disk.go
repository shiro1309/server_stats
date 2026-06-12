package collector

import (
	"fmt"
	"log"

	"github.com/shirou/gopsutil/v3/disk"
)

type MountpointConfig struct {
	Path string
	Name string
	Hide bool
}

type Disk struct {
	// Slice instead of map to preserve the order defined in MOUNTPOINTS
	Mountpoints []MountpointConfig
}

type DiskResult struct {
	Mountpoint string
	Name       string
	Total      uint64
	Used       uint64
	Free       uint64
	UsedPct    float64
}

func (d *Disk) Collect() ([]DiskResult, error) {
	if len(d.Mountpoints) == 0 {
		return nil, fmt.Errorf("no mountpoints configured — set MOUNTPOINTS env var")
	}

	var results []DiskResult
	for _, cfg := range d.Mountpoints {
		if cfg.Hide {
			continue
		}

		usage, err := disk.Usage(cfg.Path)
		if err != nil {
			log.Printf("disk: skipping %s: %v", cfg.Path, err)
			continue
		}

		name := cfg.Path
		if cfg.Name != "" {
			name = cfg.Name
		}

		results = append(results, DiskResult{
			Mountpoint: cfg.Path,
			Name:       name,
			Total:      usage.Total,
			Used:       usage.Used,
			Free:       usage.Free,
			UsedPct:    usage.UsedPercent,
		})
	}

	return results, nil
}
