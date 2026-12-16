package main

import (
	"context"
	"flag"
	"fmt"
	"log"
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
	if err := prefill(cfg); err != nil {
		log.Fatal(err)
	}
	start := time.Now()
	measureFrom := start.Add(cfg.warmup)
	stopAt := measureFrom.Add(cfg.duration)
	wg := sync.WaitGroup{}
	for i := range cfg.connections {
		wg.Add(1)
		go worker(context.Background(), &wg, cfg, measureFrom, stopAt, &results[i])
	}

	wg.Wait()

	printReport(cfg, results)

}
