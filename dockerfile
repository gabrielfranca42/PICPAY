# ==============================================================================
# ESTÁGIO 1: BUILDER
# ==============================================================================
# Fundamentação: Utiliza a imagem oficial do Go baseada em Alpine Linux para menor footprint durante o build.
FROM golang:1.22-alpine AS builder

# Instalação de dependências do sistema operacional necessárias para compilação e execução
# tzdata: Fornece informações de fuso horário, crítico para logs e registros de transações (timestamps).
# ca-certificates: Essencial para que o cliente HTTP do Go possa validar os certificados TLS/SSL ao consumir os mocks externos em HTTPS.
RUN apk update && apk add --no-cache git ca-certificates tzdata && update-ca-certificates

# Implementação de Segurança: Princípio do Menor Privilégio (PoLP)
# Fundamentação: Contêineres não devem rodar como root. Cria-se um usuário sem privilégios.
ENV USER=appuser
ENV UID=10001
RUN adduser \
    --disabled-password \
    --gecos "" \
    --home "/nonexistent" \
    --shell "/sbin/nologin" \
    --no-create-home \
    --uid "${UID}" \
    "${USER}"

# Definição do diretório de trabalho interno
WORKDIR /build

# Gestão de Dependências do Go
# Fundamentação: Copiar go.mod e go.sum isoladamente aproveita o cache de camadas do Docker (Layer Caching).
# A instrução go mod download só será reexecutada se estes arquivos sofrerem mutação (hash SHA).
COPY go.mod go.sum ./
RUN go mod download

# Cópia integral do código-fonte para o contexto de build
COPY . .

# Processo de Compilação Estática (Cross-Compilation)
# CGO_ENABLED=0: Desabilita a ligação CGO, forçando a geração de um binário 100% estaticamente linkado. Necessário para execução na imagem 'scratch'.
# GOOS=linux GOARCH=amd64: Define os targets de sistema operacional e arquitetura do processador.
# -ldflags="-w -s": Remove a tabela de símbolos DWARF (-w) e as informações de debug (-s), reduzindo significativamente o tamanho final do binário executável.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /go/bin/api cmd/api/main.go

# ==============================================================================
# ESTÁGIO 2: RUNTIME (PRODUÇÃO)
# ==============================================================================
# Fundamentação: Imagem base 'scratch' é um descritor de contêiner completamente vazio da Docker.
# Referência: https://hub.docker.com/_/scratch
FROM scratch

# Importação de artefatos essenciais do estágio 'builder'
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

# Importação do binário compilado
COPY --from=builder /go/bin/api /go/bin/api

# Declaração de usuário não-privilegiado
USER appuser:appuser

# Exposição da porta de comunicação padrão de rede do serviço HTTP
EXPOSE 8080

# Ponto de entrada invariável do contêiner (PID 1)
ENTRYPOINT ["/go/bin/api"]