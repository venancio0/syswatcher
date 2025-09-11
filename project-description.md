# 🌐 SaaS Monitor de Uptime (Go)

## 📌 Objetivo
Construir um **SaaS em Go** para monitoramento de disponibilidade de websites e APIs.  
Usuários poderão:
- Cadastrar URLs para monitoramento.
- Receber alertas (email/Slack/Telegram) quando o serviço estiver fora do ar.
- Consultar relatórios de uptime e métricas de resposta.
- Usar planos gratuitos/pagos (limite de URLs e frequência de checagem).

## 🎯 Funcionalidades

### MVP (Versão 1)
- [ ] Cadastro / login de usuários.
- [ ] CRUD de URLs monitoradas.
- [ ] Worker para checagens periódicas (goroutines + cron).
- [ ] Armazenamento do histórico de status (HTTP code, tempo de resposta).
- [ ] API REST para consultar status atual e histórico.
- [ ] Dashboard simples com métricas básicas.

### Futuro (Versões 2+)
- [ ] Alertas por email / Slack / Telegram / WhatsApp.
- [ ] Frequência de checagem configurável por URL.
- [ ] Relatórios mensais (uptime %).
- [ ] Billing / assinaturas (Stripe / MercadoPago).
- [ ] Escala: filas (RabbitMQ/Kafka), workers distribuídos.

## 🛠️ Arquitetura (visão geral)
```

Cliente (Web/Mobile)
│
▼
API Gateway / Reverse Proxy (NGINX)
│
▼
Backend Go (REST) ──► PostgreSQL
│                   ▲
│                   │
├─ Redis (cache)    │
│                   │
└─ Worker(s) ──► Mensageria (opcional: RabbitMQ/Kafka/SQS)
└─ checagens HTTP → grava em "checks" → atualiza Redis

````

**Componentes principais**
- API REST (Go — Gin / Echo / Fiber)
- Worker(s) em Go (goroutines + scheduler/cron)
- Banco relacional (PostgreSQL)
- Cache (Redis) para último status
- Mensageria (opcional para escala)
- Infra: Docker / Docker Compose → Kubernetes / ECS (produção)

## 🗂️ Modelagem de Dados (exemplo)

### `users`
```sql
CREATE TABLE users (
  id SERIAL PRIMARY KEY,
  email VARCHAR(255) UNIQUE NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  plan VARCHAR(20) NOT NULL DEFAULT 'FREE',
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);
````

### `urls`

```sql
CREATE TABLE urls (
  id SERIAL PRIMARY KEY,
  user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  url TEXT NOT NULL,
  name VARCHAR(255),
  check_interval INT NOT NULL DEFAULT 5, -- minutos
  enabled BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);
```

### `checks`

```sql
CREATE TABLE checks (
  id BIGSERIAL PRIMARY KEY,
  url_id INT NOT NULL REFERENCES urls(id) ON DELETE CASCADE,
  status_code INT,
  response_time_ms INT,
  success BOOLEAN,
  checked_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);
CREATE INDEX idx_checks_url_checked_at ON checks(url_id, checked_at DESC);
```

## 🔑 Autenticação & Segurança

* JWT (access token curto + refresh token).
* Rotas protegidas por middleware que valida token.
* Hash de senha (bcrypt / argon2).
* Rate limiting nas APIs (por IP e por usuário).
* TLS obrigatório em produção.
* Validação e sanitização das URLs submetidas.

## 📡 Rotas da API (resumo)

### Autenticação

| Método | Endpoint         | Descrição                             |
| ------ | ---------------- | ------------------------------------- |
| POST   | `/auth/register` | Registrar usuário                     |
| POST   | `/auth/login`    | Login — retorna access/refresh tokens |
| POST   | `/auth/refresh`  | Renovar access token                  |

### URLs monitoradas

| Método | Endpoint    | Descrição                                   |
| ------ | ----------- | ------------------------------------------- |
| GET    | `/urls`     | Listar URLs do usuário                      |
| POST   | `/urls`     | Criar nova URL para monitorar               |
| GET    | `/urls/:id` | Detalhes de uma URL                         |
| PUT    | `/urls/:id` | Atualizar (ex: intervalo de checagem, nome) |
| DELETE | `/urls/:id` | Remover URL                                 |

### Status / Histórico

| Método | Endpoint                             | Descrição                         |
| ------ | ------------------------------------ | --------------------------------- |
| GET    | `/urls/:id/status`                   | Último status (cacheado em Redis) |
| GET    | `/urls/:id/history?days=7`           | Histórico dos últimos X dias      |
| GET    | `/metrics/uptime?url_id=...&days=30` | Uptime % no período               |

## ⚙️ Fluxo de Monitoramento (detalhado)

1. Worker agendado (ex.: dispara a cada minuto) consulta URLs habilitadas.
2. Para cada URL, calcula se é hora de checar (baseado em `check_interval`).
3. Faz requisição HTTP (GET, com timeout e follow redirects conforme config).
4. Mede tempo de resposta (ms) e captura `status_code`.
5. Determina `success` (ex.: status\_code entre 200-299).
6. Persiste linha em `checks`.
7. Atualiza Redis com último status e timestamp.
8. Se mudança de estado (OK → NOK) ou N falhas consecutivas, enfileira/aciona alerta.

## 📦 Stack sugerida

* Linguagem: Go
* HTTP framework: Gin / Echo / Fiber (opcional; net/http puro também ok)
* DB: PostgreSQL
* Cache: Redis
* Mensageria: RabbitMQ / Kafka (quando escalar)
* Auth: JWT + refresh tokens
* Worker scheduling: robfig/cron ou um loop com timers + goroutines
* Infra: Docker, Docker Compose; produção: Kubernetes / AWS ECS

## 🚀 Roadmap de Implementação (passos práticos)

1. Inicializar repositório Go (`go mod init`), estrutura de pastas.
2. Implementar API mínima: health-check e rotas de auth (register/login).
3. CRUD de URLs (endpoints + persistência).
4. Worker local: cron simples que grava `checks`.
5. Endpoint de histórico e `status` (integração com Redis).
6. Dashboard mínimo (página estática ou simples SPA).
7. Melhorias: alertas, retries, backoff, circuit breaker para hosts com rate-limit.
8. Integração de billing e planos.
9. Deploy em cloud + monitoramento do próprio serviço.

## 🧭 Estrutura sugerida de pastas

```
/cmd/uptime-monitor/main.go
/internal/
  /api/           # handlers, middlewares
  /service/       # lógica de negócio
  /worker/        # scheduler e workers
  /store/         # repositórios (Postgres, Redis)
  /auth/          # JWT, hashing
/pkg/             # utilitários reusáveis
/config/          # configs e env
/docker/          # docker compose, dockerfiles
```

## 📊 Métricas & Exemplo de cálculo

* Uptime (%) = (checks\_sucesso / total\_checks) \* 100
  Exemplo SQL (por URL, último N dias):

```sql
SELECT
  url_id,
  100.0 * SUM(CASE WHEN success THEN 1 ELSE 0 END) / COUNT(*) AS uptime_percent
FROM checks
WHERE url_id = $1
  AND checked_at >= now() - interval '30 days'
GROUP BY url_id;
```

## Observações finais

* Comece simples: worker local + Postgres + Redis. Depois extraia para serviços separados e adicione mensageria para escala.
* Foque em testes: unitários (handler/service) e alguns testes de integração (DB + worker).
* Segurança e observability (logs estruturados, métricas Prometheus) fazem grande diferença em SaaS.