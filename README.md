# 🚀 Go S3 Uploader

API em **Go (Golang)** para upload de arquivos em um bucket **S3**, com suporte a **upload múltiplo**, **presigned URLs**, **listagem de buckets/objetos** e **health checks**. Construída com **Gin**, **AWS SDK for Go v2** e **Zap** para logging estruturado.

Ideal para servir como **backend de upload de arquivos** em sistemas web, com suporte nativo a desenvolvimento local via **LocalStack**.

---

## 🧩 Funcionalidades

- ✅ Upload de arquivo único (`multipart/form-data`)
- ✅ Upload múltiplo com processamento **paralelo** (worker pool com semáforo)
- ✅ Geração de **presigned URLs** para upload direto do cliente (sem passar pela API)
- ✅ Listagem de buckets e objetos S3 (com paginação via `continuation_token`)
- ✅ Health check da aplicação e do S3
- ✅ Validação de extensão/tamanho de arquivo e detecção de `Content-Type` real (`http.DetectContentType`)
- ✅ CORS configurável por ambiente
- ✅ Logging estruturado em JSON (Zap)
- ✅ Graceful shutdown (`SIGINT`/`SIGTERM`)
- ✅ Server-side encryption (AES256) nos objetos enviados

---

## 🛠️ Stack

| Categoria       | Tecnologia                                                        |
|-----------------|--------------------------------------------------------------------|
| Linguagem       | Go 1.25                                                            |
| Web Framework   | [Gin](https://github.com/gin-gonic/gin)                            |
| Cliente AWS     | [AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2)          |
| Logging         | [Zap](https://github.com/uber-go/zap)                              |
| Config          | [godotenv](https://github.com/joho/godotenv)                       |
| Ambiente local  | [LocalStack](https://www.localstack.cloud/) + Docker Compose       |

---

## 📁 Estrutura do projeto

```
cmd/
  main.go                       # entrypoint, wiring e graceful shutdown
internal/
  config/
    server_config.go            # carregamento de configuração via env vars
  handlers/
    bucket_handler.go           # rotas de bucket/objetos/health S3
    upload_handler.go           # rotas de upload e presigned URL
  middlewares/
    cors_middleware.go          # CORS condicional por ambiente
    log_middleware.go           # logging estruturado de requisições
  responses/
    presigned_url_response.go
    s3_object_response.go
  server/
    router.go                   # definição das rotas
  services/
    presigned_services.go       # geração de presigned URLs
    s3_services.go               # ListBuckets, ListObjects, HealthCheck
    upload_services.go          # upload de arquivos para o S3
  utils/
    env.go                      # helpers de leitura de env vars
    files.go                    # geração de chave, detecção de content-type
    logging.go                  # configuração do Zap
docker-compose.yml               # LocalStack para desenvolvimento
Makefile                         # automação de setup/dev/build/test
```

---

## ⚙️ Pré-requisitos

- [Go 1.25+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) e Docker Compose
- [AWS CLI](https://aws.amazon.com/cli/) (usado para criar o bucket no LocalStack)

---

## 🚀 Quick Start (com Makefile)

```bash
# 1️⃣ Setup completo: sobe o LocalStack, cria o bucket e baixa as dependências
make setup

# 2️⃣ Inicia o servidor em modo desenvolvimento
make dev

# Em outro terminal, teste a API:
curl http://localhost:8080/health-check
```

Para ver todos os comandos disponíveis:

```bash
make help
```

### Principais comandos do Makefile

| Comando              | Descrição                                                      |
|----------------------|------------------------------------------------------------------|
| `make setup`         | Sobe o LocalStack, cria o bucket e baixa as dependências         |
| `make dev`           | Sobe o LocalStack (se necessário) e roda a API em modo dev       |
| `make build`         | Compila o binário em `./bin/go-s3-uploader`                      |
| `make run`           | Compila e executa o binário                                      |
| `make test`          | Roda os testes com coverage (`coverage.html`)                    |
| `make test-unit`     | Roda apenas os testes unitários (`-short`)                       |
| `make lint`          | Roda o `golangci-lint`                                           |
| `make fmt`           | Formata o código (`go fmt` + `goimports`)                        |
| `make docker-up`     | Sobe o container do LocalStack                                   |
| `make docker-down`   | Derruba o container do LocalStack                                |
| `make docker-logs`   | Mostra os logs do LocalStack                                     |
| `make docker-clean`  | Derruba o LocalStack e remove os volumes                         |
| `make setup-bucket`  | Cria o bucket S3 no LocalStack                                   |
| `make health`        | Verifica a saúde do LocalStack                                   |
| `make deps`          | Baixa e verifica as dependências (`go mod download/verify`)      |
| `make tidy`          | Roda `go mod tidy`                                                |
| `make clean`         | Remove binários e arquivos de coverage                           |
| `make all`           | Roda `fmt`, `lint`, `test` e `build` em sequência                 |

---

## 🧰 Configuração manual (sem Makefile)

### 1️⃣ Crie um arquivo `.env` na raiz do projeto

```bash
AWS_ACCESS_KEY_ID=test
AWS_SECRET_ACCESS_KEY=test
AWS_REGION=us-east-1
AWS_ENDPOINT_URL=http://localhost:4566
AWS_S3_FORCE_PATH_STYLE=true

S3_UPLOAD_BUCKET=uploads
S3_MAX_FILE_SIZE=10485760
S3_PRESIGNED_URL_EXPIRATION=900

SERVER_HOST=0.0.0.0
SERVER_PORT=8080
ENVIRONMENT=development
ALLOWED_ORIGINS=*

ALLOWED_FILE_EXTENSIONS=.jpg,.jpeg,.png,.pdf,.txt
ALLOWED_MIME_TYPES=image/jpeg,image/png,application/pdf,text/plain

LOG_LEVEL=info
LOG_OUTPUT=logs.json
```

> Se o `.env` não existir, a aplicação continua funcionando normalmente usando as variáveis de ambiente do sistema (ou os valores padrão acima).

### 2️⃣ Suba o LocalStack

```bash
docker-compose up -d
```

### 3️⃣ Crie o bucket S3

```bash
aws --endpoint-url=http://localhost:4566 s3 mb s3://uploads
aws --endpoint-url=http://localhost:4566 s3 ls
```

### 4️⃣ Execute a aplicação

```bash
go run cmd/main.go
```

---

## 🔧 Variáveis de ambiente

| Variável                      | Padrão                                              | Descrição                                             |
|-------------------------------|------------------------------------------------------|--------------------------------------------------------|
| `SERVER_HOST`                 | `0.0.0.0`                                            | Host em que o servidor escuta                          |
| `SERVER_PORT`                 | `8080`                                               | Porta do servidor                                       |
| `ENVIRONMENT`                 | `development`                                        | Ambiente (`development` libera CORS `*`)                |
| `ALLOWED_ORIGINS`             | `*`                                                   | Origens permitidas no CORS (fora de `development`)      |
| `AWS_ENDPOINT_URL`            | `http://localhost:4566`                              | Endpoint do S3/LocalStack                               |
| `AWS_REGION`                  | `us-east-1`                                          | Região AWS                                              |
| `AWS_ACCESS_KEY_ID`           | `test`                                               | Access key                                              |
| `AWS_SECRET_ACCESS_KEY`       | `test`                                               | Secret key                                              |
| `AWS_S3_FORCE_PATH_STYLE`     | `true`                                               | Usa path-style addressing (necessário no LocalStack)    |
| `S3_UPLOAD_BUCKET`            | `uploads`                                            | Bucket usado para uploads                               |
| `S3_MAX_FILE_SIZE`            | `10485760` (10 MB)                                   | Tamanho máximo de arquivo, em bytes                     |
| `S3_PRESIGNED_URL_EXPIRATION` | `900`                                                 | Expiração da presigned URL, em segundos                 |
| `ALLOWED_FILE_EXTENSIONS`     | `.jpg,.jpeg,.png,.pdf,.txt`                           | Extensões de arquivo permitidas                         |
| `ALLOWED_MIME_TYPES`          | `image/jpeg,image/png,application/pdf,text/plain`     | MIME types permitidos                                   |
| `LOG_LEVEL`                   | `info`                                               | Nível de log (`debug`, `info`, `warn`, `error`)         |
| `LOG_OUTPUT`                  | `logs.json`                                          | Arquivo de saída dos logs (além do `stdout`)            |

---

## 📡 Endpoints da API

### Health

| Método | Rota            | Descrição                       |
|--------|-----------------|----------------------------------|
| `GET`  | `/health-check` | Verifica se a API está no ar     |
| `GET`  | `/health/s3`    | Verifica a conectividade com o S3|

```bash
curl http://localhost:8080/health-check
curl http://localhost:8080/health/s3
```

### Buckets e objetos

| Método | Rota        | Query params                                              | Descrição                  |
|--------|-------------|-------------------------------------------------------------|------------------------------|
| `GET`  | `/buckets`  | —                                                             | Lista os buckets disponíveis |
| `GET`  | `/objects`  | `bucket`, `prefix`, `max_keys`, `continuation_token`         | Lista objetos de um bucket   |

```bash
curl http://localhost:8080/buckets

curl "http://localhost:8080/objects?bucket=uploads&prefix=&max_keys=50"
```

### Upload

| Método | Rota                 | Body                                    | Descrição                            |
|--------|----------------------|-------------------------------------------|----------------------------------------|
| `GET`  | `/upload/config`     | —                                          | Retorna limites/config de upload       |
| `POST` | `/upload`            | `multipart/form-data`, campo `file`       | Upload de um único arquivo             |
| `POST` | `/upload/multiple`   | `multipart/form-data`, campo `files`      | Upload de múltiplos arquivos (paralelo)|
| `POST` | `/upload/presigned`  | `application/json` — `{"filename": "..."}`| Gera presigned URL (`PUT`) para upload direto |

```bash
# Upload de um arquivo
curl -X POST http://localhost:8080/upload \
  -F "file=@/caminho/para/arquivo.pdf"

# Upload de múltiplos arquivos
curl -X POST http://localhost:8080/upload/multiple \
  -F "files=@/caminho/arquivo1.jpg" \
  -F "files=@/caminho/arquivo2.png"

# Gerar presigned URL
curl -X POST http://localhost:8080/upload/presigned \
  -H "Content-Type: application/json" \
  -d '{"filename": "documento.pdf"}'

# Consultar configuração de upload
curl http://localhost:8080/upload/config
```

---

## 🧪 Testes

```bash
make test        # com coverage (gera coverage.html)
make test-unit    # apenas testes unitários
```

---

## 📝 Histórico de melhorias

O projeto passou por uma revisão de código documentada em [`refactor.md`](./refactor.md), cobrindo pontos críticos (graceful shutdown, validação de bucket, correção de responsabilidades entre serviços), importantes (CORS por ambiente, logging estruturado) e melhorias (uso de constantes, upload paralelo, `Content-Type` real). Boa parte dos itens já foi implementada — consulte o arquivo para o checklist completo.

---
