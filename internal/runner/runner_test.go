package runner

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/danielfmpc/pos-go-expert-stress-test/internal/report"
)

// mockRequester é um mock da interface httpclient.Requester para testes.
type mockRequester struct {
	callCount  atomic.Int64
	statusCode int
	delay      time.Duration
}

func (m *mockRequester) Do(url string) report.Result {
	m.callCount.Add(1)
	if m.delay > 0 {
		time.Sleep(m.delay)
	}
	return report.Result{StatusCode: m.statusCode}
}

func TestRun_ExactRequestCount(t *testing.T) {
	mock := &mockRequester{statusCode: 200}
	cfg := Config{
		URL:           "http://test.local",
		TotalRequests: 100,
		Concurrency:   10,
	}

	r := Run(cfg, mock)

	if got := mock.callCount.Load(); got != 100 {
		t.Errorf("esperado 100 chamadas, obtido %d", got)
	}
	if r.TotalRequests != 100 {
		t.Errorf("esperado TotalRequests=100, obtido %d", r.TotalRequests)
	}
}

func TestRun_SequentialExecution(t *testing.T) {
	mock := &mockRequester{statusCode: 200}
	cfg := Config{
		URL:           "http://test.local",
		TotalRequests: 10,
		Concurrency:   1,
	}

	r := Run(cfg, mock)

	if got := mock.callCount.Load(); got != 10 {
		t.Errorf("esperado 10 chamadas, obtido %d", got)
	}
	if r.SuccessCount != 10 {
		t.Errorf("esperado SuccessCount=10, obtido %d", r.SuccessCount)
	}
}

func TestRun_ConcurrencyGreaterThanRequests(t *testing.T) {
	mock := &mockRequester{statusCode: 200}
	cfg := Config{
		URL:           "http://test.local",
		TotalRequests: 3,
		Concurrency:   10,
	}

	r := Run(cfg, mock)

	if got := mock.callCount.Load(); got != 3 {
		t.Errorf("esperado 3 chamadas, obtido %d", got)
	}
	if r.TotalRequests != 3 {
		t.Errorf("esperado TotalRequests=3, obtido %d", r.TotalRequests)
	}
}

func TestRun_ReportContainsCorrectStatusDistribution(t *testing.T) {
	mock := &mockRequester{statusCode: 404}
	cfg := Config{
		URL:           "http://test.local",
		TotalRequests: 50,
		Concurrency:   5,
	}

	r := Run(cfg, mock)

	if r.StatusDistribution[404] != 50 {
		t.Errorf("esperado StatusDistribution[404]=50, obtido %d", r.StatusDistribution[404])
	}
	if r.SuccessCount != 0 {
		t.Errorf("esperado SuccessCount=0, obtido %d", r.SuccessCount)
	}
}

func TestRun_TotalTimeIsPositive(t *testing.T) {
	mock := &mockRequester{statusCode: 200, delay: 1 * time.Millisecond}
	cfg := Config{
		URL:           "http://test.local",
		TotalRequests: 10,
		Concurrency:   2,
	}

	r := Run(cfg, mock)

	if r.TotalTime <= 0 {
		t.Errorf("esperado TotalTime > 0, obtido %v", r.TotalTime)
	}
}

func TestRun_SingleRequest(t *testing.T) {
	mock := &mockRequester{statusCode: 200}
	cfg := Config{
		URL:           "http://test.local",
		TotalRequests: 1,
		Concurrency:   1,
	}

	r := Run(cfg, mock)

	if got := mock.callCount.Load(); got != 1 {
		t.Errorf("esperado 1 chamada, obtido %d", got)
	}
	if r.TotalRequests != 1 {
		t.Errorf("esperado TotalRequests=1, obtido %d", r.TotalRequests)
	}
	if r.SuccessCount != 1 {
		t.Errorf("esperado SuccessCount=1, obtido %d", r.SuccessCount)
	}
}
