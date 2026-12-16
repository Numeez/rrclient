package main

import (
	"flag"
	"fmt"
	"os"
	"sync"
	"time"
)

func main() {
	cfg := InitConfig()
	if err := cfg.validate(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		flag.Usage()
		os.Exit(2)
	}
	results := make([]result, cfg.connections)
	start := time.Now()
	measureFrom := start.Add(cfg.warmup)
	stopAt := measureFrom.Add(cfg.duration)
	wg := sync.WaitGroup{}
	for i := range cfg.connections {
		wg.Add(1)
		go worker(&wg, cfg.address, measureFrom, stopAt, &results[i])
	}

	wg.Wait()

	printReport(cfg, results)

}
