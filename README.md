# tallo-planning-api

Backend do **Tallo Planning** — board de alocação semanal de atividades por pessoa (raias Seg–Sex), com projetos, squads, revisão da semana e reordenação de cards. Escrito em Go, arquitetura hexagonal, PostgreSQL.

## Arquitetura e dependência do nayz-auth

Este serviço **não gerencia usuários, pessoas nem credenciais**. Toda a identidade vem do **nayz-auth** (Identity Provider próprio), que é dependência técnica obrigatória em runtime:

```
┌─────────────────────┐        REST/JSON         ┌──────────────────────┐
│  tallo-planning-fe  │ ───────────────────────► │  tallo-planning-api  │
└─────────┬───────────┘                          └──────────┬───────────┘
          │ REST (login/refresh)                            │ gRPC (pessoas em lote)
          ▼                                                 ▼
┌─────────────────────────────────────────────────────────────────────┐
│  nayz-auth — users, persons, roles por aplicação, emissão de JWT    │
└─────────────────────────────────────────────────────────────────────┘
```

Como a integração funciona:

1. **Autenticação (JWT compartilhado)** — o login acontece no nayz-auth (app `TALLO-PLANNING`), que emite um JWT HS256 com claims `sub`, `app_id`, `roles[]`, `person_id` e `name`. Este serviço **valida o mesmo token** — por isso `JWT_SECRET` deve ser **idêntico** nos dois serviços. Não há chamada ao nayz-auth para validar requisições.
2. **Pessoas via gRPC** — atividades e squads guardam apenas `person_id` (UUID, sem FK). Nome e dados da pessoa são resolvidos no nayz-auth pelo RPC `PersonService.GetPersonsByIds` (batch, uma chamada por board) em `NAYZ_AUTH_GRPC_URL`. Contrato em `pkg/grpc/proto/person.proto` (deve ser mantido idêntico ao do nayz-auth).
3. **Pré-requisitos no nayz-auth** — aplicação `TALLO-PLANNING` com `require_person = true` (login exige pessoa vinculada ao usuário) e roles `ADMIN`, `USER` e `USER-FULL` (seeds já inclusos nas migrations do nayz-auth). Usuários recebem role via rotas admin do nayz-auth.

### Modelo de permissões

A autorização é **decidida neste backend** (o frontend apenas esconde botões):

| Capacidade | ADMIN | USER-FULL | USER |
|---|---|---|---|
| Ver o board | todas as raias, com filtros | só a própria raia | só a própria raia |
| Criar atividade | para qualquer pessoa, com colaboradores | só para si | só para si |
| Editar título/tempos/status/descrição | ✔ | ✔ (próprias) | ✔ (próprias) |
| Editar tipo/projeto | ✔ | ✔ (próprias) | ✖ (read-only) |
| Mover entre dias | qualquer semana | qualquer semana (próprias) | **só dentro da própria semana** |
| Clonar / excluir | ✔ | ✔ (próprias) | ✖ |
| Revisão da semana | qualquer pessoa | a própria | ✖ |
| Squads / criar projetos | ✔ | ✖ | ✖ |

Regras de negócio relevantes: `week` é sempre derivada da `date` no servidor (semana ISO, ex.: `2026-W29`); mudar a data reposiciona o card no fim do dia de destino; concluir uma atividade exige tempo executado > 0 (informado no próprio PATCH de status ou já registrado); atividade com desvio (`is_deviation`) tem o tempo planejado zerado; criação com colaboradores replica em transação única.

## Stack

- Go 1.26, `net/http` (roteamento nativo 1.22+), arquitetura hexagonal (`internal/core` sem dependência de adapters)
- PostgreSQL via `pgx/v5` + `sqlx`; migrations com `golang-migrate` (rodam automaticamente no start, source `file://db/migrations`)
- JWT `golang-jwt/v5` (HS256, algoritmo validado); gRPC + protobuf para o cliente de pessoas
- Logs estruturados com `log/slog` (JSON)

## Estrutura

```
cmd/tallo-planning-api/   entrypoint, DI manual, migrations
internal/
  core/domain/            entidades, regras puras (Actor, semana ISO) e Ports (interfaces)
  core/services/          casos de uso (activities, board, squads, weekly summary)
  adapters/handlers/      HTTP (controllers) + rotas
  adapters/repositories/  Postgres
  adapters/middlewares/   auth (JWT), CORS, logger
  adapters/grpcclient/    cliente gRPC do nayz-auth (+ adapter da Port PersonProvider)
db/migrations/            schema SQL versionado
pkg/grpc/                 person.proto + código gerado
```

