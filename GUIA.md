# Guia Técnico: Tallo Planing API

Bem-vindo(a) ao backend do **Tallo Planing**, um microsserviço desenvolvido em **Go** utilizando a abordagem de **Arquitetura Limpa (Clean Architecture)**. Este serviço é o coração do sistema de planejamento e alocação de times, gerenciando Projetos, Épicos, Tarefas e a Matriz de Alocação Semanal.

---

## 1. Visão Geral da Arquitetura

O projeto foi desacoplado do monolito original e agora atua de forma independente. As principais decisões técnicas são:
- **Linguagem:** Go 1.22+
- **Banco de Dados:** PostgreSQL (via `sqlx`). *Nota: Utilizamos a mesma instância de servidor de banco de dados do `nayz-auth`, porém em uma base (schema) separada. Não utilizamos Redis neste projeto.*
- **Autenticação:** As rotas são protegidas por um Middleware JWT que intercepta e valida os tokens emitidos pelo microsserviço de Identidade (`nayz-auth`).
- **Comunicação entre Serviços:** Para não duplicarmos os dados de "Pessoas" e "Usuários", utilizamos **gRPC** para buscar em tempo real e com altíssima performance as informações dos usuários no `nayz-auth`.

---

## 2. Dependências e Integração gRPC

A comunicação com o `nayz-auth` é feita via gRPC. O contrato universal que dita como a comunicação ocorre fica no arquivo: `pkg/grpc/proto/person.proto`.

**Por que usamos gRPC?**
O gRPC cria um canal de rede direto (multiplexado via HTTP/2) que transmite dados em binário (Protobuf), o que é infinitamente mais rápido e leve do que requisições REST com JSON. O `tallo-planning-api` age como **Cliente**, e sempre que precisa do nome de uma pessoa associada a uma atividade, ele dispara uma chamada ultrarrápida para o **Servidor** (`nayz-auth`).

### Gerando os Arquivos de Contrato (Protobuf)
Sempre que o arquivo `.proto` sofrer alguma alteração (ex: adição de novos campos), é obrigatório gerar novamente o código Go que traduz essa planta.

**Pré-requisitos de compilação (Apenas na máquina de desenvolvimento):**
1. Instale o compilador na sua máquina (ex: `brew install protobuf` no Mac).
2. Instale os plugins do Go:
   ```bash
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   export PATH="$PATH:$(go env GOPATH)/bin"
   ```

**Comando de Geração (Rode na raiz do projeto):**
```bash
protoc --go_out=. --go_opt=module=github.com/mbnaysinger/tallo-planning-api --go-grpc_out=. --go-grpc_opt=module=github.com/mbnaysinger/tallo-planning-api pkg/grpc/proto/person.proto
```
*Isto atualizará os arquivos na pasta `pkg/grpc/pb`.*

---

## 3. Configuração do Ambiente Local

Crie um arquivo `.env` na raiz do projeto copiando as variáveis essenciais. Como não utilizamos Docker localmente para o Tallo, basta apontar para o seu banco:

```env
# Porta HTTP que o Tallo Planing irá rodar
PORT=8081

# Conexão com o PostgreSQL local
DATABASE_URL=postgres://postgres:root@localhost:5432/tallo_planing_db?sslmode=disable

# Segredo JWT (Deve ser exatamente o MESMO utilizado no nayz-auth para a validação ocorrer com sucesso)
JWT_SECRET=meu_segredo_super_forte_para_ambiente_local

# URL do Servidor gRPC do Auth
NAYZ_AUTH_GRPC_URL=localhost:50051
```

*Dica:* Crie o banco de dados `tallo_planing_db` no seu PostgreSQL antes de iniciar. As migrations rodarão automaticamente no primeiro *start* do projeto, criando todas as tabelas (Projects, Epics, Tasks, Activities, etc).

---

## 4. Comandos Principais

### Baixar Dependências
Sempre que clonar o projeto ou adicionar novos pacotes, rode:
```bash
go mod tidy
```

### Rodar o Projeto (Desenvolvimento)
Este comando levanta o servidor HTTP na porta especificada no `.env` (padrão 8081) e executa as migrações do banco de dados automaticamente.
```bash
go run cmd/tallo-planning-api/main.go
```

### Compilar para Produção
Gera o binário executável final, que é autossuficiente (não depende da pasta de código fonte e nem de compiladores como o `protoc`).
```bash
go build -o bin/api cmd/tallo-planning-api/main.go
```

---

## 5. Estrutura de Pastas (Clean Architecture)

- **`cmd/tallo-planning-api/main.go`**: O ponto de entrada. Aqui as variáveis sobem, conexões de banco se abrem e as dependências são injetadas (Injeção de Dependência Manual).
- **`internal/core/domain`**: Entidades puras e Interfaces dos Repositórios. Aqui nada depende do mundo exterior (nem BD, nem HTTP).
- **`internal/core/services`**: A inteligência do negócio (Validações, regras de clonagem, orquestração).
- **`internal/adapters/repositories`**: Comunicação suja com o mundo exterior. É onde as SQL Queries do Postgres residem.
- **`internal/adapters/handlers`**: Nossos Controllers HTTP. Recebem requisições web, limpam o JSON, disparam o Serviço e devolvem o status code adequado.
- **`internal/adapters/grpcclient`**: O cliente configurado que conecta-se com o `nayz-auth` via rede.
