package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type result struct {
	latency time.Duration
	status  int
	failed  bool
}

func main() {
	url := flag.String("url", "", "mål-URL (din egen tjeneste)")
	concurrency := flag.Int("c", 10, "antal samtidige workers")
	duration := flag.Duration("d", 10*time.Second, "testens varighed, fx 30s, 1m")
	timeout := flag.Duration("timeout", 10*time.Second, "timeout pr. forespørgsel")
	flag.Parse()

	if *url == "" {
		fmt.Println("brug: loadtest -url https://din-tjeneste.example -c 50 -d 30s")
		os.Exit(1)
	}

	client := &http.Client{
		Timeout: *timeout,
		Transport: &http.Transport{
			MaxIdleConns:        *concurrency * 2,
			MaxIdleConnsPerHost: *concurrency * 2,
		},
	}

	var wg sync.WaitGroup
	results := make(chan result, 1024)
	deadline := time.Now().Add(*duration)
	start := time.Now()

	// Start én goroutine pr. "worker". De kører alle i parallel.
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for time.Now().Before(deadline) {
				reqStart := time.Now()
				resp, err := client.Get(*url)
				lat := time.Since(reqStart)
				if err != nil {
					results <- result{latency: lat, failed: true}
					continue
				}
				io.Copy(io.Discard, resp.Body) // tøm kroppen, så forbindelsen kan genbruges
				resp.Body.Close()
				results <- result{latency: lat, status: resp.StatusCode}
			}
		}()
	}

	// Samler alle resultater op imens.
	var collected []result
	done := make(chan struct{})
	go func() {
		for r := range results {
			collected = append(collected, r)
		}
		close(done)
	}()

	wg.Wait()
	close(results)
	<-done

	report(collected, time.Since(start))
}

func report(results []result, elapsed time.Duration) {
	if len(results) == 0 {
		fmt.Println("ingen forespørgsler gennemført")
		return
	}

	var success, failed int
	statuses := map[int]int{}
	var lats []time.Duration
	for _, r := range results {
		if r.failed {
			failed++
			continue
		}
		success++
		statuses[r.status]++
		lats = append(lats, r.latency)
	}
	sort.Slice(lats, func(i, j int) bool { return lats[i] < lats[j] })

	fmt.Printf("\n--- resultat ---\n")
	fmt.Printf("varighed:      %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("forespørgsler: %d\n", len(results))
	fmt.Printf("ok / fejlet:   %d / %d\n", success, failed)
	fmt.Printf("gennemstrøm.:  %.1f req/s\n", float64(len(results))/elapsed.Seconds())
	if len(lats) > 0 {
		fmt.Printf("latency min:   %s\n", lats[0].Round(time.Microsecond))
		fmt.Printf("latency p50:   %s\n", percentile(lats, 50))
		fmt.Printf("latency p95:   %s\n", percentile(lats, 95))
		fmt.Printf("latency p99:   %s\n", percentile(lats, 99))
		fmt.Printf("latency max:   %s\n", lats[len(lats)-1].Round(time.Microsecond))
	}
	fmt.Printf("statuskoder:   %v\n", statuses)
}

func percentile(sorted []time.Duration, p int) time.Duration {
	idx := p * len(sorted) / 100
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx].Round(time.Microsecond)
}