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

## 🧰 Configuração do Ambiente

### 1️⃣ Crie um arquivo `.env`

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
```
docker run --rm -it -p 4566:4566 -p 4571:4571 localstack/localstack

aws --endpoint-url=http://localhost:4566 s3 mb s3://uploads

aws --endpoint-url=http://localhost:4566 s3 ls
```

---

## 🧑‍💻 Autor

Victor Hugo Claudio Gomes
📦 GitHub: @vhgomes

💬 Projeto desenvolvido com Go + Gin + AWS SDK v2