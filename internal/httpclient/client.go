package httpclient

import (
	"net/http"
	"time"

	"github.com/danielfmpc/pos-go-expert-stress-test/internal/report"
)

// Requester define a interface para realizar requisições HTTP.
// Permite injeção de mock nos testes do runner.
type Requester interface {
	Do(url string) report.Result
}

// HTTPClient implementa Requester usando net/http.
type HTTPClient struct {
	client *http.Client
}

// NewHTTPClient cria um novo HTTPClient com timeout configurável.
func NewHTTPClient(timeout time.Duration) *HTTPClient {
	return &HTTPClient{
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// Do realiza uma requisição GET para a URL informada e retorna o resultado.
func (h *HTTPClient) Do(url string) report.Result {
	start := time.Now()

	resp, err := h.client.Get(url)
	duration := time.Since(start)

	if err != nil {
		return report.Result{
			Duration: duration,
			Error:    err,
		}
	}
	defer resp.Body.Close()

	return report.Result{
		StatusCode: resp.StatusCode,
		Duration:   duration,
	}
}
