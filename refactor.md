# Code Review — go-s3-uploader

## ⚠️ Problemas Encontrados

### [CRÍTICO] — Contexto não utilizado no SetupRouter e goroutine leak potencial

**Localização:** `cmd/main.go:43` e `server/router.go:10`

**Problema:**
O `ctx` recebido do `main()` não é propagado para handlers que fazem operações I/O. O `SetupRouter` aceita `ctx` como parâmetro mas nunca o utiliza. Além disso, o gin `router.Run()` bloqueia sem graceful shutdown.

**Impacto:**
Em produção, ao receber SIGTERM (deploy, scale down), o processo mata abruptamente:
- Uploads em andamento são interrompidos
- Conexões HTTP não finalizam corretamente
- Clientes recebem conexão reset
- Em Kubernetes, força kill após 30s causa uploads corrompidos

**Correção:**
1. Remova `ctx` do `SetupRouter` se não for usado
2. Implemente graceful shutdown com `http.Server` e `ListenAndServe`:
   - Crie `http.Server` com `Addr` e `Handler`
   - Execute `ListenAndServe` em goroutine separada
   - Aguarde `ctx.Done()` para receber sinal de shutdown
   - Use `srv.Shutdown` com timeout de 5 segundos

[x]

---

### [CRÍTICO] — Falta de validação de bucket existente antes de upload

**Localização:** `internal/services/upload_services.go:38-55`

**Problema:**
O código tenta fazer `PutObject` sem verificar se o bucket existe. O erro retornado pelo S3 (404 NoSuchBucket) é tratado como erro genérico de upload.

**Impacto:**
- Mensagens de erro confusas para clientes
- Se o bucket não foi criado, usuário vê "upload failed" sem saber a causa
- Em ambiente real com múltiplos buckets por ambiente, erro difícil de debugar

**Correção:**
1. Antes do upload, faça `HeadBucket` para verificar existência
2. Se retornar `NotFound`, retorne erro específico com status apropriado
3. Opcional: criar bucket automaticamente no startup para ambiente dev

[x]

---

### [CRÍTICO] — PresignedService com método errado no receiver

**Localização:** `internal/services/presigned_services.go:31`

**Problema:**
O método `GeneratePresignedURL` está definido com receiver `(s *UploadService)`, mas pertence conceitualmente a `PresignedService`. Isso viola coesão e single responsibility.

**Impacto:**
- `UploadService` assume responsabilidade de presigned URLs
- `PresignedService` fica inutilizado
- Acoplamento desnecessário entre serviços
- O handler não usa o `PresignedService` que recebe via injeção

**Correção:**
1. Mova o método `GeneratePresignedURL` para `PresignedService`
2. No `upload_handler.go`, armazene `presignedService` no struct
3. No método `GeneratePresignedURL` do handler, use `h.presignedService`

[x]
---

### [IMPORTANTE] — Middleware CORS com `*` em produção

**Localização:** `internal/middlewares/cors_middleware.go:10`

**Problema:**
CORS com `Access-Control-Allow-Origin: *` é aceitável para desenvolvimento, mas em produção expõe a API para qualquer domínio.

**Impacto:**
- Vulnerabilidade de CSRF em alguns cenários
- Política de segurança corporativa rejeitaria
- Blocker em security review de empresas tier-1

**Correção:**
1. Crie middleware CORS que aceita lista de origens permitidas
2. Use configuração por ambiente (dev = `*`, prod = origens específicas)
3. Valide `Origin` header antes de retornar `Access-Control-Allow-Origin`

---

### [IMPORTANTE] — Logger usando `fmt.Printf` sem estruturação

**Localização:** `internal/middlewares/log_middleware.go:16-21`

**Problema:**
O logger customizado usa `fmt.Printf` em vez de structured logging. O projeto já tem experiência com Zap no FlowMetrics.

**Impacto:**
- Logs não são parseáveis por ferramentas (ELK, Datadog, Loki)
- Falta campos estruturados (trace_id, user_id, error)
- Debugging em produção é muito mais difícil
- Métricas de latência por endpoint não podem ser extraídas facilmente

