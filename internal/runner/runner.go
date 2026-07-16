package runner

import (
	"sync"
	"time"

	"github.com/danielfmpc/pos-go-expert-stress-test/internal/httpclient"
	"github.com/danielfmpc/pos-go-expert-stress-test/internal/report"
)

type Config struct {
	URL           string
	TotalRequests int
	Concurrency   int
}

func Run(cfg Config, client httpclient.Requester) *report.Report {
	results := make([]report.Result, cfg.TotalRequests)
	jobs := make(chan int, cfg.TotalRequests)

	var wg sync.WaitGroup

	start := time.Now()

	for w := 0; w < cfg.Concurrency; w++ {
		wg.Go(func() {
			for idx := range jobs {
				results[idx] = client.Do(cfg.URL)
			}
		})
	}

	for i := 0; i < cfg.TotalRequests; i++ {
		jobs <- i
	}
	close(jobs)

	wg.Wait()

	totalTime := time.Since(start)

	return report.Generate(results, totalTime)
}
