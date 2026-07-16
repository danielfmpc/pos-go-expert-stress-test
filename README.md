# Stress Test CLI

Ferramenta de linha de comando em Go para realizar testes de carga em serviços web.

Distribui requisições HTTP concorrentes para uma URL alvo e gera um relatório detalhado com tempo total, status codes e distribuição de erros.

## Arquitetura

```mermaid
graph TD
    A["main.go"] --> B["cmd/root.go<br/>(Cobra CLI)"]
    B --> C["internal/runner<br/>(Worker Pool)"]
    C --> D["internal/httpclient<br/>(Interface Requester)"]
    C --> E["internal/report<br/>(Agregação + Print)"]
    D -->|"HTTP GET"| F["Serviço Web"]
```

### Estrutura de Diretórios

```
├── cmd/
│   └── root.go                # Comando Cobra com flags e validações
├── internal/
│   ├── httpclient/
│   │   ├── client.go          # Interface Requester + implementação HTTP
│   │   └── client_test.go
│   ├── report/
│   │   ├── report.go          # Agregação e formatação do relatório
│   │   └── report_test.go
│   └── runner/
│       ├── runner.go          # Worker pool concorrente
│       └── runner_test.go
├── main.go
├── Dockerfile
└── go.mod
```

## Fluxo de Execução

```mermaid
sequenceDiagram
    participant CLI as Cobra CLI
    participant Runner as Runner
    participant Workers as Workers (goroutines)
    participant Canal as Canal jobs
    participant HTTP as HTTPClient
    participant Server as Serviço Web

    CLI->>Runner: Run(config, client)
    Runner->>Runner: Cria slice results[N]
    Runner->>Canal: Cria canal bufferizado
    Runner->>Workers: Inicia N workers (wg.Go)

    loop Para cada requisição
        Runner->>Canal: Envia índice (jobs <- i)
        Canal->>Workers: Worker livre consome índice
        Workers->>HTTP: client.Do(url)
        HTTP->>Server: GET request
        Server-->>HTTP: Response (status code)
        HTTP-->>Workers: Result{StatusCode, Duration}
        Workers->>Workers: results[idx] = result
    end

    Runner->>Canal: close(jobs)
    Runner->>Workers: wg.Wait()
    Workers-->>Runner: Todos finalizaram
    Runner->>CLI: report.Generate(results, totalTime)
    CLI->>CLI: report.Print()
```

## Uso

### Flags

| Flag | Alias | Obrigatório | Default | Descrição |
|------|-------|:-----------:|:-------:|-----------|
| `--url` | `-u` | ✅ | — | URL do serviço a ser testado |
| `--requests` | `-r` | ❌ | 1 | Número total de requisições |
| `--concurrency` | `-c` | ❌ | 1 | Número de chamadas simultâneas |

### Execução Local

```bash
go run main.go --url=http://google.com --requests=100 --concurrency=10
```

### Execução via Docker

```bash
# Build da imagem
docker build -t stress-test .

# Execução
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

### Ajuda

```bash
go run main.go --help
```

Saída:

```
Ferramenta CLI para testes de carga em serviços web.

Usage:
  stress-test [flags]

Examples:
  stress-test --url=http://google.com --requests=100 --concurrency=10
  stress-test -u http://api.example.com -r 500 -c 50

Flags:
  -c, --concurrency int   Número de chamadas simultâneas (default 1)
  -h, --help              help for stress-test
  -r, --requests int      Número total de requisições a serem realizadas (default 1)
  -u, --url string        URL do serviço a ser testado (obrigatório)
```

## Exemplo de Relatório

```
=============================================
        RELATÓRIO DE STRESS TEST
=============================================
Tempo total:            768ms
Total de requests:      10
Requests com HTTP 200:  10

Distribuição de status codes:
  HTTP 200: 10
=============================================
```

## Testes

```bash
go test ./... -v -cover
```

## Tecnologias

- **Go 1.25** — linguagem principal
- **Cobra CLI** — parsing de comandos e flags
- **Docker** — empacotamento (multi-stage build com Alpine)
