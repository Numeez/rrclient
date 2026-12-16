package main

import (
	"fmt"
	"slices"
	"time"
)

func printReport(cfg config, results []result) {
	var all []time.Duration
	totalErrors := 0
	for _, r := range results {
		all = append(all, r.latencies...)
		totalErrors += r.errors
	}

	fmt.Printf("cmd=%s conns=%d size=%dB keys=%d warmup=%v duration=%v\n",
		cfg.cmd, cfg.connections, cfg.size, cfg.keys, cfg.warmup, cfg.duration)
	fmt.Printf("requests:  %d successful, %d errors\n", len(all), totalErrors)

	if len(all) == 0 {
		fmt.Println("no successful requests: nothing to report")
		return
	}

	opsPerSec := float64(len(all)) / cfg.duration.Seconds()
	fmt.Printf("ops/sec:   %.0f\n", opsPerSec)

	slices.Sort(all)
	percentile := func(p float64) time.Duration {
		i := int(float64(len(all)) * p / 100)
		if i >= len(all) {
			i = len(all) - 1
		}
		return all[i]
	}

	fmt.Printf("latency:   p50=%v p90=%v p99=%v p99.9=%v max=%v\n",
		percentile(50), percentile(90), percentile(99), percentile(99.9), all[len(all)-1])
}
