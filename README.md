# 🚀 Go S3 Uploader

Aplicação em **Go (Golang)** para upload de arquivos em um bucket **S3** com suporte a **presigned URLs**, **upload múltiplo**, e **integração com AWS SDK v2**.  
Ideal para servir como **API backend de upload de arquivos** em sistemas web.

---

## 🧩 Funcionalidades

- ✅ Upload direto de arquivos para o S3
- ✅ Upload múltiplo (`multipart/form-data`)
- ✅ Geração de URLs **presigned** (upload direto do cliente)
- ✅ Listagem de buckets e objetos
- ✅ Health check de serviço e do S3
- ✅ CORS e logging configurados via middleware

---

## ⚙️ Pré-requisitos

Antes de rodar a aplicação, instale:

- [Go 1.22+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/)
- [AWS CLI](https://aws.amazon.com/cli/)
- [LocalStack](https://docs.localstack.cloud/getting-started/)

---

## 🚀 Quick Start com Makefile

Este projeto inclui um **Makefile** que automatiza o setup e desenvolvimento. Para um start rápido:

```bash
# 1️⃣ Setup completo (Docker + Bucket + Dependencies)
make setup

# 2️⃣ Inicia o servidor em desenvolvimento
make dev

# Em outro terminal, teste a API:
curl -X POST http://localhost:8080/api/health
```

**Para mais comandos disponíveis:**
```bash
make help
```

Veja [MAKEFILE.md](./MAKEFILE.md) para documentação completa.

---

## 🧰 Configuração Manual do Ambiente

Se preferir não usar o Makefile:

### 1️⃣ Crie um arquivo `.env`

Copie do template:
```bash
cp .env.example .env
```

Ou configure manualmente:
```bash
AWS_ACCESS_KEY_ID=test
AWS_SECRET_ACCESS_KEY=test
AWS_REGION=us-east-1
AWS_ENDPOINT_URL=http://localhost:4566

S3_UPLOAD_BUCKET=uploads

SERVER_HOST=0.0.0.0
SERVER_PORT=8080
```

### 2️⃣ Suba o LocalStack

Opção A - Com Docker Compose:
```bash
docker-compose up -d
```

Opção B - Com Docker direto:
```bash
docker run --rm -it -p 4566:4566 -p 4571:4571 localstack/localstack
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

## 🧑‍💻 Autor

Victor Hugo Claudio Gomes
📦 GitHub: @vhgomes

💬 Projeto desenvolvido com Go + Gin + AWS SDK v2