## Endpoints principais

Todas as rotas `/api/v1/*` exigem `Authorization: Bearer <JWT do nayz-auth>`.

| Método | Rota | Descrição |
|---|---|---|
| GET | `/health` | healthcheck (público) |
| GET | `/api/v1/board?week=2026-W29&squad_ids=&person_ids=&project_ids=` | carga agregada da semana: raias (pessoa via gRPC) + atividades + resumos + totais |
| POST | `/api/v1/activities` | cria (aceita `collaborator_ids` para réplicas — ADMIN) |
| PUT | `/api/v1/activities/{id}` | edição completa |
| PATCH | `/api/v1/activities/{id}/title` | edição rápida de título |
| PATCH | `/api/v1/activities/{id}/status` | status; ao concluir aceita/exige `time_executed` |
| DELETE | `/api/v1/activities/{id}` | exclusão |
| POST | `/api/v1/activities/{id}/clone` | clona (sufixo "(Cópia)", status planejada) |
| POST | `/api/v1/activities/reorder` | reordena um dia da raia (transacional) |
| POST | `/api/v1/activities/move-and-reorder` | move para outro dia + reordena o destino (transacional) |
| PUT | `/api/v1/weekly-summaries` | upsert da revisão da semana |
| GET/POST/PUT/DELETE | `/api/v1/squads[...]` | CRUD de squads e membros (ADMIN) |
| GET/POST | `/api/v1/projects` | lista / cria projetos |

## Configuração (variáveis de ambiente)

| Variável | Obrigatória | Default | Descrição |
|---|---|---|---|
| `DATABASE_URL` | ✔ | — | Postgres, ex.: `postgres://user:pass@host:5432/tallo_planning?sslmode=disable` |
| `JWT_SECRET` | ✔ | — | **idêntico ao do nayz-auth** (o serviço não sobe sem ela) |
| `NAYZ_AUTH_GRPC_URL` | | `localhost:50051` | endereço do gRPC do nayz-auth |
| `PORT` | | `8081` | porta HTTP |

O banco deve existir previamente (ex.: `CREATE DATABASE tallo_planning;`); o schema é criado/atualizado pelas migrations no start.

## Desenvolvimento local

```bash
# pré-requisitos: Go 1.26+, Postgres acessível, nayz-auth rodando (HTTP 8080 / gRPC 50051)
cp .env.exemple .env   # ajuste DATABASE_URL e JWT_SECRET
go run ./cmd/tallo-planning-api

# testes (regras de autorização e negócio dos services)
go test ./...
```

Para obter um token de teste: registre/logue no nayz-auth com o `app_id` da aplicação `TALLO-PLANNING` — o usuário precisa de pessoa vinculada e role atribuída.

## Docker (produção / VPS)

O banco **não** sobe com o container — usa-se a instância existente da VPS via `DATABASE_URL`.

Padrão adotado: **docker compose + `env_file` com `chmod 600`, fora do git** — as credenciais não entram na imagem, no repositório nem no histórico do shell. Há um compose de referência com a stack completa (nayz-auth + redis + api + fe) no workspace de deploy (`deploy/docker-compose.yml`), que espera os repositórios clonados como irmãos e os segredos em `env/*.env`:

```bash
# na VPS, ao lado do docker-compose.yml
cp env/tallo-api.env.exemple env/tallo-api.env
vim env/tallo-api.env            # DATABASE_URL (sslmode=require), JWT_SECRET, NAYZ_AUTH_GRPC_URL
chmod 600 env/*.env

docker compose up -d --build tallo-api
```

Build avulso da imagem (sem compose): `docker build -t tallo-planning-api .` e rode com `docker run --env-file ...` (evite `-e` com segredo na linha de comando — vaza no histórico do shell).

Notas de deploy: o container roda como usuário não-root; as migrations aplicam no start (idempotentes); o gRPC do nayz-auth fica apenas na network interna do compose (`NAYZ_AUTH_GRPC_URL=nayz-auth:50051`); exponha a porta HTTP apenas em `127.0.0.1` e publique via reverse proxy com TLS; o Postgres da VPS deve escutar somente na rede privada/localhost, com `sslmode=require` na conexão. Lembre que qualquer env var é visível via `docker inspect` para quem tem acesso ao Docker — restrinja o grupo `docker` a quem pode ser root. Em produção, restrinja o CORS (`internal/adapters/middlewares/cors_middleware.go`) ao domínio do frontend.
