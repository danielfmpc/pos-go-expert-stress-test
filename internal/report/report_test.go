package report

import (
	"errors"
	"testing"
	"time"
)

func TestGenerate_AllSuccess(t *testing.T) {
	results := make([]Result, 100)
	for i := range results {
		results[i] = Result{StatusCode: 200, Duration: 10 * time.Millisecond}
	}

	r := Generate(results, 1*time.Second)

	if r.TotalRequests != 100 {
		t.Errorf("esperado TotalRequests=100, obtido %d", r.TotalRequests)
	}
	if r.SuccessCount != 100 {
		t.Errorf("esperado SuccessCount=100, obtido %d", r.SuccessCount)
	}
	if r.ErrorCount != 0 {
		t.Errorf("esperado ErrorCount=0, obtido %d", r.ErrorCount)
	}
	if r.StatusDistribution[200] != 100 {
		t.Errorf("esperado StatusDistribution[200]=100, obtido %d", r.StatusDistribution[200])
	}
	if r.TotalTime != 1*time.Second {
		t.Errorf("esperado TotalTime=1s, obtido %v", r.TotalTime)
	}
}

func TestGenerate_MixedStatusCodes(t *testing.T) {
	results := []Result{
		{StatusCode: 200, Duration: 10 * time.Millisecond},
		{StatusCode: 200, Duration: 10 * time.Millisecond},
		{StatusCode: 200, Duration: 10 * time.Millisecond},
		{StatusCode: 404, Duration: 5 * time.Millisecond},
		{StatusCode: 404, Duration: 5 * time.Millisecond},
		{StatusCode: 500, Duration: 20 * time.Millisecond},
	}

	r := Generate(results, 500*time.Millisecond)

	if r.TotalRequests != 6 {
		t.Errorf("esperado TotalRequests=6, obtido %d", r.TotalRequests)
	}
	if r.SuccessCount != 3 {
		t.Errorf("esperado SuccessCount=3, obtido %d", r.SuccessCount)
	}
	if r.StatusDistribution[200] != 3 {
		t.Errorf("esperado StatusDistribution[200]=3, obtido %d", r.StatusDistribution[200])
	}
	if r.StatusDistribution[404] != 2 {
		t.Errorf("esperado StatusDistribution[404]=2, obtido %d", r.StatusDistribution[404])
	}
	if r.StatusDistribution[500] != 1 {
		t.Errorf("esperado StatusDistribution[500]=1, obtido %d", r.StatusDistribution[500])
	}
}

func TestGenerate_WithErrors(t *testing.T) {
	results := []Result{
		{StatusCode: 200, Duration: 10 * time.Millisecond},
		{Error: errors.New("connection refused")},
		{Error: errors.New("timeout")},
		{StatusCode: 200, Duration: 10 * time.Millisecond},
	}

	r := Generate(results, 300*time.Millisecond)

	if r.TotalRequests != 4 {
		t.Errorf("esperado TotalRequests=4, obtido %d", r.TotalRequests)
	}
	if r.SuccessCount != 2 {
		t.Errorf("esperado SuccessCount=2, obtido %d", r.SuccessCount)
	}
	if r.ErrorCount != 2 {
		t.Errorf("esperado ErrorCount=2, obtido %d", r.ErrorCount)
	}
	if r.StatusDistribution[200] != 2 {
		t.Errorf("esperado StatusDistribution[200]=2, obtido %d", r.StatusDistribution[200])
	}
}

func TestGenerate_EmptyResults(t *testing.T) {
	r := Generate([]Result{}, 0)

	if r.TotalRequests != 0 {
		t.Errorf("esperado TotalRequests=0, obtido %d", r.TotalRequests)
	}
	if r.SuccessCount != 0 {
		t.Errorf("esperado SuccessCount=0, obtido %d", r.SuccessCount)
	}
	if r.ErrorCount != 0 {
		t.Errorf("esperado ErrorCount=0, obtido %d", r.ErrorCount)
	}
}

func TestGenerate_AllErrors(t *testing.T) {
	results := []Result{
		{Error: errors.New("err1")},
		{Error: errors.New("err2")},
		{Error: errors.New("err3")},
	}

	r := Generate(results, 100*time.Millisecond)

	if r.TotalRequests != 3 {
		t.Errorf("esperado TotalRequests=3, obtido %d", r.TotalRequests)
	}
	if r.SuccessCount != 0 {
		t.Errorf("esperado SuccessCount=0, obtido %d", r.SuccessCount)
	}
	if r.ErrorCount != 3 {
		t.Errorf("esperado ErrorCount=3, obtido %d", r.ErrorCount)
	}
	if len(r.StatusDistribution) != 0 {
		t.Errorf("esperado StatusDistribution vazia, obtido %v", r.StatusDistribution)
	}
}
