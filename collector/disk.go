package collector

import (
	"fmt"
	"log"

	"github.com/shirou/gopsutil/v3/disk"
)

type MountpointConfig struct {
	Name string
	Hide bool
}

type Disk struct {
	Mountpoints map[string]MountpointConfig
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
	for mp, cfg := range d.Mountpoints {
		if cfg.Hide {
			continue
		}

		usage, err := disk.Usage(mp)
		if err != nil {
			log.Printf("disk: skipping %s: %v", mp, err)
			continue
		}

		name := mp
		if cfg.Name != "" {
			name = cfg.Name
		}

		results = append(results, DiskResult{
			Mountpoint: mp,
			Name:       name,
			Total:      usage.Total,
			Used:       usage.Used,
			Free:       usage.Free,
			UsedPct:    usage.UsedPercent,
		})
	}

	return results, nil
}
