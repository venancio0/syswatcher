# 📮 Postman Collection - Uptime Monitor API

Esta pasta contém a collection do Postman para testar a API do SaaS Monitor de Uptime.

## 📁 Arquivos

- `Uptime-Monitor-API.postman_collection.json` - Collection principal com todos os endpoints
- `Uptime-Monitor-Environment.postman_environment.json` - Environment com variáveis
- `README.md` - Este arquivo com instruções

## 🚀 Como usar

### 1. Importar no Postman

1. Abra o Postman
2. Clique em "Import"
3. Selecione os arquivos:
   - `Uptime-Monitor-API.postman_collection.json`
   - `Uptime-Monitor-Environment.postman_environment.json`

### 2. Configurar Environment

1. Selecione o environment "Uptime Monitor Environment"
2. Verifique se a `base_url` está correta: `http://localhost:8080`

### 3. Fluxo de Teste Recomendado

#### **Passo 1: Health Check**
- Execute `GET /health` para verificar se a API está funcionando

#### **Passo 2: Autenticação**
- Execute `POST /auth/register` para criar um usuário
- Execute `POST /auth/login` para fazer login
- **Importante:** Copie o `access_token` retornado para a variável `access_token`

#### **Passo 3: Gerenciar URLs**
- Execute `POST /urls` para criar uma URL para monitoramento
- Execute `GET /urls` para listar suas URLs
- **Importante:** Copie o `id` de uma URL para a variável `url_id`

#### **Passo 4: Consultar Status**
- Execute `GET /urls/{id}/status` para ver o último status
- Execute `GET /urls/{id}/history` para ver o histórico
- Execute `GET /metrics/uptime` para ver a porcentagem de uptime

## 🔧 Variáveis do Environment

| Variável | Descrição | Exemplo |
|----------|-----------|---------|
| `base_url` | URL base da API | `http://localhost:8080` |
| `access_token` | Token de acesso JWT | `eyJhbGciOiJIUzI1NiIs...` |
| `refresh_token` | Token de refresh JWT | `eyJhbGciOiJIUzI1NiIs...` |
| `url_id` | ID de uma URL para testes | `1` |
| `user_id` | ID do usuário logado | `1` |

## 📋 Endpoints Disponíveis

### 🔐 Autenticação
- `POST /auth/register` - Registrar usuário
- `POST /auth/login` - Fazer login
- `POST /auth/refresh` - Renovar token

### 🌐 URLs
- `GET /urls` - Listar URLs do usuário
- `POST /urls` - Criar nova URL
- `GET /urls/{id}` - Detalhes de uma URL
- `PUT /urls/{id}` - Atualizar URL
- `DELETE /urls/{id}` - Remover URL

### 📊 Status & Métricas
- `GET /urls/{id}/status` - Último status (Redis)
- `GET /urls/{id}/history` - Histórico de checks
- `GET /metrics/uptime` - Porcentagem de uptime

### 🏥 Health
- `GET /health` - Status da API

## 🧪 Scripts de Teste

### Auto-preenchimento de tokens
Adicione este script no **Test** do endpoint de login:

```javascript
if (pm.response.code === 200) {
    const response = pm.response.json();
    pm.environment.set("access_token", response.access_token);
    pm.environment.set("refresh_token", response.refresh_token);
    pm.environment.set("user_id", response.user.id);
}
```

### Auto-preenchimento de URL ID
Adicione este script no **Test** do endpoint de criação de URL:

```javascript
if (pm.response.code === 201) {
    const response = pm.response.json();
    pm.environment.set("url_id", response.id);
}
```

## 🚨 Status Codes Esperados

| Código | Descrição |
|--------|-----------|
| 200 | Sucesso |
| 201 | Criado com sucesso |
| 400 | Dados inválidos |
| 401 | Não autorizado |
| 404 | Não encontrado |
| 500 | Erro interno |

## 🔍 Troubleshooting

### API não responde
1. Verifique se o Docker Compose está rodando: `docker-compose ps`
2. Verifique se a porta 8080 está livre
3. Teste o health check primeiro

### Erro 401 (Não autorizado)
1. Verifique se fez login e copiou o `access_token`
2. Verifique se o token não expirou
3. Faça login novamente se necessário

### Erro 404 (Não encontrado)
1. Verifique se a URL existe
2. Verifique se o `url_id` está correto
3. Liste as URLs primeiro para ver os IDs disponíveis

## 📝 Notas

- Esta collection está baseada na estrutura planejada da API
- Alguns endpoints podem retornar "not implemented" até serem implementados
- Use o environment para facilitar os testes
- Os tokens JWT têm tempo de expiração limitado
