package scanner

import (
	"context"
	"sync"
)

// RunPool scans URLs concurrently and returns reports in input order. It uses
// at least one worker and marks URLs not dispatched before cancellation as
// cancelled.
func RunPool(ctx context.Context, scanner *Scanner, urls []string, workers int) []ScanReport {
	if workers < 1 {
		workers = 1
	}

	reports := make([]ScanReport, len(urls))
	jobs := make(chan int)

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for index := range jobs {
				reports[index] = scanner.Scan(ctx, urls[index])
			}
		}()
	}

sendLoop:
	for index := range urls {
		select {
		case jobs <- index:
		case <-ctx.Done():
			break sendLoop
		}
	}
	close(jobs)
	wg.Wait()

	for index, url := range urls {
		if reports[index].URL == "" {
			reports[index] = ScanReport{
				URL:     url,
				Error:   "scan cancelled",
				Success: false,
			}
		}
	}
	return reports
}
