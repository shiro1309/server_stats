package collector

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/load"
)

type CPU struct{}

type CPUResult struct {
	TotalPct  float64
	PerCore   []float64
	LoadAvg1  float64
	LoadAvg5  float64
	LoadAvg15 float64
}

func (c *CPU) Collect() (*CPUResult, error) {
	total, err := cpu.Percent(200*time.Millisecond, false)
	if err != nil {
		return nil, fmt.Errorf("cpu total: %w", err)
	}

	perCore, err := cpu.Percent(200*time.Millisecond, true)
	if err != nil {
		return nil, fmt.Errorf("cpu per-core: %w", err)
	}

	avg, err := load.Avg()
	if err != nil {
		return nil, fmt.Errorf("load avg: %w", err)
	}

	res := &CPUResult{
		PerCore:   perCore,
		LoadAvg1:  avg.Load1,
		LoadAvg5:  avg.Load5,
		LoadAvg15: avg.Load15,
	}
	if len(total) > 0 {
		res.TotalPct = total[0]
	}

	return res, nil
}
