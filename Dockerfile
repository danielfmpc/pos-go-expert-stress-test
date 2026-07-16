# syntax=docker/dockerfile:1

# ============================
# Etapa 1: Build
# ============================
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copia os arquivos de dependência primeiro (cache de layers)
COPY go.mod go.sum ./
RUN go mod download

# Copia o restante do código
COPY . .

# Compila binário estático
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /stress-test .

# ============================
# Etapa 2: Runtime
# ============================
FROM alpine:3.22

# Certificados para requisições HTTPS
RUN apk --no-cache add ca-certificates

COPY --from=builder /stress-test /usr/local/bin/stress-test

ENTRYPOINT ["stress-test"]