**Correção:**
1. Substitua `fmt.Printf` por `slog` (stdlib Go 1.21+) ou `zap`
2. Inclua campos estruturados: method, path, client_ip, duration, status
3. Configure nível de log por ambiente (debug em dev, info em prod)

[x]

---

### [IMPORTANTE] — Configuração de CORS e Logger sem condição de ambiente

**Localização:** `internal/server/router.go:14-15`

**Problema:**
O router aplica `CorsDevMiddleware()` e `Logger()` para todas as rotas sem exceção.

**Correção:**
1. Receba `cfg` no `SetupRouter`
2. Use `if cfg.Server.Env == "development"` para CORS dev, senão use CORS com origens restritas
3. Use logger estruturado para todos os ambientes (não `fmt.Printf`)

---

### [IMPORTANTE] — PresignedService.isAllowedFileType sem uso e duplicado

**Localização:** `internal/services/presigned_services.go:60-68`

**Problema:**
O método `isAllowedFileType` é definido mas nunca usado. A validação de extensão está sendo feita no `upload_handler.go` usando `utils.IsAllowedExtension`.

**Impacto:**
- Código morto (dead code)
- Duplicação de lógica de validação
- Manutenção difícil — mudar regras exige alterar dois lugares

**Correção:**
Remova o método `isAllowedFileType` do `PresignedService`.

[x]

---

### [IMPORTANTE] — S3Service lista objetos sem verificar bucket

**Localização:** `internal/services/s3_services.go:73-86`

**Problema:**
`ListObjects` assume que o bucket existe. Se não existir, retorna erro 500 genérico.

**Correção:**
1. Valide se `bucket` não está vazio
2. Faça `HeadBucket` antes de listar
3. Se bucket não existir, retorne erro específico com status 404

[x]

---

### [IMPORTANTE] — UploadHandler com presignedService não utilizado no construtor

**Localização:** `internal/handlers/upload_handler.go:16`

**Problema:**
O construtor recebe `service *services.PresignedService` mas não o armazena. O método `GeneratePresignedURL` usa `h.uploadService`, ignorando completamente o `PresignedService`.

**Correção:**
1. Adicione campo `presignedService` no `UploadHandler`
2. Armazene o serviço no construtor
3. No método `GeneratePresignedURL`, use `h.presignedService` em vez de `h.uploadService`

---

### [IMPORTANTE] — Falta timeout no contexto das operações S3

**Localização:** `internal/services/upload_services.go:27`, `s3_services.go:57`

**Problema:**
O `ctx` propagado é o da request HTTP. Correto. Mas:
- O timeout de 10s no `main()` é apenas para startup
- Operações S3 podem levar muito tempo para uploads grandes
- Cliente pode ficar esperando indefinidamente se S3 estiver lento

**Correção:**
1. Use `context.WithTimeout` para operações S3
2. Defina timeout configurável via `.env` (ex: `S3_OPERATION_TIMEOUT=30s`)
3. Passe o novo contexto com timeout para as operações S3

---

### [MELHORIA] — Logging em S3Service com erro genérico

**Localização:** `internal/services/s3_services.go:118-120`

**Problema:**
`HealthCheck` retorna erro sem contexto adicional. Se falhar, o handler retorna erro genérico "unhealthy".

**Correção:**
Estruture os erros para incluir contexto:
- "invalid credentials" se for erro de credencial
- "connection refused" se endpoint não alcançável
- "bucket not found" se não conseguir listar

---

### [MELHORIA] — Magic numbers e strings

**Localização:** 
- `cmd/main.go:46` — `":8080"` hardcoded
- `internal/server/router.go:19` — `200` hardcoded
- `internal/handlers/bucket_handler.go:62` — `int32(100)` hardcoded

**Correção:**
1. Use `cfg.Server.Port` em vez de `":8080"`
2. Extraia `200` para constante `http.StatusOK`
3. Coloque `100` em constante ou config (ex: `cfg.S3.DefaultMaxKeys`)

---

### [MELHORIA] — Content-Type detection por extensão não é confiável

**Localização:** `internal/utils/files.go:22-48`

