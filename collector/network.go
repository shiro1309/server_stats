package collector

import (
	"fmt"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/net"
)

type Network struct {
	// SampleInterval controls how long between the two readings.
	// Shorter = more responsive, slightly more CPU. Default 1s.
	SampleInterval time.Duration
}

type NetworkResult struct {
	Interface  string
	SentPerSec uint64
	RecvPerSec uint64
}

func (n *Network) Collect() ([]NetworkResult, error) {
	interval := n.SampleInterval
	if interval == 0 {
		interval = time.Second
	}

	before, err := net.IOCounters(true)
	if err != nil {
		return nil, fmt.Errorf("network sample 1: %w", err)
	}

	time.Sleep(interval)

	after, err := net.IOCounters(true)
	if err != nil {
		return nil, fmt.Errorf("network sample 2: %w", err)
	}

	// Index first sample by interface name
	bMap := make(map[string]net.IOCountersStat, len(before))
	for _, c := range before {
		bMap[c.Name] = c
	}

	secs := uint64(interval.Seconds())
	if secs == 0 {
		secs = 1
	}

	var results []NetworkResult
	for _, a := range after {
		if isIgnoredInterface(a.Name) {
			continue
		}
		b, ok := bMap[a.Name]
		if !ok {
			continue
		}
		results = append(results, NetworkResult{
			Interface:  a.Name,
			SentPerSec: (a.BytesSent - b.BytesSent) / secs,
			RecvPerSec: (a.BytesRecv - b.BytesRecv) / secs,
		})
	}

	return results, nil
}

func isIgnoredInterface(name string) bool {
	ignored := []string{"lo", "veth", "br-", "docker"}
	for _, prefix := range ignored {
		if name == prefix || strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}
