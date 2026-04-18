# Sandbox Go - Plataforma de Execução de Código Segura

Esta plataforma permite a execução de código arbitrário (Go, Python, JavaScript) em ambientes isolados utilizando Docker.

## Arquitetura

O sistema é composto por:
- **API Gateway**: Recebe as solicitações de execução e retorna os resultados.
- **Job Queue (Redis)**: Gerencia a fila de tarefas de forma assíncrona.
- **Worker**: Processa os jobs da fila utilizando o Docker Executor.
- **Docker Executor**: Gerencia a criação, execução e limpeza de containers sandbox com limites rigorosos de recursos (CPU, Memória, PIDs) e sem acesso à rede.
- **PostgreSQL**: Armazena o estado e os resultados de cada job.

## Requisitos

- Go 1.26+
- Docker & Docker Compose

## Instalação e Execução

### 1. Subir a Infraestrutura (Postgres & Redis)

```bash
docker-compose up -d
```

### 2. Buildar as Imagens Sandbox

Este passo é necessário para que o Worker encontre as imagens configuradas:

```bash
./build_sandboxes.sh
```

### 3. Rodar o Worker

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/sandbox?sslmode=disable"
export REDIS_URL="localhost:6379"
go run cmd/worker/main.go
```

### 4. Rodar a API

Em outro terminal:

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/sandbox?sslmode=disable"
export REDIS_URL="localhost:6379"
go run cmd/api/main.go
```

## Exemplos de Uso

### Executar Python

```bash
curl -X POST http://localhost:8080/execute \
-H "Content-Type: application/json" \
-d '{
  "language": "python",
  "code": "print('\''hello from python'\'')"
}'
```

Resposta: `{"job_id": "UUID"}`

### Consultar Resultado

```bash
curl http://localhost:8080/result/{job_id}
```

## Monitoramento e Logs

O sistema utiliza logs estruturados (JSON) via Uber Zap.

## Segurança

- **Limites de Recurso**: 128MB RAM, 0.5 CPU, 20 processos (PIDs).
- **Isolamento de Rede**: `NetworkMode: none`.
- **Filesystem**: `ReadonlyRootfs: true`.
- **Privilégios**: Execução como usuário não-root (`1000:1000`) e `CapDrop: ALL`.
- **Timeout**: Timeout padrão de 10s para execuções.
- **I/O Throttling**: `BlkioWeight: 100` para evitar saturação de disco do host.

## Produção: Endurecimento com gVisor

Para isolamento de nível de kernel (altamente recomendado em produção), você pode utilizar o **gVisor** (`runsc`).

1. **Instale o gVisor**: Siga o [guia oficial de instalação](https://gvisor.dev/docs/user_guide/install/).
2. **Configure o Docker**: Adicione o runtime no seu `/etc/docker/daemon.json`:
   ```json
   {
     "runtimes": {
       "runsc": {
         "path": "/usr/local/bin/runsc"
       }
     }
   }
   ```
3. **Reinicie o Docker**: `sudo systemctl restart docker`.
4. **Habilite no Sandbox**: Configure a variável de ambiente `DOCKER_RUNTIME=runsc` ao iniciar o Worker.
