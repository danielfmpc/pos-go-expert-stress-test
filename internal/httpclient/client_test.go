package httpclient

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPClient_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewHTTPClient(5 * time.Second)
	result := client.Do(server.URL)

	if result.Error != nil {
		t.Fatalf("erro inesperado: %v", result.Error)
	}
	if result.StatusCode != 200 {
		t.Errorf("esperado StatusCode=200, obtido %d", result.StatusCode)
	}
	if result.Duration <= 0 {
		t.Errorf("esperado Duration > 0, obtido %v", result.Duration)
	}
}

func TestHTTPClient_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewHTTPClient(5 * time.Second)
	result := client.Do(server.URL)

	if result.Error != nil {
		t.Fatalf("erro inesperado: %v", result.Error)
	}
	if result.StatusCode != 404 {
		t.Errorf("esperado StatusCode=404, obtido %d", result.StatusCode)
	}
}

func TestHTTPClient_InternalServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewHTTPClient(5 * time.Second)
	result := client.Do(server.URL)

	if result.Error != nil {
		t.Fatalf("erro inesperado: %v", result.Error)
	}
	if result.StatusCode != 500 {
		t.Errorf("esperado StatusCode=500, obtido %d", result.StatusCode)
	}
}

func TestHTTPClient_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewHTTPClient(100 * time.Millisecond)
	result := client.Do(server.URL)

	if result.Error == nil {
		t.Error("esperado erro de timeout, mas não ocorreu")
	}
}

func TestHTTPClient_ConnectionRefused(t *testing.T) {
	client := NewHTTPClient(1 * time.Second)
	result := client.Do("http://localhost:1") // porta improvável de estar aberta

	if result.Error == nil {
		t.Error("esperado erro de conexão, mas não ocorreu")
	}
}
