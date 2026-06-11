package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/you/server-stats-agent/collector"
)

type Config struct {
	Port        string
	Token       string
	ServerName  string
	Mountpoints map[string]collector.MountpointConfig

	// Collectors — all enabled by default
	CollectCPU     bool
	CollectMemory  bool
	CollectDisk    bool
	CollectNetwork bool
	CollectUptime  bool
	CollectDocker  bool
}

func initEnv() {
	f, err := os.Open(".env")
	if err != nil {
		return // silently skip — expected in production
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			key := strings.TrimSpace(k)
			val := strings.Trim(strings.TrimSpace(v), `"'`)
			// Don't overwrite vars already set in the environment
			if os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
	}
}

func main() {
	port := flag.String("port", "27973", "Port to listen on")
	token := flag.String("token", "", "Bearer token (leave empty to disable auth)")
	name := flag.String("name", mustHostname(), "Server display name")

	collectCPU := flag.Bool("collect-cpu", true, "Collect CPU stats")
	collectMemory := flag.Bool("collect-memory", true, "Collect memory stats")
	collectDisk := flag.Bool("collect-disk", true, "Collect disk stats")
	collectNetwork := flag.Bool("collect-network", true, "Collect network stats")
	collectUptime := flag.Bool("collect-uptime", true, "Collect uptime")
	collectDocker := flag.Bool("collect-docker", true, "Collect Docker stats")

	flag.Parse()

	initEnv()

	cfg := Config{
		Port:           *port,
		Token:          *token,
		ServerName:     *name,
		Mountpoints:    parseMountpointsEnv(os.Getenv("MOUNTPOINTS")),
		CollectCPU:     *collectCPU,
		CollectMemory:  *collectMemory,
		CollectDisk:    *collectDisk,
		CollectNetwork: *collectNetwork,
		CollectUptime:  *collectUptime,
		CollectDocker:  *collectDocker,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/stats", authMiddleware(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
		resp, err := gather(cfg)
		if err != nil {
			log.Printf("gather error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(resp)
	}))

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	log.Printf("server-stats-agent listening on :%s (name: %s)", cfg.Port, cfg.ServerName)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}

func gather(cfg Config) (*StatsResponse, error) {
	resp := &StatsResponse{
		ServerName:  cfg.ServerName,
		CollectedAt: time.Now().UTC().Format(time.RFC3339),
	}

	if cfg.CollectCPU {
		c := &collector.CPU{}
		res, err := c.Collect()
		if err != nil {
			log.Printf("cpu collector: %v", err)
		} else {
			resp.CPU = &CPUStats{
				TotalPct:  res.TotalPct,
				PerCore:   res.PerCore,
				LoadAvg1:  res.LoadAvg1,
				LoadAvg5:  res.LoadAvg5,
				LoadAvg15: res.LoadAvg15,
			}
		}
	}

	if cfg.CollectMemory {
		c := &collector.Memory{}
		res, err := c.Collect()
		if err != nil {
			log.Printf("memory collector: %v", err)
		} else {
			resp.Memory = &MemoryStats{
				Total:   res.Total,
				Used:    res.Used,
				Free:    res.Free,
				UsedPct: res.UsedPct,
			}
		}
	}

	if cfg.CollectDisk {
		c := &collector.Disk{Mountpoints: cfg.Mountpoints}
		res, err := c.Collect()
		if err != nil {
			log.Printf("disk collector: %v", err)
		} else {
			for _, d := range res {
				resp.Disks = append(resp.Disks, DiskStats{
					Mountpoint: d.Mountpoint,
					Name:       d.Name,
					Total:      d.Total,
					Used:       d.Used,
					Free:       d.Free,
					UsedPct:    d.UsedPct,
				})
			}
		}
	}

	if cfg.CollectNetwork {
		c := &collector.Network{SampleInterval: time.Second}
		res, err := c.Collect()
		if err != nil {
			log.Printf("network collector: %v", err)
		} else {
			for _, n := range res {
				resp.Network = append(resp.Network, NetworkStats{
					Interface:  n.Interface,
					SentPerSec: n.SentPerSec,
					RecvPerSec: n.RecvPerSec,
				})
			}
		}
	}

	if cfg.CollectUptime {
		c := &collector.Uptime{}
		res, err := c.Collect()
		if err != nil {
			log.Printf("uptime collector: %v", err)
		} else {
			resp.Uptime = &UptimeStats{
				Seconds: res.Seconds,
				Format:  res.Format,
			}
		}
	}

	if cfg.CollectDocker {
		c := collector.NewDocker()
		res, err := c.Collect()
		if err != nil {
			log.Printf("docker collector: %v", err)
		} else {
			ds := &DockerStats{Running: res.Running}
			for _, ct := range res.Containers {
				ds.Containers = append(ds.Containers, ContainerStats{
					ID:       ct.ID,
					Name:     ct.Name,
					Image:    ct.Image,
					Status:   ct.Status,
					CPUPct:   ct.CPUPct,
					MemUsed:  ct.MemUsed,
					MemLimit: ct.MemLimit,
					MemPct:   ct.MemPct,
				})
			}
			resp.Docker = ds
		}
	}

	return resp, nil
}

func authMiddleware(token string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if token != "" && r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func mustHostname() string {
	h, _ := os.Hostname()
	return h
}

func parseMountpointsEnv(env string) map[string]collector.MountpointConfig {
	result := map[string]collector.MountpointConfig{}
	if env == "" {
		return result
	}
	for _, entry := range strings.Split(env, ",") {
		parts := strings.SplitN(strings.TrimSpace(entry), ":", 2)
		if len(parts) == 0 || parts[0] == "" {
			continue
		}
		name := ""
		if len(parts) == 2 {
			name = parts[1]
		}
		result[parts[0]] = collector.MountpointConfig{Name: name}
	}
	return result
}
