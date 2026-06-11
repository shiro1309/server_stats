package collector

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/mem"
)

type Memory struct{}

type MemoryResult struct {
	Total   uint64
	Used    uint64
	Free    uint64
	UsedPct float64
}

func (m *Memory) Collect() (*MemoryResult, error) {
	vm, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("memory: %w", err)
	}

	return &MemoryResult{
		Total:   vm.Total,
		Used:    vm.Used,
		Free:    vm.Free,
		UsedPct: vm.UsedPercent,
	}, nil
}