**Problema:**
Content-Type é detectado puramente por extensão. Um arquivo `.jpg` pode ser um PNG renomeado. Arquivos sem extensão recebem `application/octet-stream`.

**Correção:**
1. Use `http.DetectContentType` nos primeiros bytes do arquivo
2. Use extensão apenas como fallback para casos onde a detecção falha
3. Mantenha mapa de extensões para fallback

---

### [MELHORIA] — Upload de múltiplos arquivos sem paralelismo

**Localização:** `internal/handlers/upload_handler.go:59-71`

**Problema:**
Uploads múltiplos são processados sequencialmente. Para 10 arquivos de 10MB, leva até 100MB de processamento serial.

**Correção:**
1. Use worker pool com semáforo para limitar concorrência (5 workers)
2. Processe uploads em paralelo com `sync.WaitGroup`
3. Colete resultados via channel
4. Pattern que você já usou no FlowMetrics

---

### [MELHORIA] — go.mod com Go 1.25.1 (unreleased/RC)

**Localização:** `go.mod:3`

**Problema:**
`go 1.25.1` não é uma versão estável do Go. Isso causa problemas de compatibilidade com CI/CD e Docker images.

**Correção:**
Mude para versão estável atual: `go 1.23.0`

---

### [MELHORIA] — README com instruções incompletas

**Localização:** `README.md:30-51`

**Problema:**
Instruções de configuração incompletas:
- Comando `docker run` não inclui criação do bucket
- Não menciona `.env.example`
- Sem scripts de automação (Makefile)

**Correção:**
1. Adicione `.env.example` versionado
2. Crie `Makefile` com comandos: `make dev`, `make test`, `make build`, `make setup-bucket`
3. Inclua script de bootstrap para criar bucket automaticamente
4. Adicione seção de troubleshooting

---

## ✅ Pontos Positivos

- **Uso de context propagation:** Estrutura preparada para graceful shutdown (apesar do bug)
- **Separação de responsabilidades:** `UploadService`, `S3Service`, `PresignedService` bem separados
- **Injeção de dependência via construtores:** `NewS3Service`, `NewUploadService`, `NewBucketHandler` — padrão correto
- **Type-safe config com env:** Estrutura de `Config` com helpers para cada tipo
- **Metadata em objetos S3:** Inclui upload-time, original-name, file-size — boa prática
- **Server-side encryption:** AES256 ativado — segurança desde o início
- **Presigned URL com expiração configurável:** via variável de ambiente

---

## 📋 Checklist de Melhorias

### 🚨 Crítico
- [ ] Implementar graceful shutdown com `http.Server`
- [ ] Corrigir receiver do `GeneratePresignedURL` para `PresignedService`
- [ ] Adicionar validação de bucket existente (`HeadBucket`) antes de upload

### ⚡ Importante
- [ ] Configurar CORS por ambiente (não permitir `*` em produção)
- [ ] Substituir `fmt.Printf` por structured logging (`slog` ou `zap`)
- [ ] Remover código morto (`isAllowedFileType`)
- [ ] Armazenar `presignedService` no `UploadHandler`
- [ ] Adicionar timeout configurável para operações S3
- [ ] Aplicar middleware de CORS e logger condicional por ambiente
- [ ] Validar bucket em `ListObjects` com `HeadBucket`

### 🔧 Melhoria
- [ ] Extrair valores mágicos para constantes/config
- [ ] Adicionar semáforo para upload paralelo em múltiplos arquivos
- [ ] Usar `http.DetectContentType` para MIME type confiável
- [ ] Atualizar `go.mod` para versão estável
- [ ] Melhorar README com setup completo e Makefile
- [ ] Adicionar testes unitários com `testify`
- [ ] Adicionar integration tests com LocalStack

---

## 📊 Resumo

| Severidade | Quantidade |
|------------|------------|
| CRÍTICO | 3 |
| IMPORTANTE | 7 |
| MELHORIA | 7 |
| **Total** | **17 pontos** |

Os principais gaps são em **observabilidade** e **resiliência** — exatamente o que diferencia um dev pleno de sênior. Corrija os críticos primeiro, depois os importantes, e use as melhorias para elevar a qualidade do projeto.
