package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/danielfmpc/pos-go-expert-stress-test/internal/httpclient"
	"github.com/danielfmpc/pos-go-expert-stress-test/internal/runner"
	"github.com/spf13/cobra"
)

var (
	url         string
	requests    int
	concurrency int
)

var rootCmd = &cobra.Command{
	Use:   "stress-test",
	Short: "Ferramenta CLI para testes de carga em serviços web",
	Long: `Ferramenta CLI para testes de carga em serviços web.
			Realiza requisições HTTP concorrentes para a URL informada e gera
			um relatório detalhado com tempo total de execução, quantidade de
			requests realizados, status codes HTTP e distribuição de erros.`,
	Example: `  stress-test --url=http://google.com --requests=100 --concurrency=10
			stress-test -u http://api.example.com -r 500 -c 50
			docker run stress-test --url=http://google.com --requests=1000 --concurrency=10`,

	RunE: func(cmd *cobra.Command, args []string) error {
		if url == "" {
			return fmt.Errorf("a flag --url é obrigatória")
		}
		if requests <= 0 {
			return fmt.Errorf("--requests deve ser maior que 0")
		}
		if concurrency <= 0 {
			return fmt.Errorf("--concurrency deve ser maior que 0")
		}
		if concurrency > requests {
			return fmt.Errorf("--concurrency (%d) não pode ser maior que --requests (%d)", concurrency, requests)
		}

		client := httpclient.NewHTTPClient(10 * time.Second)

		cfg := runner.Config{
			URL:           url,
			TotalRequests: requests,
			Concurrency:   concurrency,
		}

		fmt.Printf("Iniciando stress test...\n")
		fmt.Printf("URL: %s | Requests: %d | Concorrência: %d\n\n", url, requests, concurrency)

		report := runner.Run(cfg, client)
		report.Print()

		return nil
	},
}

func init() {
	rootCmd.Flags().StringVarP(&url, "url", "u", "", "URL do serviço a ser testado (obrigatório)")
	rootCmd.Flags().IntVarP(&requests, "requests", "r", 1, "Número total de requisições a serem realizadas")
	rootCmd.Flags().IntVarP(&concurrency, "concurrency", "c", 1, "Número de chamadas simultâneas")

	_ = rootCmd.MarkFlagRequired("url")
}

// Execute executa o comando root da CLI.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
