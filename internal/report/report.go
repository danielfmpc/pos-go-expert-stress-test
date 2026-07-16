package report

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Result representa o resultado de uma única requisição HTTP.
type Result struct {
	StatusCode int
	Duration   time.Duration
	Error      error
}

// Report contém os dados agregados da execução do stress test.
type Report struct {
	TotalTime          time.Duration
	TotalRequests      int
	SuccessCount       int
	ErrorCount         int
	StatusDistribution map[int]int
}

// Generate agrega uma lista de resultados individuais e gera o relatório consolidado.
func Generate(results []Result, totalTime time.Duration) *Report {
	r := &Report{
		TotalTime:          totalTime,
		TotalRequests:      len(results),
		StatusDistribution: make(map[int]int),
	}

	for _, res := range results {
		if res.Error != nil {
			r.ErrorCount++
			continue
		}
		r.StatusDistribution[res.StatusCode]++
		if res.StatusCode == 200 {
			r.SuccessCount++
		}
	}

	return r
}

// Print exibe o relatório formatado no console.
func (r *Report) Print() {
	separator := strings.Repeat("=", 45)

	fmt.Println(separator)
	fmt.Println("        RELATÓRIO DE STRESS TEST")
	fmt.Println(separator)
	fmt.Printf("Tempo total:            %v\n", r.TotalTime.Round(time.Millisecond))
	fmt.Printf("Total de requests:      %d\n", r.TotalRequests)
	fmt.Printf("Requests com HTTP 200:  %d\n", r.SuccessCount)

	if r.ErrorCount > 0 {
		fmt.Printf("Requests com erro:      %d\n", r.ErrorCount)
	}

	fmt.Println()
	fmt.Println("Distribuição de status codes:")

	codes := make([]int, 0, len(r.StatusDistribution))
	for code := range r.StatusDistribution {
		codes = append(codes, code)
	}
	sort.Ints(codes)

	for _, code := range codes {
		fmt.Printf("  HTTP %d: %d\n", code, r.StatusDistribution[code])
	}

	if r.ErrorCount > 0 {
		fmt.Printf("  Erros:   %d\n", r.ErrorCount)
	}

	fmt.Println(separator)
}
