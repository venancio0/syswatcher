# 🌐 SaaS Monitor de Uptime (Go)

Um SaaS para monitoramento de disponibilidade de websites e APIs construído em Go seguindo Clean Architecture.

## 🏗️ Arquitetura

Este projeto segue os princípios da Clean Architecture, organizando o código em camadas bem definidas:

```
cmd/uptime-monitor/          # Entry point da aplicação
internal/
├── domain/                  # Camada de domínio (entidades e regras de negócio)
│   ├── entities/           # Entidades do domínio
│   └── usecases/           # Casos de uso (lógica de negócio)
├── infrastructure/         # Camada de infraestrutura
│   ├── config/            # Configurações
│   ├── database/          # Conexão com banco de dados
│   ├── repositories/      # Implementação dos repositórios
│   └── server/            # Servidor HTTP
└── interfaces/            # Camada de interface (handlers, middlewares)
```

## 🚀 Como executar

### Pré-requisitos
- Go 1.21+
- Docker e Docker Compose
- PostgreSQL (se executando localmente)
- Redis (se executando localmente)

### Usando Docker Compose (Recomendado)

1. Clone o repositório
2. Execute os serviços:
```bash
docker-compose up -d
```

3. A aplicação estará disponível em `http://localhost:8080`

### Executando localmente

1. Configure as variáveis de ambiente (copie `env.example` para `.env`)
2. Execute o banco de dados:
```bash
docker-compose up -d postgres redis
```

3. Execute a aplicação:
```bash
go run cmd/uptime-monitor/main.go
```

## 📚 Plano de Aprendizado

### Fase 1: Fundamentos Go
- [ ] Estruturas e interfaces
- [ ] Goroutines e channels
- [ ] Error handling
- [ ] Packages e modules

### Fase 2: Clean Architecture
- [ ] Entidades e repositórios
- [ ] Casos de uso
- [ ] Dependency injection
- [ ] Separação de responsabilidades

### Fase 3: APIs REST
- [ ] Handlers HTTP
- [ ] Middlewares
- [ ] Validação de dados
- [ ] Autenticação JWT

### Fase 4: Concorrência
- [ ] Workers e schedulers
- [ ] Processamento assíncrono
- [ ] Gerenciamento de estado

### Fase 5: Infraestrutura
- [ ] Banco de dados
- [ ] Cache (Redis)
- [ ] Logs e monitoramento
- [ ] Deploy

## 🛠️ Tecnologias

- **Linguagem**: Go 1.21
- **Framework HTTP**: Gin
- **Banco de dados**: PostgreSQL
- **Cache**: Redis
- **Autenticação**: JWT
- **Containerização**: Docker
- **Scheduler**: robfig/cron

## 📝 Próximos passos

1. Implementar handlers HTTP
2. Adicionar middleware de autenticação
3. Implementar workers de monitoramento
4. Adicionar testes unitários
5. Implementar dashboard

## 🤝 Contribuindo

Este é um projeto de aprendizado. Sinta-se à vontade para sugerir melhorias ou fazer perguntas!